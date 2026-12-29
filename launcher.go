package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Tarea en curso sobre una app (o el propio launcher).
type Tarea struct {
	Tipo     string  `json:"tipo"` // instalar | actualizar | desinstalar | launcher
	Texto    string  `json:"texto"`
	Progreso float64 `json:"progreso"` // 0..1; -1 = sin porcentaje
}

type Aviso struct {
	ID      int      `json:"id"`
	Mensaje *Mensaje `json:"mensaje"`
	Error   bool     `json:"error"`
}

type Ajustes struct {
	RevisarAuto    bool `json:"revisarAuto"`
	IntervaloHoras int  `json:"intervaloHoras"` // siempre 24: «cada 24 horas» o, sin RevisarAuto, manual
	// Bandeja: cerrar la ventana deja Codex abierto en la bandeja del sistema.
	Bandeja bool `json:"bandeja"`
	// IniciarSesion: Windows abre Codex (oculto en la bandeja) al iniciar sesión.
	IniciarSesion bool `json:"iniciarSesion"`
	// Idioma de la interfaz: «auto» (el del PC) o uno de idiomas.
	Idioma string `json:"idioma"`
}

type Launcher struct {
	mu        sync.Mutex
	cat       Catalogo
	datos     string
	ajustes   Ajustes
	releases  map[string]*Release
	errores   map[string]*Mensaje
	tareas    map[string]*Tarea
	revisado  time.Time
	revisando bool
	propia    *Release // última versión publicada del launcher
	aviso     Aviso
	salir     func() // cierra la ventana (para actualizar el launcher)
	// alCambiarAjustes avisa a la ventana (pone o quita el icono de la bandeja).
	alCambiarAjustes func()
}

func NuevoLauncher(cat Catalogo, datos string) *Launcher {
	l := &Launcher{cat: cat, datos: datos, releases: map[string]*Release{},
		errores: map[string]*Mensaje{}, tareas: map[string]*Tarea{},
		ajustes: Ajustes{RevisarAuto: true, IntervaloHoras: horasEntreRevisiones, Bandeja: true, Idioma: "auto"}}
	if b, err := os.ReadFile(filepath.Join(datos, "ajustes.json")); err == nil {
		_ = json.Unmarshal(b, &l.ajustes)
	}
	// Desde la 0.3.3 solo hay «cada 24 horas» o «manualmente» (las 1, 6 y 12 horas de antes
	// pasan a 24).
	l.ajustes.IntervaloHoras = horasEntreRevisiones
	// Lo último que se supo de cada app se muestra al instante, aun sin conexión.
	conocidas := cargarCache(datos)
	for _, app := range cat.Apps {
		if rel := conocidas[app.Repo]; rel != nil {
			l.releases[app.ID] = rel
		}
	}
	l.propia = conocidas[repoLauncher]
	return l
}

func (l *Launcher) avisar(m *Mensaje, esError bool) {
	l.mu.Lock()
	l.aviso = Aviso{ID: l.aviso.ID + 1, Mensaje: m, Error: esError}
	l.mu.Unlock()
	if esError {
		log.Println("aviso:", m.Clave, m.Datos)
	}
}

func (l *Launcher) AjustesActuales() Ajustes {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.ajustes
}

func (l *Launcher) GuardarAjustes(a Ajustes) error {
	a.IntervaloHoras = horasEntreRevisiones
	if !slices.Contains(idiomas, a.Idioma) {
		a.Idioma = "auto"
	}
	l.mu.Lock()
	antes := l.ajustes
	l.ajustes = a
	l.mu.Unlock()
	b, _ := json.MarshalIndent(a, "", "  ")
	_ = os.WriteFile(filepath.Join(l.datos, "ajustes.json"), b, 0o644)
	if l.alCambiarAjustes != nil {
		l.alCambiarAjustes()
	}
	if a.IniciarSesion != antes.IniciarSesion {
		if err := aplicarInicioSesion(a.IniciarSesion); err != nil {
			return msj("inicioSesionFallo", "detalle", err.Error())
		}
	}
	return nil
}

// ---------- Revisión de versiones ----------

