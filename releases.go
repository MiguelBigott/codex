package main

import (
	"bufio"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Release es la última versión publicada de una app (o del propio launcher) en GitHub.
type Release struct {
	Version    string    `json:"version"`
	Tag        string    `json:"tag"`
	Fecha      time.Time `json:"fecha"`
	Notas      string    `json:"notas"` // página de la release
	Instalador *Archivo  `json:"instalador,omitempty"`
}

// completa dice si la versión ya trae su instalador con su suma.
func (r *Release) completa() bool {
	return r.Instalador != nil && esHex64(r.Instalador.SHA256)
}

type Archivo struct {
	Nombre string `json:"nombre"`
	URL    string `json:"url"`
	SHA256 string `json:"sha256"`
	Tamano int64  `json:"tamano"`
}

var cliente = &http.Client{Timeout: 30 * time.Second}

// apiGitHub y webGitHub son las direcciones de GitHub (las pruebas las reemplazan por un
// servidor falso).
var (
	apiGitHub = "https://api.github.com"
	webGitHub = "https://github.com"
)

// clienteWeb no sigue redirecciones: la página …/releases/latest redirige a
// …/releases/tag/<etiqueta>, y esa dirección es justo lo que se necesita.
var clienteWeb = &http.Client{Timeout: 20 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error {
	return http.ErrUseLastResponse
}}

var errSinVersiones = msj("sinVersiones")

// etiquetaPublica lee la etiqueta de la última versión desde la página pública de GitHub, que
// no cuenta para el límite de la API. Sin cuenta, la API gasta una consulta incluso cuando
// responde «sin cambios» (304), así que se usa solo cuando la etiqueta cambió.
func etiquetaPublica(repo string) (string, error) {
	direccion := webGitHub + "/" + repo + "/releases/latest"
	// Si el repositorio se mudó (a otra cuenta u organización), GitHub redirige primero a
	// …/releases/latest de la dirección nueva: se sigue hasta llegar a la etiqueta.
	for saltos := 0; ; saltos++ {
		destino, err := redireccionDe(direccion)
		if err != nil {
			return "", err
		}
		if strings.HasSuffix(destino, "/releases/latest") && destino != direccion && saltos < 3 {
			direccion = destino
			continue
		}
		return leerEtiqueta(destino)
	}
}

// redireccionDe pide la página sin seguir la redirección y devuelve a dónde apunta.
func redireccionDe(direccion string) (string, error) {
	req, err := http.NewRequest(http.MethodHead, direccion, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "Codex/"+Version)
	resp, err := clienteWeb.Do(req)
	if err != nil {
		return "", err
	}
	resp.Body.Close()
	switch resp.StatusCode {
	case http.StatusMovedPermanently, http.StatusFound, http.StatusSeeOther, http.StatusTemporaryRedirect, http.StatusPermanentRedirect:
		u, err := resp.Location()
		if err != nil {
			return "", err
		}
		return u.String(), nil
	case http.StatusNotFound:
		return "", msj("repoNoExiste")
	}
	return "", msj("githubRespondio", "codigo", strconv.Itoa(resp.StatusCode))
}

// leerEtiqueta saca la etiqueta de una dirección …/releases/tag/<etiqueta>.
func leerEtiqueta(destino string) (string, error) {
	i := strings.Index(destino, "/releases/tag/")
	if i < 0 {
		return "", errSinVersiones // redirige a …/releases: no hay ninguna versión
	}
	etiqueta, err := url.PathUnescape(destino[i+len("/releases/tag/"):])
	if err != nil || etiqueta == "" {
		return "", fmt.Errorf("etiqueta ilegible en %q", destino)
	}
	return etiqueta, nil
}

// cacheGitHub guarda la última respuesta por repositorio y su ETag: las consultas sin
// cambios (304) no gastan el límite de la API de GitHub (60 por hora sin cuenta, por
// conexión). Se guarda en disco para que al reabrir Codex tampoco se gaste, y recuerda
// hasta cuándo GitHub pausó las consultas para no insistir antes de tiempo.
type cacheGitHub struct {
	mu          sync.Mutex
	datos       map[string]entradaCache
	ruta        string
	limiteHasta time.Time
}

type entradaCache struct {
	ETag    string   `json:"etag"`
	Release *Release `json:"release"`
	// Cambios: las notas de la versión (Markdown de GitHub), para el panel de detalles. Viajan
	// en la misma respuesta de la API que la versión: no cuestan consultas aparte.
	Cambios string `json:"cambios,omitempty"`
	// ConCambios: la entrada ya se leyó con sus notas. Las guardadas por versiones anteriores de
	// Codex no las tienen; se vuelven a pedir una sola vez, sin ETag, para leerlas.
	ConCambios bool `json:"conCambios,omitempty"`
}

// maxCambios limita las notas que se guardan por app (algunas releases traen cientos de líneas).
const maxCambios = 48 << 10

// recortarCambios deja las notas en maxCambios bytes, cortando en un salto de línea.
func recortarCambios(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	if len(s) <= maxCambios {
		return s
	}
	s = s[:maxCambios]
	if i := strings.LastIndex(s, "\n"); i > 0 {
		s = s[:i]
	}
	return s
}

// cambiosDe devuelve las notas guardadas de la última versión conocida del repositorio.
func cambiosDe(repo string) string {
	cacheRel.mu.Lock()
	defer cacheRel.mu.Unlock()
	return cacheRel.datos[repo].Cambios
}

var cacheRel = &cacheGitHub{datos: map[string]entradaCache{}}

// cargarCache lee releases.json de la carpeta de datos y devuelve lo que se conocía.
func cargarCache(datos string) map[string]*Release {
	cacheRel.mu.Lock()
	defer cacheRel.mu.Unlock()
	cacheRel.ruta = filepath.Join(datos, "releases.json")
	if b, err := os.ReadFile(cacheRel.ruta); err == nil {
		_ = json.Unmarshal(b, &cacheRel.datos)
	}
	conocidas := map[string]*Release{}
	for repo, e := range cacheRel.datos {
		if e.Release != nil {
			conocidas[repo] = e.Release
		}
	}
	return conocidas
}

func guardarCache() {
	cacheRel.mu.Lock()
	defer cacheRel.mu.Unlock()
	if cacheRel.ruta == "" {
		return
	}
	if b, err := json.MarshalIndent(cacheRel.datos, "", "  "); err == nil {
		_ = os.WriteFile(cacheRel.ruta, b, 0o644)
	}
}

// limiteGitHub devuelve hasta cuándo GitHub pausó las consultas (cero si no hay pausa).
func limiteGitHub() time.Time {
	cacheRel.mu.Lock()
	defer cacheRel.mu.Unlock()
	if time.Now().After(cacheRel.limiteHasta) {
		return time.Time{}
	}
	return cacheRel.limiteHasta
}

// finDelLimite lee de la respuesta hasta cuándo dura la pausa; si no lo dice, una hora.
func finDelLimite(resp *http.Response) time.Time {
	if s, err := strconv.Atoi(resp.Header.Get("Retry-After")); err == nil && s > 0 {
		return time.Now().Add(time.Duration(s) * time.Second)
	}
	if t, err := strconv.ParseInt(resp.Header.Get("X-RateLimit-Reset"), 10, 64); err == nil && t > 0 {
		return time.Unix(t, 0)
	}
	return time.Now().Add(time.Hour)
}

func esLimite(resp *http.Response) bool {
	return resp.StatusCode == http.StatusTooManyRequests ||
		(resp.StatusCode == http.StatusForbidden && (resp.Header.Get("X-RateLimit-Remaining") == "0" || resp.Header.Get("Retry-After") != ""))
}

func errorLimite(hasta time.Time) error {
	return msj("githubPausa", "hora", hasta.Local().Format("15:04"))
}

func pedirGitHub(url, etag string) (*http.Response, error) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	req.Header.Set("User-Agent", "Codex/"+Version)
	if etag != "" {
		req.Header.Set("If-None-Match", etag)
	}
	// Solo para pruebas: con un token, GitHub permite 5.000 consultas por hora en vez de 60.
	if t := os.Getenv("CODEX_GITHUB_TOKEN"); t != "" {
		req.Header.Set("Authorization", "Bearer "+t)
	}
	return cliente.Do(req)
}

