package main

import (
	"io"
	"net/http"
	"path"
	"regexp"
	"strings"
)

// Apps que publican su instalador en su propio servidor, con su suma SHA-256, y no en las releases
// de GitHub (VLC: el repositorio de GitHub es solo un espejo del código). Codex lee la última
// versión del archivo de estado que consulta el actualizador de la propia app y la suma del
// servidor oficial. El instalador puede llegar desde un espejo: solo se ejecuta si coincide con
// esa suma, como con cualquier otra app.

// VLC usa a veces cuatro números (3.0.17.4). Sin letras ni barras: la versión va en direcciones.
var reVersionOficial = regexp.MustCompile(`^\d+(?:\.\d+){1,3}$`)

// leerOficial pide un archivo de texto corto sin seguir redirecciones: la versión y la suma
// tienen que venir del servidor oficial, nunca de un espejo.
func leerOficial(direccion string) (string, http.Header, error) {
	req, err := http.NewRequest(http.MethodGet, direccion, nil)
	if err != nil {
		return "", nil, err
	}
	req.Header.Set("User-Agent", "Codex/"+Version)
	resp, err := clienteWeb.Do(req)
	if err != nil {
		return "", nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", nil, io.ErrUnexpectedEOF
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
	return string(b), resp.Header, err
}

// sumaDe busca la suma de un archivo en un texto con el formato de sha256sum.
func sumaDe(texto, nombre string) string {
	for _, linea := range strings.Split(texto, "\n") {
		campos := strings.Fields(linea)
		if len(campos) == 2 && strings.TrimPrefix(campos[1], "*") == nombre {
			if h := strings.ToLower(campos[0]); esHex64(h) {
				return h
			}
		}
	}
	return ""
}

// releaseOficial arma la última versión de la app desde su servidor oficial. El archivo de estado
// trae la versión en la primera línea, la dirección del instalador en la segunda (no se usa: la
// dirección sale del catálogo) y las novedades en las demás.
func releaseOficial(app AppCatalogo) (*Release, error) {
	fallo := msj("versionWebError", "app", app.NombreCompleto())
	estado, _, err := leerOficial(app.EstadoOficial)
	if err != nil {
		return nil, fallo
	}
	lineas := strings.SplitN(strings.ReplaceAll(estado, "\r\n", "\n"), "\n", 3)
	version := strings.TrimSpace(lineas[0])
	if !reVersionOficial.MatchString(version) {
		return nil, fallo
	}

	cacheRel.mu.Lock()
	previa := cacheRel.datos[app.Repo]
	cacheRel.mu.Unlock()
	if r := previa.Release; r != nil && r.Version == version && r.Instalador != nil && esHex64(r.Instalador.SHA256) {
		return r, nil
	}

	conVersion := func(s string) string { return strings.ReplaceAll(s, "{version}", version) }
	direccion := conVersion(app.DescargaOficial)
	nombre := path.Base(direccion)
	texto, cabeceras, err := leerOficial(direccion + ".sha256")
	if err != nil {
		return nil, fallo
	}
	suma := sumaDe(texto, nombre)
	if suma == "" {
		return nil, fallo
	}
	rel := &Release{Version: version, Tag: version, Notas: conVersion(app.PaginaVersion),
		Instalador: &Archivo{Nombre: nombre, URL: direccion, SHA256: suma}}
	if f, err := http.ParseTime(cabeceras.Get("Last-Modified")); err == nil {
		rel.Fecha = f
	}
	// El tamaño es solo para mostrarlo: si el espejo no lo dice, se sigue sin él.
	if resp, err := cliente.Head(direccion); err == nil {
		resp.Body.Close()
		if resp.StatusCode == http.StatusOK && resp.ContentLength > 0 {
			rel.Instalador.Tamano = resp.ContentLength
		}
	}
	cambios := ""
	if len(lineas) == 3 {
		cambios = recortarCambios(strings.TrimSpace(lineas[2]))
	}
	cacheRel.mu.Lock()
	cacheRel.datos[app.Repo] = entradaCache{Release: rel, Cambios: cambios, ConCambios: true}
	cacheRel.mu.Unlock()
	return rel, nil
}