// horasEntreRevisiones: con la revisión automática, Codex busca versiones nuevas cada 24 horas.
// Sin ella (manualmente), solo al abrirse y cuando se aprieta el botón de buscar actualizaciones.
const horasEntreRevisiones = 24

// Vigilar revisa al iniciar, también en modo manual, y luego cada IntervaloHoras si la
// revisión automática está activada.
func (l *Launcher) Vigilar() {
	l.Revisar()
	for {
		l.mu.Lock()
		a, ultima := l.ajustes, l.revisado
		l.mu.Unlock()
		if a.RevisarAuto && time.Since(ultima) >= time.Duration(a.IntervaloHoras)*time.Hour {
			l.Revisar()
		}
		time.Sleep(time.Minute)
	}
}

func (l *Launcher) Revisar() {
	l.mu.Lock()
	if l.revisando {
		l.mu.Unlock()
		return
	}
	l.revisando = true
	l.mu.Unlock()
	defer func() {
		l.mu.Lock()
		l.revisando, l.revisado = false, time.Now()
		l.mu.Unlock()
	}()

	for _, app := range l.cat.Apps {
		if app.Ejemplo || app.Repo == "" {
			continue
		}
		var rel *Release
		var err error
		if app.ManifiestoVersion != "" {
			rel, err = releaseDeManifiesto(app) // versiones fuera de GitHub (solo para mostrar)
		} else if app.EstadoOficial != "" {
			rel, err = releaseOficial(app) // instalador en el servidor de la app, con su suma
		} else if app.Skill != "" {
			rel, err = releaseSkill(app) // el código de su última versión
		} else {
			rel, err = ultimaRelease(app.Repo, app.EsMSI(), app.Betas, app.ArchivoInstalador)
		}
		l.mu.Lock()
		if err != nil {
			l.errores[app.ID] = comoMensaje(err)
		} else {
			delete(l.errores, app.ID)
			l.releases[app.ID] = rel
		}
		l.mu.Unlock()
	}
	if repoLauncher != "" {
		// Codex se revisa a sí mismo sin la API: su aviso llega aunque la cuota esté agotada.
		if rel, err := releasePropia(repoLauncher); err == nil {
			l.mu.Lock()
			l.propia = rel
			l.mu.Unlock()
		}
	}
	guardarCache()
}

// ---------- Estado para la interfaz ----------

type EstadoApp struct {
	AppCatalogo
	Instalada        bool     `json:"instalada"`
	VersionInstalada string   `json:"versionInstalada"`
	Ultima           *Release `json:"ultima"`
	Estado           string   `json:"estado"` // proximamente | sin-version | disponible | instalada | actualizacion
	Error            *Mensaje `json:"error"`
	Tarea            *Tarea   `json:"tarea"`
	URLRepoGitHub    string   `json:"urlRepo"`
	// Solo skills: dónde lo instaló Codex, y la carpeta con su nombre que puso otro.
	CarpetaSkill string `json:"carpetaSkill,omitempty"`
	CarpetaAjena string `json:"carpetaAjena,omitempty"`
}

type EstadoLauncher struct {
	Version     string      `json:"version"`
	Plataforma  string      `json:"plataforma"`
	Revisado    *time.Time  `json:"revisado"`
	Revisando   bool        `json:"revisando"`
	Categorias  []Categoria `json:"categorias"`
	Apps        []EstadoApp `json:"apps"`
	Propia      *Release    `json:"propia"`
	HayNueva    bool        `json:"hayNueva"`
	TareaPropia *Tarea      `json:"tareaPropia"`
	Ajustes     Ajustes     `json:"ajustes"`
	Idioma      string      `json:"idioma"` // el que se muestra: «auto» ya resuelto
	Aviso       Aviso       `json:"aviso"`
	Carpeta     string      `json:"carpeta"`
	// LimiteHasta: GitHub pausó las consultas hasta esta hora (se muestran las últimas conocidas).
	LimiteHasta *time.Time `json:"limiteHasta,omitempty"`
}