// releaseGitHub es lo que se usa de una versión en la API de GitHub.
type releaseGitHub struct {
	Tag       string    `json:"tag_name"`
	Publicada time.Time `json:"published_at"`
	URL       string    `json:"html_url"`
	Borrador  bool      `json:"draft"`
	Cuerpo    string    `json:"body"` // notas de la versión, en Markdown
	Assets    []struct {
		Nombre string `json:"name"`
		URL    string `json:"browser_download_url"`
		Tamano int64  `json:"size"`
		Digest string `json:"digest"`
	} `json:"assets"`
}

// ultimaRelease consulta /releases/latest del repositorio y elige el instalador según el
// formato: setup .exe (NSIS) o .msi. Con betas, mira también las versiones beta.
func ultimaRelease(repo string, msi, betas bool, archivo string) (*Release, error) {
	if betas {
		cacheRel.mu.Lock()
		previa, pausa := cacheRel.datos[repo], cacheRel.limiteHasta
		cacheRel.mu.Unlock()
		return releaseConBetas(repo, msi, archivo, previa, pausa)
	}
	return consultarUltima(repo, (*Release).completa, func(gh releaseGitHub) *Release { return releaseDe(gh, msi, archivo) })
}

// consultarUltima pide la última versión estable y la arma con armar. Si la etiqueta es la misma
// que ya se conocía y está completa, no gasta la API.
func consultarUltima(repo string, completa func(*Release) bool, armar func(releaseGitHub) *Release) (*Release, error) {
	cacheRel.mu.Lock()
	previa := cacheRel.datos[repo]
	pausa := cacheRel.limiteHasta
	cacheRel.mu.Unlock()

	// Primero la página pública (gratis): si la etiqueta es la misma, no hace falta la API.
	if etiqueta, err := etiquetaPublica(repo); err == nil {
		// Muchas apps publican la versión y suben su instalador un rato después: mientras falte,
		// se vuelve a preguntar.
		if previa.Release != nil && previa.Release.Tag == etiqueta && previa.ConCambios && completa(previa.Release) {
			return previa.Release, nil
		}
	} else if errors.Is(err, errSinVersiones) {
		return nil, err
	}
	if !previa.ConCambios {
		previa.ETag = "" // sin ETag GitHub responde entera, con las notas que faltan
	}

	// Durante la pausa no se consulta: se usa lo último conocido.
	if time.Now().Before(pausa) {
		if previa.Release != nil {
			return previa.Release, nil
		}
		return nil, errorLimite(pausa)
	}

	resp, rel, err := consultarAPI(apiGitHub+"/repos/"+repo+"/releases/latest", previa)
	if resp == nil {
		return rel, err
	}
	defer resp.Body.Close()
	var gh releaseGitHub
	if err := json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(&gh); err != nil {
		return nil, msj("respuestaIlegible")
	}
	rel = armar(gh)
	cacheRel.mu.Lock()
	cacheRel.datos[repo] = entradaCache{ETag: resp.Header.Get("ETag"), Release: rel, Cambios: recortarCambios(gh.Cuerpo), ConCambios: true}
	cacheRel.mu.Unlock()
	return rel, nil
}

