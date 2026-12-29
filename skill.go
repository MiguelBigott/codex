package main

// Skills: carpetas de instrucciones (SKILL.md) y scripts que leen Claude Code y otros agentes. No
// tienen instalador: Codex baja el código de la última versión publicada, comprueba cada archivo
// con su huella de Git y copia la carpeta donde la buscan esas herramientas. Nunca ejecuta nada
// del skill.

import (
	"archive/zip"
	"bytes"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// marcaSkill es el archivo que Codex deja dentro de cada skill que instala: así sabe su versión,
// que esa carpeta es suya y si después se cambió algo en ella.
const marcaSkill = ".codex-skill.json"

// maxSkill limita la descarga (el código del repositorio, comprimido) y los archivos del skill.
const maxSkill = 64 << 20

type fichaSkill struct {
	ID       string            `json:"id"`
	Version  string            `json:"version"`
	Commit   string            `json:"commit"`
	Archivos map[string]string `json:"archivos"` // ruta → huella de Git
}

// carpetaPersonal es la carpeta del usuario (las pruebas la reemplazan).
var carpetaPersonal = os.UserHomeDir

func (a AppCatalogo) nombreSkill() string { return path.Base(a.Skill) }

// carpetasSkill son los sitios donde puede estar el skill: el de Claude Code y el común, que leen
// la CLI de Codex de OpenAI y Antigravity.
func (a AppCatalogo) carpetasSkill() (claude, comun string) {
	casa, err := carpetaPersonal()
	if err != nil || casa == "" {
		return "", ""
	}
	base := os.Getenv("CLAUDE_CONFIG_DIR")
	if !filepath.IsAbs(base) {
		base = filepath.Join(casa, ".claude")
	}
	return filepath.Join(base, "skills", a.nombreSkill()), filepath.Join(casa, ".agents", "skills", a.nombreSkill())
}

// destinosSkill son las carpetas donde se instala: siempre la de Claude Code y también la común
// si en el PC hay alguna herramienta que la lee.
func (a AppCatalogo) destinosSkill() []string {
	claude, comun := a.carpetasSkill()
	if claude == "" {
		return nil
	}
	casa, _ := carpetaPersonal()
	for _, d := range []string{".agents", ".codex", ".gemini", ".antigravity"} {
		if info, err := os.Stat(filepath.Join(casa, d)); err == nil && info.IsDir() {
			return []string{claude, comun}
		}
	}
	return []string{claude}
}

func leerFicha(carpeta, id string) *fichaSkill {
	b, err := os.ReadFile(filepath.Join(carpeta, marcaSkill))
	if err != nil {
		return nil
	}
	var f fichaSkill
	if json.Unmarshal(b, &f) != nil || f.ID != id || f.Version == "" {
		return nil
	}
	return &f
}

// skillsPropios son las carpetas del skill que instaló Codex.
func (a AppCatalogo) skillsPropios() (carpetas []string, version string) {
	claude, comun := a.carpetasSkill()
	for _, c := range []string{claude, comun} {
		if c == "" {
			continue
		}
		if f := leerFicha(c, a.ID); f != nil {
			carpetas = append(carpetas, c)
			// Si no están en la misma versión, cuenta la más vieja: así se ofrece actualizar.
			if version == "" || compararVersiones(f.Version, version) < 0 {
				version = f.Version
			}
		}
	}
	return carpetas, version
}

func (a AppCatalogo) skillInstalado() *Instalada {
	carpetas, version := a.skillsPropios()
	if len(carpetas) == 0 {
		return nil
	}
	return &Instalada{Version: version, Carpeta: carpetas[0]}
}

// skillAjeno devuelve la carpeta con el nombre del skill que Codex no instaló, si hay una donde
// lo va a poner.
func (a AppCatalogo) skillAjeno() string {
	for _, c := range a.destinosSkill() {
		if _, err := os.Lstat(c); err == nil && leerFicha(c, a.ID) == nil {
			return c
		}
	}
	return ""
}

// releaseSkill es la última versión publicada del skill. Su «instalador» es el código de esa
// etiqueta, que GitHub empaqueta solo; lo que lo verifica son las huellas de Git (bajarSkill).
func releaseSkill(app AppCatalogo) (*Release, error) {
	return consultarUltima(app.Repo, func(r *Release) bool { return r.Instalador != nil }, func(gh releaseGitHub) *Release {
		version := versionDeEtiqueta(gh.Tag)
		return &Release{Version: version, Tag: gh.Tag, Fecha: gh.Publicada, Notas: gh.URL, Instalador: &Archivo{
			Nombre: app.nombreSkill() + "-" + version + ".zip",
			URL:    webGitHub + "/" + app.Repo + "/archive/refs/tags/" + url.PathEscape(gh.Tag) + ".zip",
		}}
	})
}

// huellaGit es la que usa Git para el contenido de un archivo.
func huellaGit(b []byte) string {
	h := sha1.New()
	fmt.Fprintf(h, "blob %d\x00", len(b))
	h.Write(b)
	return hex.EncodeToString(h.Sum(nil))
}

// listaSkill pide a GitHub los archivos del skill en esa etiqueta: ruta → huella de Git.
func listaSkill(app AppCatalogo, tag string) (commit string, archivos map[string]string, err error) {
	resp, _, err := consultarAPI(apiGitHub+"/repos/"+app.Repo+"/git/trees/"+url.PathEscape(tag)+"?recursive=1", entradaCache{})
	if err != nil {
		return "", nil, err
	}
	defer resp.Body.Close()
	var arbol struct {
		SHA      string `json:"sha"`
		Cortado  bool   `json:"truncated"`
		Entradas []struct {
			Ruta   string `json:"path"`
			Modo   string `json:"mode"`
			Tipo   string `json:"type"`
			Huella string `json:"sha"`
		} `json:"tree"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 16<<20)).Decode(&arbol); err != nil || arbol.Cortado {
		return "", nil, msj("respuestaIlegible")
	}
	archivos = map[string]string{}
	for _, e := range arbol.Entradas {
		ruta, dentro := strings.CutPrefix(e.Ruta, app.Skill+"/")
		if !dentro || e.Tipo == "tree" {
			continue
		}
		// Solo archivos normales y con una ruta que no se salga de la carpeta (ni enlaces ni submódulos).
		if e.Tipo != "blob" || !strings.HasPrefix(e.Modo, "100") || !filepath.IsLocal(filepath.FromSlash(ruta)) || strings.ContainsAny(ruta, `\:`) || ruta == marcaSkill {
			return "", nil, msj("skillNoCoincide", "app", app.NombreCompleto())
		}
		archivos[ruta] = e.Huella
	}
	if archivos["SKILL.md"] == "" {
		return "", nil, msj("skillNoCoincide", "app", app.NombreCompleto())
	}
	return arbol.SHA, archivos, nil
}

// bajarSkill descarga el código de la versión y devuelve los archivos del skill, comprobados uno
// a uno: tienen que ser exactamente los que lista GitHub, con su misma huella.
func (l *Launcher) bajarSkill(app AppCatalogo, rel *Release) (*fichaSkill, map[string][]byte, error) {
	nombre := app.NombreCompleto()
	commit, lista, err := listaSkill(app, rel.Tag)
	if err != nil {
		return nil, nil, err
	}
	l.avance(app.ID, "descargando", -1)
	req, err := http.NewRequest(http.MethodGet, rel.Instalador.URL, nil)
	if err != nil {
		return nil, nil, err
	}
	req.Header.Set("User-Agent", "Codex/"+Version)
	resp, err := (&http.Client{Timeout: 10 * time.Minute}).Do(req)
	if err != nil {
		return nil, nil, msj("descargaSinConexion", "app", nombre)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, nil, msj("descargaRespondio", "app", nombre, "codigo", strconv.Itoa(resp.StatusCode))
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, maxSkill+1))
	if err != nil {
		return nil, nil, msj("descargaCortada", "app", nombre)
	}
	l.avance(app.ID, "verificando", -1)
	noCoincide := msj("skillNoCoincide", "app", nombre)
	z, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if err != nil {
		return nil, nil, noCoincide
	}
	contenido := map[string][]byte{}
	quedan := int64(maxSkill)
	for _, f := range z.File {
		_, ruta, _ := strings.Cut(f.Name, "/") // GitHub mete todo en «<repo>-<versión>/»
		ruta, dentro := strings.CutPrefix(ruta, app.Skill+"/")
		if !dentro || ruta == "" || strings.HasSuffix(ruta, "/") {
			continue
		}
		r, err := f.Open()
		if err != nil {
			return nil, nil, noCoincide
		}
		datos, err := io.ReadAll(io.LimitReader(r, quedan+1))
		r.Close()
		quedan -= int64(len(datos))
		if err != nil || quedan < 0 || lista[ruta] == "" || huellaGit(datos) != lista[ruta] {
			return nil, nil, noCoincide
		}
		contenido[ruta] = datos
	}
	if len(contenido) != len(lista) {
		return nil, nil, noCoincide
	}
	return &fichaSkill{ID: app.ID, Version: rel.Version, Commit: commit, Archivos: lista}, contenido, nil
}

// skillCambiado dice si alguien cambió o añadió archivos en un skill que instaló Codex. Lo que
// deja Python al ejecutar sus scripts no cuenta.
func skillCambiado(carpeta string, f *fichaSkill) bool {
	err := filepath.WalkDir(carpeta, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if d.Name() == "__pycache__" {
				return filepath.SkipDir
			}
			return nil
		}
		rel, err := filepath.Rel(carpeta, p)
		if err != nil {
			return err
		}
		if rel = filepath.ToSlash(rel); rel == marcaSkill || strings.EqualFold(rel, "desktop.ini") {
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		if huellaGit(b) != f.Archivos[rel] {
			return errors.New("cambiado: " + rel)
		}
		return nil
	})
	return err != nil
}

// carpetaRespaldos guarda las carpetas que Codex aparta en vez de borrar.
func (l *Launcher) carpetaRespaldos() string { return filepath.Join(l.datos, "skills-anteriores") }

// apartar mueve la carpeta a los respaldos y devuelve dónde quedó.
func (l *Launcher) apartar(carpeta string) (string, error) {
	if err := os.MkdirAll(l.carpetaRespaldos(), 0o755); err != nil {
		return "", err
	}
	base := filepath.Join(l.carpetaRespaldos(), filepath.Base(carpeta)+"-"+time.Now().Format("20060102-150405"))
	destino := base
	for i := 2; ; i++ {
		if _, err := os.Lstat(destino); errors.Is(err, fs.ErrNotExist) {
			break
		}
		destino = base + "-" + strconv.Itoa(i)
	}
	return destino, os.Rename(carpeta, destino)
}

// retirar quita la carpeta del skill. Si Codex no la instaló o tiene cambios, la aparta (y dice
// dónde quedó); si está tal como la dejó Codex, la borra.
func (l *Launcher) retirar(app AppCatalogo, carpeta string) (respaldo string, err error) {
	if f := leerFicha(carpeta, app.ID); f == nil || skillCambiado(carpeta, f) {
		return l.apartar(carpeta)
	}
	// Primero se le cambia el nombre: si algún programa la tiene abierta falla aquí, entera, y no
	// a medio borrar.
	vieja := filepath.Join(filepath.Dir(carpeta), "."+filepath.Base(carpeta)+".codex-viejo")
	if err := os.RemoveAll(vieja); err != nil {
		return "", err
	}
	if err := os.Rename(carpeta, vieja); err != nil {
		return "", err
	}
	if err := os.RemoveAll(vieja); err != nil {
		log.Printf("restos de %s: %v", vieja, err)
	}
	return "", nil
}

// ponerSkill escribe el skill en una carpeta aparte y la cambia por la anterior cuando está
// completa, para no dejar nunca un skill a medias.
func (l *Launcher) ponerSkill(app AppCatalogo, destino string, ficha *fichaSkill, contenido map[string][]byte) (respaldo string, err error) {
	nueva := filepath.Join(filepath.Dir(destino), "."+filepath.Base(destino)+".codex-nuevo")
	if err := os.RemoveAll(nueva); err != nil {
		return "", err
	}
	defer os.RemoveAll(nueva) // si todo va bien, ya no existe
	marca, _ := json.MarshalIndent(ficha, "", "  ")
	escribir := func(ruta string, b []byte) error {
		p := filepath.Join(nueva, filepath.FromSlash(ruta))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return err
		}
		return os.WriteFile(p, b, 0o644)
	}
	for ruta, b := range contenido {
		if err := escribir(ruta, b); err != nil {
			return "", err
		}
	}
	if err := escribir(marcaSkill, marca); err != nil {
		return "", err
	}
	if _, err := os.Lstat(destino); err == nil {
		if respaldo, err = l.retirar(app, destino); err != nil {
			return "", err
		}
	}
	return respaldo, os.Rename(nueva, destino)
}

// ReemplazarSkill instala el skill aunque ya haya una carpeta con su nombre que Codex no puso: la
// interfaz lo pide solo después de preguntar. Esa carpeta se guarda aparte.
func (l *Launcher) ReemplazarSkill(id string) error { return l.instalarSkill(id, true) }

func (l *Launcher) instalarSkill(id string, reemplazar bool) error {
	app, ok := l.app(id)
	if !ok || app.Skill == "" {
		return msj("appNoDisponible")
	}
	l.mu.Lock()
	rel := l.releases[id]
	l.mu.Unlock()
	if rel == nil || rel.Instalador == nil {
		return msj("sinVersiones")
	}
	destinos := app.destinosSkill()
	if len(destinos) == 0 {
		return msj("appNoDisponible")
	}
	if ajena := app.skillAjeno(); ajena != "" && !reemplazar {
		return msj("skillAjeno", "carpeta", ajena)
	}
	tipo := "instalar"
	if app.instalada() != nil {
		tipo = "actualizar"
	}
	if !l.empezar(id, &Tarea{Tipo: tipo, Texto: "preparando", Progreso: -1}) {
		return msj("tareaEnCurso")
	}
	go func() {
		defer l.terminar(id)
		nombre := app.NombreCompleto()
		ficha, contenido, err := l.bajarSkill(app, rel)
		if err != nil {
			l.avisar(comoMensaje(err), true)
			return
		}
		l.avance(id, "instalando", -1)
		respaldado := false
		for _, d := range destinos {
			respaldo, err := l.ponerSkill(app, d, ficha, contenido)
			respaldado = respaldado || respaldo != ""
			if err != nil {
				l.avisar(msj("appErrorDetalle", "app", nombre, "detalle", err.Error()), true)
				return
			}
		}
		switch {
		case respaldado:
			l.avisar(msj("skillRespaldado", "app", nombre, "carpeta", l.carpetaRespaldos()), false)
		case tipo == "actualizar":
			l.avisar(msj("appActualizada", "app", nombre, "version", rel.Version), false)
		default:
			l.avisar(msj("appInstalada", "app", nombre), false)
		}
	}()
	return nil
}

func (l *Launcher) desinstalarSkill(app AppCatalogo) error {
	carpetas, _ := app.skillsPropios()
	if len(carpetas) == 0 {
		return msj("appNoInstalada")
	}
	if !l.empezar(app.ID, &Tarea{Tipo: "desinstalar", Texto: "desinstalando", Progreso: -1}) {
		return msj("tareaEnCurso")
	}
	go func() {
		defer l.terminar(app.ID)
		nombre, respaldado := app.NombreCompleto(), false
		for _, c := range carpetas {
			respaldo, err := l.retirar(app, c)
			if err != nil {
				l.avisar(msj("appErrorDetalle", "app", nombre, "detalle", err.Error()), true)
				return
			}
			respaldado = respaldado || respaldo != ""
		}
		if respaldado {
			l.avisar(msj("skillQuitadoRespaldo", "app", nombre, "carpeta", l.carpetaRespaldos()), false)
			return
		}
		l.avisar(msj("appDesinstalada", "app", nombre), false)
	}()
	return nil
}