func (l *Launcher) Estado() EstadoLauncher {
	// El registro se lee fuera del candado: puede tardar unos milisegundos.
	inst := map[string]*Instalada{}
	ajenas := map[string]string{}
	for _, app := range l.cat.Apps {
		if !app.Ejemplo {
			inst[app.ID] = app.instalada()
		}
		if app.Skill != "" {
			ajenas[app.ID] = app.skillAjeno()
		}
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	e := EstadoLauncher{Version: Version, Plataforma: "Windows " + map[string]string{"amd64": "x64", "arm64": "Arm64", "386": "x86"}[runtime.GOARCH],
		Revisando: l.revisando, Categorias: l.cat.Categorias, Propia: l.propia, TareaPropia: l.tareas["_launcher"],
		Ajustes: l.ajustes, Idioma: idiomaElegido(l.ajustes), Aviso: l.aviso, Carpeta: carpetaSuite()}
	if !l.revisado.IsZero() {
		t := l.revisado
		e.Revisado = &t
	}
	if t := limiteGitHub(); !t.IsZero() {
		e.LimiteHasta = &t
	}
	e.HayNueva = l.propia != nil && compararVersiones(l.propia.Version, Version) > 0
	for _, app := range l.cat.Apps {
		ea := EstadoApp{AppCatalogo: app, Ultima: l.releases[app.ID], Error: l.errores[app.ID], Tarea: l.tareas[app.ID], URLRepoGitHub: app.URLRepo()}
		if i := inst[app.ID]; i != nil {
			ea.Instalada, ea.VersionInstalada = true, i.Version
			if app.Skill != "" {
				ea.CarpetaSkill = i.Carpeta
			}
		}
		ea.CarpetaAjena = ajenas[app.ID]
		ea.Estado = ea.estado()
		e.Apps = append(e.Apps, ea)
	}
	return e
}

// estado resume la app para la interfaz. Toda app instalada con una versión más nueva sale como
// «actualizacion», también las que traen su propio actualizador.
func (e EstadoApp) estado() string {
	// Una versión sin instalador para Windows todavía no se puede instalar. Las que se instalan
	// desde su web no lo traen nunca: su botón abre la página oficial de descarga.
	sePuedeInstalar := e.InstalarDesdeWeb || (e.Ultima != nil && e.Ultima.Instalador != nil)
	switch {
	case e.Ejemplo:
		return "proximamente"
	case e.Instalada && e.Ultima != nil && sePuedeInstalar && compararVersiones(e.Ultima.Version, e.VersionInstalada) > 0:
		return "actualizacion"
	case e.Instalada:
		return "instalada"
	case sePuedeInstalar:
		return "disponible"
	}
	return "sin-version"
}

// ---------- Acciones ----------

func (l *Launcher) app(id string) (AppCatalogo, bool) {
	for _, a := range l.cat.Apps {
		if a.ID == id {
			return a, true
		}
	}
	return AppCatalogo{}, false
}

func (l *Launcher) empezar(id string, t *Tarea) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.tareas[id] != nil {
		return false
	}
	l.tareas[id] = t
	return true
}

func (l *Launcher) avance(id, texto string, p float64) {
	l.mu.Lock()
	if t := l.tareas[id]; t != nil {
		t.Texto, t.Progreso = texto, p
	}
	l.mu.Unlock()
}

func (l *Launcher) terminar(id string) {
	l.mu.Lock()
	delete(l.tareas, id)
	l.mu.Unlock()
}

// Códigos de salida de Windows Installer (msiexec).
const (
	msiCancelado = 1602 // el usuario canceló
	msiOcupado   = 1618 // hay otra instalación en curso
	msiReiniciar = 3010 // terminó bien; pide reiniciar
)

var reGUID = regexp.MustCompile(`\{[0-9A-Fa-f-]{36}\}`)

// codigoProductoMSI devuelve el {GUID} si el desinstalador registrado es de Windows Installer.
func codigoProductoMSI(cmd string) string {
	if !strings.Contains(strings.ToLower(cmd), "msiexec") {
		return ""
	}
	return reGUID.FindString(cmd)
}

// carpetaSuite es C:\Program Files\Codex: el launcher y cada app en su subcarpeta.
func carpetaSuite() string {
	pf := os.Getenv("ProgramW6432")
	if pf == "" {
		pf = os.Getenv("ProgramFiles")
	}
	return filepath.Join(pf, "Codex")
}

