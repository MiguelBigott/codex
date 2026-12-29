package main

import (
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows/registry"
)

// Instalada describe una app encontrada en el registro de Windows (las mismas entradas
// que muestra Configuración → Aplicaciones instaladas).
type Instalada struct {
	Version     string
	Carpeta     string
	Icono       string
	Desinstalar string // comando silencioso si existe, si no el normal
	Silencioso  bool
	Maquina     bool // la entrada de desinstalación está en HKLM y puede requerir elevación
}

const claveDesinstalar = `Software\Microsoft\Windows\CurrentVersion\Uninstall`

// carpetaInstalacionRegistrada devuelve InstallDir de los MSI de ArtCraft, aunque no hayan
// publicado una entrada DisplayName en la lista de apps instaladas.
func carpetaInstalacionRegistrada(app AppCatalogo) string {
	for _, acceso := range []uint32{registry.WOW64_64KEY, registry.WOW64_32KEY} {
		k, err := registry.OpenKey(registry.LOCAL_MACHINE, `Software\`+app.Registro(), registry.QUERY_VALUE|acceso)
		if err != nil {
			continue
		}
		dir, _, _ := k.GetStringValue("InstallDir")
		k.Close()
		if dir = strings.Trim(strings.TrimSpace(dir), `"`); dir != "" {
			return filepath.Clean(os.ExpandEnv(dir))
		}
	}
	return ""
}

// iconoDeMSI devuelve una copia del icono, no el ejecutable real. No se debe usar como destino
// del acceso directo aunque el archivo tenga extensión .exe.
func esCacheInstaladorWindows(ruta string) bool {
	windows := os.Getenv("WINDIR")
	if windows == "" {
		return false
	}
	limpia := func(p string) string {
		return strings.TrimRight(strings.ToLower(filepath.Clean(p)), `\`)
	}
	ruta, raiz := limpia(ruta), limpia(filepath.Join(windows, "Installer"))
	return ruta == raiz || strings.HasPrefix(ruta, raiz+`\`)
}

// coincideNombre dice si el DisplayName del registro es el de la app: igual, o el nombre seguido
// de su versión («Recordly 1.4.0», como registran los instaladores de electron-builder, o
// «ytm-rs version 0.4.0», el nombre por defecto de Inno Setup). Tras el espacio tiene que venir
// un número, así «Recordly Helper» no cuenta.
func coincideNombre(registrado, nombre string) bool {
	r := strings.TrimSpace(registrado)
	if strings.EqualFold(r, nombre) {
		return true
	}
	if nombre == "" || len(r) <= len(nombre)+1 || !strings.EqualFold(r[:len(nombre)], nombre) || r[len(nombre)] != ' ' {
		return false
	}
	resto := strings.ToLower(r[len(nombre)+1:])
	resto = strings.TrimPrefix(strings.TrimPrefix(resto, "version "), "v")
	return resto != "" && resto[0] >= '0' && resto[0] <= '9'
}

// instalada busca la app en Windows por su nombre actual y, si no está, por los anteriores.
func (a AppCatalogo) instalada() *Instalada {
	if a.Skill != "" {
		return a.skillInstalado() // un skill no está en el registro de Windows
	}
	for _, nombre := range append([]string{a.Registro()}, a.NombresAnteriores...) {
		if inst := buscarInstalada(nombre); inst != nil {
			return inst
		}
	}
	return nil
}

// buscarInstalada busca por DisplayName en HKLM (64 y 32 bits) y HKCU.
func buscarInstalada(nombre string) *Instalada {
	lugares := []struct {
		raiz   registry.Key
		acceso uint32
	}{
		{registry.LOCAL_MACHINE, registry.WOW64_64KEY},
		{registry.LOCAL_MACHINE, registry.WOW64_32KEY},
		{registry.CURRENT_USER, 0},
	}
	for _, l := range lugares {
		k, err := registry.OpenKey(l.raiz, claveDesinstalar, registry.READ|l.acceso)
		if err != nil {
			continue
		}
		subs, _ := k.ReadSubKeyNames(-1)
		k.Close()
		for _, s := range subs {
			sk, err := registry.OpenKey(l.raiz, claveDesinstalar+`\`+s, registry.QUERY_VALUE|l.acceso)
			if err != nil {
				continue
			}
			dn, _, _ := sk.GetStringValue("DisplayName")
			if !coincideNombre(dn, nombre) {
				sk.Close()
				continue
			}
			inst := &Instalada{Maquina: l.raiz == registry.LOCAL_MACHINE}
			inst.Version, _, _ = sk.GetStringValue("DisplayVersion")
			inst.Carpeta, _, _ = sk.GetStringValue("InstallLocation")
			inst.Icono, _, _ = sk.GetStringValue("DisplayIcon")
			if q, _, err := sk.GetStringValue("QuietUninstallString"); err == nil && q != "" {
				inst.Desinstalar, inst.Silencioso = q, true
			} else {
				inst.Desinstalar, _, _ = sk.GetStringValue("UninstallString")
			}
			sk.Close()
			return inst
		}
	}
	return nil
}

// ejecutableDe devuelve la ruta del .exe de la app instalada. Prueba, en orden: la carpeta
// que registró el instalador, la que guarda en HKLM\Software\<App>\InstallDir (los MSI de
// ArtCraft), la carpeta de Codex y el icono registrado.
func ejecutableDe(app AppCatalogo, inst *Instalada) string {
	carpetas := []string{strings.Trim(inst.Carpeta, `"`)}
	carpetas = append(carpetas, carpetaInstalacionRegistrada(app))
	carpetas = append(carpetas, filepath.Join(carpetaSuite(), app.NombreCompleto()))
	for _, c := range carpetas {
		if c == "" {
			continue
		}
		p := filepath.Join(c, app.Exe())
		if _, err := os.Stat(p); err == nil && !esCacheInstaladorWindows(p) {
			return p
		}
	}
	// DisplayIcon suele ser la ruta del .exe, a veces con ",0" al final.
	ico := strings.Trim(inst.Icono, `"`)
	if i := strings.LastIndex(ico, ","); i > 0 && !strings.Contains(ico[i:], `\`) {
		ico = ico[:i]
	}
	if strings.EqualFold(filepath.Ext(ico), ".exe") && !esCacheInstaladorWindows(ico) {
		if _, err := os.Stat(ico); err == nil {
			return ico
		}
	}
	return ""
}

// separarComando divide un comando del registro en ejecutable y argumentos.
func separarComando(cmd string) (exe, args string) {
	cmd = strings.TrimSpace(cmd)
	if strings.HasPrefix(cmd, `"`) {
		if fin := strings.Index(cmd[1:], `"`); fin >= 0 {
			return cmd[1 : fin+1], strings.TrimSpace(cmd[fin+2:])
		}
	}
	if i := strings.Index(strings.ToLower(cmd), ".exe"); i >= 0 {
		return cmd[:i+4], strings.TrimSpace(cmd[i+4:])
	}
	return cmd, ""
}
