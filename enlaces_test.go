package main

import "testing"

// Codex solo abre enlaces del catálogo y de las versiones: todos los que muestra la interfaz
// (sitio web, GitHub, «Versiones» y notas) tienen que estar permitidos, y ningún otro.
func TestEnlacesPermitidos(t *testing.T) {
	s := &servidor{l: &Launcher{
		cat: Catalogo{Apps: []AppCatalogo{
			{ID: "app", Nombre: "App", Repo: "yo/app", Web: "https://ejemplo.dev/app"},
			{ID: "sinrepo", Nombre: "Sin repo"},
		}},
		releases: map[string]*Release{"app": {Version: "1.0.0", Notas: "https://github.com/yo/app/releases/tag/v1.0.0"}},
		tareas:   map[string]*Tarea{}, errores: map[string]*Mensaje{},
	}}
	for _, u := range []string{
		"https://ejemplo.dev/app",
		"https://github.com/yo/app",
		"https://github.com/yo/app/releases",
		"https://github.com/yo/app/releases/tag/v1.0.0",
		"https://github.com/" + repoLauncher,
	} {
		if !s.enlacePermitido(u) {
			t.Errorf("debería abrir %s", u)
		}
	}
	for _, u := range []string{"", "/releases", "https://github.com/otro/app/releases", "https://github.com/yo/app/issues",
		"http://github.com/yo/app", "file:///C:/Windows/System32/calc.exe"} {
		if s.enlacePermitido(u) {
			t.Errorf("no debería abrir %q", u)
		}
	}
}