// Instalar descarga la última versión, la verifica y ejecuta su instalador. Sirve también
// para actualizar: el instalador NSIS reemplaza la versión anterior.
func (l *Launcher) Instalar(id string) error {
	app, ok := l.app(id)
	// Las que se instalan desde su web nunca se descargan, aunque quede una versión vieja guardada.
	if !ok || app.Ejemplo || app.InstalarDesdeWeb {
		return msj("appNoDisponible")
	}
	if app.Skill != "" {
		return l.instalarSkill(id, false)
	}
	l.mu.Lock()
	rel := l.releases[id]
	l.mu.Unlock()
	if rel == nil || rel.Instalador == nil {
		return msj("sinInstalador")
	}
	if rel.Instalador.SHA256 == "" {
		return msj("sinSumaPublicada")
	}
	tipo := "instalar"
	if app.instalada() != nil {
		tipo = "actualizar"
	}
	if !l.empezar(id, &Tarea{Tipo: tipo, Texto: "preparando", Progreso: 0}) {
		return msj("tareaEnCurso")
	}
	go func() {
		defer l.terminar(id)
		nombre := app.NombreCompleto()
		archivo, err := l.descargar(id, nombre, rel.Instalador)
		if err != nil {
			l.avisar(comoMensaje(err), true)
			return
		}
		defer os.Remove(archivo)
		l.avance(id, "instalando", -1)
		carpeta := filepath.Join(carpetaSuite(), nombre)
		if app.PorUsuario {
			carpeta = carpetaUsuario(app)
		}
		exe, args := archivo, argumentosInstalador(app, carpeta)
		if app.EsMSI() {
			exe, args = "msiexec.exe", `/i "`+archivo+`" /qn /norestart`
			if app.PropiedadCarpeta != "" {
				args += ` ` + app.PropiedadCarpeta + `="` + carpeta + `"`
			}
			// Para todo el PC, como lo instala el launcher de ArtCraft: los MSI «por usuario o PC»
			// (AniCraft) se quedarían solo para el usuario sin esto.
			args += ` ALLUSERS=1`
		}
		ejecutar := ejecutarElevado
		if app.PorUsuario {
			// Se instala para el usuario, en la carpeta que elige, sin permiso de administrador.
			ejecutar = ejecutarNormal
		}
		codigo, err := ejecutar(exe, args, true)
		switch {
		case errors.Is(err, errCancelado), codigo == msiCancelado:
			l.avisar(msj("instalarCancelado", "app", nombre), true)
		case err != nil:
			l.avisar(msj("instaladorNoEjecuto", "app", nombre, "detalle", err.Error()), true)
		case codigo == msiOcupado:
			l.avisar(msj("windowsOcupado", "app", nombre), true)
		case codigo != 0 && codigo != msiReiniciar:
			l.avisar(msj("instaladorCodigo", "app", nombre, "codigo", strconv.FormatUint(uint64(codigo), 10)), true)
		case app.ConVentana && !quedoInstalada(app.instalada(), rel.Version):
			// Se canceló en la ventana del setup: no hay nada que avisar.
		default:
			if err := asegurarAccesoDeAppInstalada(app); err != nil {
				log.Printf("acceso directo de %s: %v", nombre, err)
				l.avisar(msj("accesoDirectoFallo", "app", nombre, "detalle", err.Error()), true)
			} else if tipo == "actualizar" {
				l.avisar(msj("appActualizada", "app", nombre, "version", rel.Version), false)
			} else {
				l.avisar(msj("appInstalada", "app", nombre), false)
			}
		}
	}()
	return nil
}

// quedoInstalada dice si tras el setup la app está en Windows con esa versión o una más nueva.
func quedoInstalada(inst *Instalada, version string) bool {
	return inst != nil && compararVersiones(inst.Version, version) >= 0
}

