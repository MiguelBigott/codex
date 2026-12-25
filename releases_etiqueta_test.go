package main

import "testing"

func TestVersionDeEtiqueta(t *testing.T) {
	casos := map[string]string{
		"v1.0.0":           "1.0.0",
		"1.6.0":            "1.6.0",
		"artcraft-v0.41.0": "0.41.0",
		"v0.10.0":          "0.10.0",
	}
	for tag, quiere := range casos {
		if got := versionDeEtiqueta(tag); got != quiere {
			t.Errorf("versionDeEtiqueta(%q) = %q, quiere %q", tag, got, quiere)
		}
	}
	if compararVersiones(versionDeEtiqueta("artcraft-v0.41.0"), "0.41.0") != 0 {
		t.Error("ArtCraft 0.41.0 instalado no debe pedir actualización")
	}
	if compararVersiones(versionDeEtiqueta("artcraft-v0.42.0"), "0.41.0") <= 0 {
		t.Error("ArtCraft 0.42.0 debe aparecer como actualización de la 0.41.0")
	}
}

// Cada versión de la lista es más nueva que la anterior.
func TestCompararVersiones(t *testing.T) {
	orden := []string{"1.4.0", "2.0.0-beta.2", "2.0.0-beta.10", "2.0.0-rc.1", "2.0.0", "2.0.14-canary.1", "2.0.14-canary.2", "2.0.14", "2.0.14.1", "2.1"}
	for i, a := range orden {
		for j, b := range orden {
			quiere := 0
			if i < j {
				quiere = -1
			} else if i > j {
				quiere = 1
			}
			if got := compararVersiones(a, b); got != quiere {
				t.Errorf("compararVersiones(%q, %q) = %d, quiere %d", a, b, got, quiere)
			}
		}
	}
	for _, par := range [][2]string{{"1.2", "1.2.0.0"}, {"v3.0.24", "3.0.24"}, {"1.0.0+5", "1.0.0"}, {"1.0.0-rc.1+5", "1.0.0-rc.1"}} {
		if compararVersiones(par[0], par[1]) != 0 {
			t.Errorf("%q y %q son la misma versión", par[0], par[1])
		}
	}
}