// releasePropia arma la última versión de Codex sin usar la API de GitHub: la etiqueta sale de
// la página pública, el instalador tiene nombre fijo (Codex-Setup-<versión>.exe) y su SHA-256
// viene del SHA256SUMS.txt de la misma release, que se baja como cualquier archivo. Así el aviso
// de una versión nueva de Codex llega aunque la cuota de la API esté agotada. Si la release no
// trae SHA256SUMS.txt, se pregunta a la API como con cualquier app.
func releasePropia(repo string) (*Release, error) {
	etiqueta, err := etiquetaPublica(repo)
	if err != nil {
		return nil, err
	}
	cacheRel.mu.Lock()
	previa := cacheRel.datos[repo]
	cacheRel.mu.Unlock()
	if r := previa.Release; r != nil && r.Tag == etiqueta && r.Instalador != nil && esHex64(r.Instalador.SHA256) {
		return r, nil
	}
	version := versionDeEtiqueta(etiqueta)
	descargas := webGitHub + "/" + repo + "/releases/download/" + url.PathEscape(etiqueta) + "/"
	nombre := "Codex-Setup-" + version + ".exe"
	suma, err := sumaDesdeArchivo(descargas+"SHA256SUMS.txt", nombre)
	if err != nil {
		return ultimaRelease(repo, false, false, "")
	}
	rel := &Release{
		Version:    version,
		Tag:        etiqueta,
		Notas:      webGitHub + "/" + repo + "/releases/tag/" + url.PathEscape(etiqueta),
		Instalador: &Archivo{Nombre: nombre, URL: descargas + nombre, SHA256: suma},
	}
	cacheRel.mu.Lock()
	cacheRel.datos[repo] = entradaCache{Release: rel, ConCambios: true}
	cacheRel.mu.Unlock()
	return rel, nil
}

