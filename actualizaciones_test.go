package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// Toda app del catálogo, instalada y con una versión más nueva publicada, sale como actualización:
// ningún campo del catálogo la puede ocultar.
func TestTodasLasAppsAvisanDeSuActualizacion(t *testing.T) {
	cat, err := cargarCatalogo()
	if err != nil {
		t.Fatal(err)
	}
	for _, app := range cat.Apps {
		if app.Ejemplo {
			continue
		}
		nueva := &Release{Version: "2.0.0", Instalador: &Archivo{Nombre: "x"}}
		if app.InstalarDesdeWeb {
			nueva.Instalador = nil
		}
		e := EstadoApp{AppCatalogo: app, Instalada: true, VersionInstalada: "1.9.9", Ultima: nueva}
		if got := e.estado(); got != "actualizacion" {
			t.Errorf("%s: con una versión nueva sale %q", app.ID, got)
		}
		e.VersionInstalada = "2.0.0"
		if got := e.estado(); got != "instalada" {
			t.Errorf("%s: al día sale %q", app.ID, got)
		}
	}
	// Sin instalador para Windows todavía no hay nada que instalar.
	e := EstadoApp{Instalada: true, VersionInstalada: "1.0.0", Ultima: &Release{Version: "2.0.0"}}
	if got := e.estado(); got != "instalada" {
		t.Errorf("sin instalador sale %q", got)
	}
	e.Instalada = false
	if got := e.estado(); got != "sin-version" {
		t.Errorf("sin instalar ni instalador sale %q", got)
	}
}

// Ghost Downloader publica la versión y sube el instalador hasta dos horas después: con la misma
// etiqueta, Codex tiene que volver a preguntar hasta que aparezca.
func TestInstaladorSubidoDespues(t *testing.T) {
	assets, consultas := "", 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/repos/") {
			consultas++
			_, _ = w.Write([]byte(`{"tag_name":"v2.0.0","assets":[` + assets + `]}`))
			return
		}
		http.Redirect(w, r, "/yo/tarde/releases/tag/v2.0.0", http.StatusFound)
	}))
	defer srv.Close()
	antes, antesWeb := apiGitHub, webGitHub
	apiGitHub, webGitHub = srv.URL, srv.URL
	limpiar := func() {
		cacheRel.mu.Lock()
		cacheRel.datos, cacheRel.limiteHasta, cacheRel.ruta = map[string]entradaCache{}, time.Time{}, ""
		cacheRel.mu.Unlock()
	}
	limpiar()
	defer func() { apiGitHub, webGitHub = antes, antesWeb; limpiar() }()

	rel, err := ultimaRelease("yo/tarde", false, false, "")
	if err != nil || rel.Instalador != nil {
		t.Fatalf("sin instalador todavía: %v %+v", err, rel)
	}
	assets = `{"name":"Tarde-Setup.exe","digest":"sha256:` + strings.Repeat("a", 64) + `"}`
	for i := 0; i < 3; i++ {
		if rel, err = ultimaRelease("yo/tarde", false, false, ""); err != nil || rel.Instalador == nil {
			t.Fatalf("el instalador ya está subido: %v %+v", err, rel)
		}
	}
	if consultas != 2 {
		t.Errorf("%d consultas a la API, debían ser 2", consultas)
	}
}
