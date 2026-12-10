package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// VLC publica su instalador en el servidor de VideoLAN: la versión sale del archivo de estado y la
// suma, del servidor oficial. Una suma que redirige a un espejo o que falta no sirve.
func TestReleaseOficial(t *testing.T) {
	suma := strings.Repeat("ab", 32)
	estado := "3.0.24\nhttp://espejo/otro.exe\nVLC 3.0.24 \"Vetinari\".\nMuchas correcciones.\n"
	modo := "bien"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/estado":
			_, _ = w.Write([]byte(estado))
		case "/3.0.24/vlc-3.0.24-win64.exe.sha256":
			switch modo {
			case "espejo":
				http.Redirect(w, r, "/espejo.sha256", http.StatusFound)
			case "otro":
				_, _ = w.Write([]byte(suma + "  otro.exe\n"))
			default:
				w.Header().Set("Last-Modified", "Mon, 21 Sep 2026 17:04:59 GMT")
				_, _ = w.Write([]byte(suma + "  vlc-3.0.24-win64.exe\n"))
			}
		case "/espejo.sha256":
			_, _ = w.Write([]byte(suma + "  vlc-3.0.24-win64.exe\n"))
		case "/3.0.24/vlc-3.0.24-win64.exe":
			w.Header().Set("Content-Length", "1234")
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	limpiar := func() {
		cacheRel.mu.Lock()
		cacheRel.datos, cacheRel.limiteHasta, cacheRel.ruta = map[string]entradaCache{}, time.Time{}, ""
		cacheRel.mu.Unlock()
	}
	limpiar()
	defer limpiar()

	app := AppCatalogo{ID: "vlc", Nombre: "VLC media player", Repo: "yo/vlc", EstadoOficial: srv.URL + "/estado",
		DescargaOficial: srv.URL + "/{version}/vlc-{version}-win64.exe", PaginaVersion: "https://ejemplo.org/{version}.html"}

	for _, m := range []string{"espejo", "otro"} {
		modo = m
		if _, err := releaseOficial(app); err == nil {
			t.Errorf("aceptó una suma que no es la oficial (%s)", m)
		}
	}
	modo = "bien"
	rel, err := releaseOficial(app)
	if err != nil {
		t.Fatal(err)
	}
	i := rel.Instalador
	if rel.Version != "3.0.24" || rel.Notas != "https://ejemplo.org/3.0.24.html" || rel.Fecha.Format("2006-01-02") != "2026-09-21" {
		t.Errorf("versión mal leída: %+v", rel)
	}
	if i == nil || i.Nombre != "vlc-3.0.24-win64.exe" || i.URL != srv.URL+"/3.0.24/vlc-3.0.24-win64.exe" || i.SHA256 != suma || i.Tamano != 1234 {
		t.Errorf("instalador: %+v", i)
	}
	if c := cambiosDe("yo/vlc"); !strings.HasPrefix(c, "VLC 3.0.24") || !strings.Contains(c, "Muchas correcciones.") || strings.Contains(c, "espejo") {
		t.Errorf("notas: %q", c)
	}
	if otra, err := releaseOficial(app); err != nil || otra != rel {
		t.Errorf("no reutilizó la versión guardada: %v", err)
	}

	for _, malo := range []string{"", "<html>\n", "../../x\n", "3.0.24/..\n"} {
		estado = malo
		if _, err := releaseOficial(app); err == nil {
			t.Errorf("aceptó el estado %q", malo)
		}
	}
}