// releaseConBetas busca, entre las versiones recientes (también las beta), la más nueva que
// trae instalador para Windows. La página pública solo dice la última estable, así que usa
// la API una vez por revisión (con ETag).
func releaseConBetas(repo string, msi bool, archivo string, previa entradaCache, pausa time.Time) (*Release, error) {
	if time.Now().Before(pausa) {
		if previa.Release != nil {
			return previa.Release, nil
		}
		return nil, errorLimite(pausa)
	}
	if !previa.ConCambios {
		previa.ETag = "" // sin ETag GitHub responde entera, con las notas que faltan
	}
	resp, rel, err := consultarAPI(apiGitHub+"/repos/"+repo+"/releases?per_page=20", previa)
	if resp == nil {
		return rel, err
	}
	defer resp.Body.Close()
	var lista []releaseGitHub
	if err := json.NewDecoder(io.LimitReader(resp.Body, 16<<20)).Decode(&lista); err != nil {
		return nil, msj("respuestaIlegible")
	}
	for _, gh := range lista { // GitHub las entrega de la más nueva a la más vieja
		if gh.Borrador {
			continue
		}
		if rel := releaseDe(gh, msi, archivo); rel.Instalador != nil {
			cacheRel.mu.Lock()
			cacheRel.datos[repo] = entradaCache{ETag: resp.Header.Get("ETag"), Release: rel, Cambios: recortarCambios(gh.Cuerpo), ConCambios: true}
			cacheRel.mu.Unlock()
			return rel, nil
		}
	}
	return nil, errSinVersiones
}

// consultarAPI pide una dirección de la API. Si no hay nada nuevo que leer (sin cambios,
// pausa de GitHub o error), devuelve resp nil y lo que corresponde mostrar.
func consultarAPI(url string, previa entradaCache) (*http.Response, *Release, error) {
	resp, err := pedirGitHub(url, previa.ETag)
	if err != nil {
		return nil, nil, msj("sinConexionGitHub")
	}
	switch {
	case resp.StatusCode == http.StatusOK:
		return resp, nil, nil
	case resp.StatusCode == http.StatusNotModified && previa.Release != nil:
		resp.Body.Close()
		return nil, previa.Release, nil
	case resp.StatusCode == http.StatusNotFound:
		resp.Body.Close()
		return nil, nil, errSinVersiones
	case esLimite(resp):
		resp.Body.Close()
		hasta := finDelLimite(resp)
		cacheRel.mu.Lock()
		cacheRel.limiteHasta = hasta
		cacheRel.mu.Unlock()
		if previa.Release != nil {
			return nil, previa.Release, nil
		}
		return nil, nil, errorLimite(hasta)
	}
	resp.Body.Close()
	return nil, nil, msj("githubRespondio", "codigo", strconv.Itoa(resp.StatusCode))
}

// releaseDe arma la versión con su instalador (y su SHA-256) a partir de la respuesta de GitHub.
func releaseDe(gh releaseGitHub, msi bool, archivo string) *Release {
	rel := &Release{Version: versionDeEtiqueta(gh.Tag), Tag: gh.Tag, Fecha: gh.Publicada, Notas: gh.URL}

	var sumas string
	for _, a := range gh.Assets {
		n := strings.ToLower(a.Nombre)
		if esSumas(n) {
			sumas = a.URL
			continue
		}
		elegible := esInstaladorWin64(n)
		switch {
		case archivo != "": // el catálogo dice exactamente cuál es (p. ej. Recordly-windows-x64.exe)
			elegible = strings.EqualFold(a.Nombre, archivo)
		case msi:
			elegible = esMSIWin64(n)
		}
		if rel.Instalador == nil && elegible {
			rel.Instalador = &Archivo{Nombre: a.Nombre, URL: a.URL, Tamano: a.Tamano,
				SHA256: strings.TrimPrefix(strings.ToLower(a.Digest), "sha256:")}
		}
	}
	if rel.Instalador != nil && !esHex64(rel.Instalador.SHA256) {
		rel.Instalador.SHA256 = ""
		if sumas != "" {
			if s, err := sumaDesdeArchivo(sumas, rel.Instalador.Nombre); err == nil {
				rel.Instalador.SHA256 = s
			}
		}
	}
	return rel
}

func esSumas(n string) bool {
	return n == "sha256sums.txt" || n == "sha256sums" || n == "checksums.sha256" || n == "sha2-256sums"
}