// argumentosInstalador arma la línea para instalar en silencio un setup .exe (el MSI va aparte).
func argumentosInstalador(app AppCatalogo, carpeta string) string {
	if app.ArgumentosInstalar != "" {
		return strings.ReplaceAll(app.ArgumentosInstalar, "{carpeta}", `"`+carpeta+`"`)
	}
	if app.ConVentana {
		return ""
	}
	if app.EsInno() {
		// Inno Setup: sin ventanas ni preguntas. Por usuario se queda en la carpeta que elige el
		// setup; para todo el PC, en la de la suite.
		args := "/VERYSILENT /SUPPRESSMSGBOXES /NORESTART /SP-"
		if app.PorUsuario {
			return args + " /CURRENTUSER"
		}
		return args + ` /ALLUSERS /DIR="` + carpeta + `"`
	}
	if app.PorUsuario {
		return "/S" // NSIS por usuario: sin /D=, elige su propia carpeta
	}
	return "/S /D=" + carpeta // NSIS: /D= siempre al final y sin comillas
}

func (l *Launcher) Desinstalar(id string) error {
	app, ok := l.app(id)
	if !ok {
		return msj("appDesconocida")
	}
	if app.Skill != "" {
		return l.desinstalarSkill(app)
	}
	inst := app.instalada()
	if inst == nil || inst.Desinstalar == "" {
		return msj("appNoInstalada")
	}
	if !l.empezar(id, &Tarea{Tipo: "desinstalar", Texto: "desinstalando", Progreso: -1}) {
		return msj("tareaEnCurso")
	}
	go func() {
		defer l.terminar(id)
		exe, args := separarComando(inst.Desinstalar)
		conVentana := false
		if guid := codigoProductoMSI(inst.Desinstalar); guid != "" {
			// MSI: «MsiExec.exe /I{...}» abre el asistente; /x desinstala en silencio.
			exe, args = "msiexec.exe", "/x "+guid+" /qn /norestart"
		} else if !inst.Silencioso && app.EsInno() {
			args += " /VERYSILENT /SUPPRESSMSGBOXES /NORESTART"
		} else if !inst.Silencioso && !app.PorUsuario {
			// /S es de NSIS; las apps por usuario traen su propio desinstalador.
			args += " /S"
		} else if !inst.Silencioso {
			// Su desinstalador abre su propia ventana y pregunta: aún no está desinstalada.
			conVentana = true
		}
		var codigo uint32
		var err error
		if inst.Maquina {
			codigo, err = ejecutarElevado(exe, args, true)
		} else {
			codigo, err = ejecutarNormal(exe, args, true)
		}
		if codigo == msiReiniciar {
			codigo = 0
		}
		switch {
		case errors.Is(err, errCancelado), codigo == msiCancelado:
			l.avisar(msj("permisoCancelado"), true)
		case err != nil || codigo != 0:
			l.avisar(msj("desinstalarFallo", "app", app.NombreCompleto()), true)
		case conVentana:
			// Se avisa cuando de verdad se fue; si se canceló en su ventana, no se dice nada.
			espera := 10 * time.Minute
			if app.ConVentana {
				espera = 2 * time.Second // termina al cerrar su ventana: ya se sabe si se canceló
			}
			if esperarDesinstalada(app, espera) {
				l.avisar(msj("appDesinstalada", "app", app.NombreCompleto()), false)
			}
		default:
			// El desinstalador de NSIS se copia y sigue un momento después de salir.
			esperarDesinstalada(app, 30*time.Second)
			l.avisar(msj("appDesinstalada", "app", app.NombreCompleto()), false)
		}
	}()
	return nil
}

func (l *Launcher) Abrir(id string) error {
	app, ok := l.app(id)
	if !ok {
		return msj("appDesconocida")
	}
	if app.Skill != "" {
		return msj("appNoDisponible") // se usa desde el agente; la interfaz muestra «Cómo usarlo»
	}
	inst := app.instalada()
	if inst == nil {
		return msj("appNoInstalada")
	}
	exe := ejecutableDe(app, inst)
	if exe == "" {
		return msj("sinEjecutable", "app", app.NombreCompleto())
	}
	cmd := exec.Command(exe)
	cmd.Dir = filepath.Dir(exe)
	return cmd.Start()
}

