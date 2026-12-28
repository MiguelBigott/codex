package main

import "testing"

// Pulso: su setup no tiene modo silencioso, se registra con un nombre largo y crea su propio
// acceso directo.
func TestPulso(t *testing.T) {
	cat, err := cargarCatalogo()
	if err != nil {
		t.Fatal(err)
	}
	app, ok := (&Launcher{cat: cat}).app("pulso")
	if !ok {
		t.Fatal("Pulso no está en el catálogo")
	}
	if app.Categoria != "codex" || app.Autor != "Enmanuel Pereira" {
		t.Errorf("sección %q, autor %q", app.Categoria, app.Autor)
	}
	if !coincideNombre("Pulso · Bajo y armonía jazz", app.Registro()) || app.Exe() != "Pulso.exe" {
		t.Errorf("registro %q, ejecutable %q", app.Registro(), app.Exe())
	}
	if app.NombreAcceso() != "Pulso - Bajo y jazz" {
		t.Errorf("acceso directo %q", app.NombreAcceso())
	}
	if a := argumentosInstalador(app, `C:\x`); a != "" {
		t.Errorf("su setup no acepta argumentos y recibe %q", a)
	}
}

// Cancelar en la ventana del setup no cuenta como instalar ni como actualizar.
func TestQuedoInstalada(t *testing.T) {
	if quedoInstalada(nil, "4.0.1") {
		t.Error("cancelar la instalación no la instala")
	}
	if quedoInstalada(&Instalada{Version: "4.0.0"}, "4.0.1") {
		t.Error("cancelar la actualización deja la versión vieja")
	}
	if !quedoInstalada(&Instalada{Version: "4.0.1"}, "4.0.1") {
		t.Error("la 4.0.1 sí quedó instalada")
	}
}