// esInstaladorWin64 elige el instalador .exe para Windows x64 (el setup NSIS de cada app).
func esInstaladorWin64(n string) bool {
	// «setup» (la mayoría) o «installer» (OBS Studio: OBS-Studio-X-Windows-Installer.exe).
	if !strings.HasSuffix(n, ".exe") || !(strings.Contains(n, "setup") || strings.Contains(n, "installer")) {
		return false
	}
	// «x86_64» es de 64 bits (Concat-0.2.13-windows-x86_64-setup.exe); «x86» a secas, de 32.
	n = strings.ReplaceAll(n, "x86_64", "x64")
	return !strings.Contains(n, "arm64") && !strings.Contains(n, "x86") && !strings.Contains(n, "win32")
}

// esMSIWin64 elige el paquete .msi para Windows x64 (por ejemplo photocraft-0.10.0-windows-x64.msi).
func esMSIWin64(n string) bool {
	if !strings.HasSuffix(n, ".msi") || strings.Contains(n, "arm64") {
		return false
	}
	return strings.Contains(n, "x64") || strings.Contains(n, "amd64") || strings.Contains(n, "x86_64")
}

var reHex64 = regexp.MustCompile(`^[0-9a-f]{64}$`)

func esHex64(s string) bool { return reHex64.MatchString(s) }

// sumaDesdeArchivo lee un archivo de sumas con el formato de sha256sum: "<hash>  <nombre>".
func sumaDesdeArchivo(url, nombre string) (string, error) {
	resp, err := pedirGitHub(url, "")
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("sumas: %d", resp.StatusCode)
	}
	sc := bufio.NewScanner(io.LimitReader(resp.Body, 1<<20))
	for sc.Scan() {
		campos := strings.Fields(sc.Text())
		if len(campos) >= 2 && strings.TrimPrefix(campos[len(campos)-1], "*") == nombre {
			if h := strings.ToLower(campos[0]); esHex64(h) {
				return h, nil
			}
		}
	}
	return "", msj("sinSuma")
}

// versionDeEtiqueta saca la versión de la etiqueta del release: «v1.2.0» → «1.2.0». Algunos
// repos anteponen el nombre de la app (ArtCraft: «artcraft-v0.41.0» → «0.41.0»).
func versionDeEtiqueta(tag string) string {
	if i := strings.IndexAny(tag, "0123456789"); i >= 0 {
		return tag[i:]
	}
	return tag
}

// compararVersiones devuelve -1, 0 o 1 comparando "1.2.10" con "1.3". Con los mismos números, una
// versión previa («2.0.0-beta.3») va antes que la final, y las previas se comparan entre sí.
func compararVersiones(a, b string) int {
	pa, pb := partes(a), partes(b)
	for i := 0; i < len(pa) || i < len(pb); i++ {
		var x, y int
		if i < len(pa) {
			x = pa[i]
		}
		if i < len(pb) {
			y = pb[i]
		}
		if x != y {
			if x < y {
				return -1
			}
			return 1
		}
	}
	return compararPrevias(previa(a), previa(b))
}

// previa devuelve la parte de versión previa: «2.0.14-canary.1+7» → «canary.1».
func previa(v string) string {
	v, _, _ = strings.Cut(strings.TrimSpace(v), "+")
	_, p, _ := strings.Cut(v, "-")
	return p
}

// compararPrevias sigue el orden de SemVer: por tramos, los números como números.
func compararPrevias(a, b string) int {
	switch {
	case a == b:
		return 0
	case a == "":
		return 1
	case b == "":
		return -1
	}
	ta, tb := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < len(ta) && i < len(tb); i++ {
		na, errA := strconv.ParseUint(ta[i], 10, 64)
		nb, errB := strconv.ParseUint(tb[i], 10, 64)
		c := strings.Compare(ta[i], tb[i])
		switch {
		case errA == nil && errB == nil:
			c = cmp.Compare(na, nb)
		case errA == nil:
			c = -1 // un número va antes que un texto
		case errB == nil:
			c = 1
		}
		if c != 0 {
			return c
		}
	}
	return cmp.Compare(len(ta), len(tb))
}

func partes(v string) []int {
	v = strings.TrimPrefix(strings.TrimSpace(v), "v")
	if i := strings.IndexAny(v, "-+ "); i >= 0 {
		v = v[:i]
	}
	var out []int
	for _, p := range strings.Split(v, ".") {
		n, _ := strconv.Atoi(p)
		out = append(out, n)
	}
	return out
}