// ActualizarLauncher descarga la nueva versión del launcher, la instala y lo reinicia.
func (l *Launcher) ActualizarLauncher() error {
	l.mu.Lock()
	rel := l.propia
	l.mu.Unlock()
	if rel == nil || rel.Instalador == nil || rel.Instalador.SHA256 == "" {
		return msj("launcherSinVersion")
	}
	if !l.empezar("_launcher", &Tarea{Tipo: "launcher", Texto: "descargando", Progreso: 0}) {
		return msj("launcherEnCurso")
	}
	go func() {
		defer l.terminar("_launcher")
		archivo, err := l.descargar("_launcher", tituloVentana, rel.Instalador)
		if err != nil {
			l.avisar(comoMensaje(err), true)
			return
		}
		// El instalador cierra este launcher, lo reemplaza y lo vuelve a abrir (/reiniciar).
		if _, err := ejecutarElevado(archivo, "/S /reiniciar", false); err != nil {
			if errors.Is(err, errCancelado) {
				l.avisar(msj("launcherCancelado"), true)
			} else {
				l.avisar(msj("instaladorNoEjecuto", "app", tituloVentana, "detalle", err.Error()), true)
			}
			return
		}
		if l.salir != nil {
			l.salir()
		}
	}()
	return nil
}

// descargar baja el archivo a la carpeta de datos, calcula su SHA-256 mientras lo escribe
// y lo rechaza si no coincide con la suma publicada. Los errores nombran a la app (nombre).
func (l *Launcher) descargar(id, nombre string, a *Archivo) (string, error) {
	fallo := func(err error) error { return msj("appErrorDetalle", "app", nombre, "detalle", err.Error()) }
	dir := filepath.Join(l.datos, "descargas")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fallo(err)
	}
	destino := filepath.Join(dir, filepath.Base(a.Nombre))
	parcial := destino + ".part"

	cli := &http.Client{Timeout: 60 * time.Minute}
	req, _ := http.NewRequest(http.MethodGet, a.URL, nil)
	req.Header.Set("User-Agent", "Codex/"+Version)
	resp, err := cli.Do(req)
	if err != nil {
		return "", msj("descargaSinConexion", "app", nombre)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", msj("descargaRespondio", "app", nombre, "codigo", strconv.Itoa(resp.StatusCode))
	}
	f, err := os.Create(parcial)
	if err != nil {
		return "", fallo(err)
	}
	total := resp.ContentLength
	if total <= 0 {
		total = a.Tamano
	}
	h := sha256.New()
	buf := make([]byte, 256*1024)
	var leido int64
	ultimo := time.Now()
	for {
		n, rerr := resp.Body.Read(buf)
		if n > 0 {
			if _, werr := f.Write(buf[:n]); werr != nil {
				f.Close()
				os.Remove(parcial)
				return "", fallo(werr)
			}
			h.Write(buf[:n])
			leido += int64(n)
			if total > 0 && time.Since(ultimo) > 150*time.Millisecond {
				l.avance(id, "descargando", float64(leido)/float64(total))
				ultimo = time.Now()
			}
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			f.Close()
			os.Remove(parcial)
			return "", msj("descargaCortada", "app", nombre)
		}
	}
	f.Close()
	l.avance(id, "verificando", 1)
	if hex.EncodeToString(h.Sum(nil)) != a.SHA256 {
		os.Remove(parcial)
		return "", msj("sumaNoCoincide", "app", nombre)
	}
	_ = os.Remove(destino)
	if err := os.Rename(parcial, destino); err != nil {
		return "", fallo(err)
	}
	return destino, nil
}

// carpetaUsuario es la carpeta de una app que se instala solo para el usuario: la que ya tiene
// o, la primera vez, %LOCALAPPDATA%\Programs\<App>, donde la pone su propio setup.
func carpetaUsuario(app AppCatalogo) string {
	if inst := app.instalada(); inst != nil {
		if c := strings.Trim(strings.TrimSpace(inst.Carpeta), `"`); filepath.IsAbs(c) {
			return filepath.Clean(c)
		}
	}
	base := os.Getenv("LOCALAPPDATA")
	if base == "" {
		base, _ = os.UserCacheDir()
	}
	return filepath.Join(base, "Programs", app.NombreCompleto())
}

// esperarDesinstalada espera a que la app salga de la lista de Windows, sin pasar de max.
func esperarDesinstalada(app AppCatalogo, max time.Duration) bool {
	for fin := time.Now().Add(max); ; time.Sleep(500 * time.Millisecond) {
		if app.instalada() == nil {
			return true
		}
		if time.Now().After(fin) {
			return false
		}
	}
}
