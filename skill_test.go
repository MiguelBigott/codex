package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

var appSkill = AppCatalogo{ID: "asar", Nombre: "Asar", Repo: "yo/asar", Skill: "skills/asar", Frase: "Usa asar."}

// githubFalso publica una versión del skill. lista son los archivos que GitHub dice que tiene y
// dentro los que de verdad vienen en la descarga; normalmente son los mismos.
type githubFalso struct {
	tag           string
	lista, dentro map[string]string
	modo          string
}

func (g *githubFalso) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch {
	case r.URL.Path == "/yo/asar/releases/latest":
		http.Redirect(w, r, "/yo/asar/releases/tag/"+g.tag, http.StatusFound)
	case r.URL.Path == "/repos/yo/asar/releases/latest":
		_, _ = w.Write([]byte(`{"tag_name":"` + g.tag + `","body":"notas","assets":[]}`))
	case r.URL.Path == "/repos/yo/asar/git/trees/"+g.tag:
		arbol := []map[string]string{{"path": "README.md", "mode": "100644", "type": "blob", "sha": "x"}, {"path": "skills/asar", "mode": "040000", "type": "tree", "sha": "x"}}
		for ruta, texto := range g.lista {
			arbol = append(arbol, map[string]string{"path": "skills/asar/" + ruta, "mode": g.modo, "type": "blob", "sha": huellaGit([]byte(texto))})
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"sha": "c0", "tree": arbol})
	case r.URL.Path == "/yo/asar/archive/refs/tags/"+g.tag+".zip":
		var b bytes.Buffer
		z := zip.NewWriter(&b)
		poner := func(n, texto string) { f, _ := z.Create("asar-1/" + n); _, _ = f.Write([]byte(texto)) }
		poner("README.md", "fuera del skill")
		_, _ = z.Create("asar-1/skills/asar/")
		for ruta, texto := range g.dentro {
			poner("skills/asar/"+ruta, texto)
		}
		_ = z.Close()
		_, _ = w.Write(b.Bytes())
	default:
		http.NotFound(w, r)
	}
}

func prepararSkill(t *testing.T) (*Launcher, *githubFalso, string) {
	t.Helper()
	g := &githubFalso{tag: "v1.0.0", modo: "100644"}
	g.lista = map[string]string{"SKILL.md": "uno", "scripts/a.py": "print(1)"}
	g.dentro = g.lista
	srv := httptest.NewServer(g)
	casa := t.TempDir()
	api, web, personal := apiGitHub, webGitHub, carpetaPersonal
	cacheRel.mu.Lock()
	previa := cacheRel.datos
	cacheRel.datos = map[string]entradaCache{}
	cacheRel.mu.Unlock()
	apiGitHub, webGitHub = srv.URL, srv.URL
	carpetaPersonal = func() (string, error) { return casa, nil }
	t.Setenv("CLAUDE_CONFIG_DIR", "")
	t.Cleanup(func() {
		srv.Close()
		apiGitHub, webGitHub, carpetaPersonal = api, web, personal
		cacheRel.mu.Lock()
		cacheRel.datos = previa
		cacheRel.mu.Unlock()
	})
	l := &Launcher{cat: Catalogo{Apps: []AppCatalogo{appSkill}}, datos: t.TempDir(),
		releases: map[string]*Release{}, tareas: map[string]*Tarea{}, errores: map[string]*Mensaje{}}
	return l, g, casa
}

// hacer consulta la última versión, lanza la acción y espera a que termine; devuelve el aviso.
func hacer(t *testing.T, l *Launcher, accion func(string) error) Aviso {
	t.Helper()
	rel, err := releaseSkill(appSkill)
	if err != nil {
		t.Fatal(err)
	}
	l.releases["asar"] = rel
	if err := accion("asar"); err != nil {
		t.Fatal(err)
	}
	for fin := time.Now().Add(10 * time.Second); time.Now().Before(fin); time.Sleep(5 * time.Millisecond) {
		l.mu.Lock()
		listo, aviso := l.tareas["asar"] == nil, l.aviso
		l.mu.Unlock()
		if listo {
			return aviso
		}
	}
	t.Fatal("la tarea no terminó")
	return Aviso{}
}

func leerTexto(t *testing.T, partes ...string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(partes...))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func escribirTexto(t *testing.T, texto string, partes ...string) {
	t.Helper()
	p := filepath.Join(partes...)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(texto), 0o644); err != nil {
		t.Fatal(err)
	}
}

func contar(t *testing.T, carpeta string) int {
	t.Helper()
	e, err := os.ReadDir(carpeta)
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	return len(e)
}

func TestSkillInstalarActualizarYQuitar(t *testing.T) {
	l, g, casa := prepararSkill(t)
	skills := filepath.Join(casa, ".claude", "skills")

	if a := hacer(t, l, l.Instalar); a.Error || a.Mensaje.Clave != "appInstalada" {
		t.Fatalf("instalar: %+v", a.Mensaje)
	}
	if leerTexto(t, skills, "asar", "scripts", "a.py") != "print(1)" {
		t.Error("no copió los scripts")
	}
	if _, err := os.Stat(filepath.Join(casa, ".agents")); err == nil {
		t.Error("sin otras herramientas no debería crear .agents")
	}
	if e := l.Estado().Apps[0]; e.Estado != "instalada" || e.VersionInstalada != "1.0.0" || e.CarpetaSkill != filepath.Join(skills, "asar") || e.CarpetaAjena != "" {
		t.Errorf("estado tras instalar: %+v", e)
	}

	// Lo que deja Python no cuenta como cambio. La versión nueva quita los archivos que ya no trae.
	escribirTexto(t, "x", skills, "asar", "scripts", "__pycache__", "a.pyc")
	g.tag, g.lista = "v1.1.0", map[string]string{"SKILL.md": "dos"}
	g.dentro = g.lista
	rel, err := releaseSkill(appSkill)
	if err != nil {
		t.Fatal(err)
	}
	l.releases["asar"] = rel
	if e := l.Estado().Apps[0]; e.Estado != "actualizacion" {
		t.Errorf("con una versión nueva sale %q", e.Estado)
	}
	if a := hacer(t, l, l.Instalar); a.Error || a.Mensaje.Clave != "appActualizada" {
		t.Fatalf("actualizar: %+v", a.Mensaje)
	}
	if leerTexto(t, skills, "asar", "SKILL.md") != "dos" {
		t.Error("no actualizó SKILL.md")
	}
	if _, err := os.Stat(filepath.Join(skills, "asar", "scripts")); err == nil {
		t.Error("quedaron archivos de la versión anterior")
	}
	if contar(t, skills) != 1 || contar(t, l.carpetaRespaldos()) != 0 {
		t.Error("quedaron carpetas de más")
	}

	if a := hacer(t, l, l.Desinstalar); a.Error || a.Mensaje.Clave != "appDesinstalada" {
		t.Fatalf("desinstalar: %+v", a.Mensaje)
	}
	if contar(t, skills) != 0 || l.Estado().Apps[0].Instalada {
		t.Error("no se quitó")
	}
}

// Con la CLI de Codex de OpenAI o Antigravity se instala también en la carpeta que ellas leen.
func TestSkillOtrasHerramientas(t *testing.T) {
	l, _, casa := prepararSkill(t)
	escribirTexto(t, "", casa, ".codex", "config.toml")
	hacer(t, l, l.Instalar)
	for _, d := range []string{".claude", ".agents"} {
		if leerTexto(t, casa, d, "skills", "asar", "SKILL.md") != "uno" {
			t.Errorf("falta en %s", d)
		}
	}
	hacer(t, l, l.Desinstalar)
	if contar(t, filepath.Join(casa, ".claude", "skills"))+contar(t, filepath.Join(casa, ".agents", "skills")) != 0 {
		t.Error("no se quitó de las dos carpetas")
	}
}

// Una carpeta que Codex no instaló no se toca sin preguntar, y al reemplazarla se guarda.
func TestSkillAjeno(t *testing.T) {
	l, _, casa := prepararSkill(t)
	mia := filepath.Join(casa, ".claude", "skills", "asar")
	escribirTexto(t, "mío", mia, "SKILL.md")
	l.releases["asar"], _ = releaseSkill(appSkill)
	if e := l.Estado().Apps[0]; e.Instalada || e.CarpetaAjena != mia {
		t.Errorf("no reconoce la carpeta ajena: %+v", e)
	}
	if err := l.Instalar("asar"); err == nil || comoMensaje(err).Clave != "skillAjeno" {
		t.Errorf("debería negarse: %v", err)
	}
	if err := l.Desinstalar("asar"); err == nil {
		t.Error("no debería desinstalar lo que no instaló")
	}
	if leerTexto(t, mia, "SKILL.md") != "mío" {
		t.Fatal("tocó la carpeta ajena")
	}
	if a := hacer(t, l, l.ReemplazarSkill); a.Error || a.Mensaje.Clave != "skillRespaldado" {
		t.Fatalf("reemplazar: %+v", a.Mensaje)
	}
	if leerTexto(t, mia, "SKILL.md") != "uno" {
		t.Error("no la reemplazó")
	}
	g, _ := filepath.Glob(filepath.Join(l.carpetaRespaldos(), "asar-*", "SKILL.md"))
	if len(g) != 1 || leerTexto(t, g[0]) != "mío" {
		t.Error("no guardó la carpeta anterior")
	}
}

// Los cambios hechos a mano se guardan al actualizar y al desinstalar.
func TestSkillConCambios(t *testing.T) {
	l, _, casa := prepararSkill(t)
	mia := filepath.Join(casa, ".claude", "skills", "asar")
	hacer(t, l, l.Instalar)
	escribirTexto(t, "retocado", mia, "SKILL.md")
	if a := hacer(t, l, l.Instalar); a.Mensaje.Clave != "skillRespaldado" || leerTexto(t, mia, "SKILL.md") != "uno" {
		t.Errorf("reinstalar con cambios: %+v", a.Mensaje)
	}
	escribirTexto(t, "nota", mia, "notas.md")
	if a := hacer(t, l, l.Desinstalar); a.Mensaje.Clave != "skillQuitadoRespaldo" {
		t.Errorf("desinstalar con cambios: %+v", a.Mensaje)
	}
	if contar(t, l.carpetaRespaldos()) != 2 {
		t.Error("faltan respaldos")
	}
}

// Si lo descargado no es exactamente lo publicado, no se instala nada ni se pierde lo anterior.
func TestSkillNoCoincide(t *testing.T) {
	casos := map[string]func(*githubFalso){
		"archivo cambiado": func(g *githubFalso) {
			g.dentro = map[string]string{"SKILL.md": "otro", "scripts/a.py": "print(1)"}
		},
		"archivo de más": func(g *githubFalso) {
			g.dentro = map[string]string{"SKILL.md": "uno", "scripts/a.py": "print(1)", "extra": "x"}
		},
		"archivo de menos": func(g *githubFalso) { g.dentro = map[string]string{"SKILL.md": "uno"} },
		"sin SKILL.md":     func(g *githubFalso) { g.lista = map[string]string{"a": "1"}; g.dentro = g.lista },
		"enlace simbólico": func(g *githubFalso) { g.modo = "120000" },
		"ruta que se sale": func(g *githubFalso) {
			g.lista = map[string]string{"SKILL.md": "uno", "../../../fuera": "x"}
			g.dentro = g.lista
		},
	}
	for nombre, cambiar := range casos {
		t.Run(nombre, func(t *testing.T) {
			l, g, casa := prepararSkill(t)
			hacer(t, l, l.Instalar)
			g.tag = "v2.0.0"
			cambiar(g)
			if a := hacer(t, l, l.Instalar); !a.Error || a.Mensaje.Clave != "skillNoCoincide" {
				t.Errorf("aviso: %+v", a.Mensaje)
			}
			if e := l.Estado().Apps[0]; e.VersionInstalada != "1.0.0" || leerTexto(t, casa, ".claude", "skills", "asar", "SKILL.md") != "uno" {
				t.Error("se perdió la versión anterior")
			}
			if contar(t, filepath.Join(casa, ".claude", "skills")) != 1 {
				t.Error("quedaron restos")
			}
		})
	}
}

func TestHarnessGrill(t *testing.T) {
	cat, err := cargarCatalogo()
	if err != nil {
		t.Fatal(err)
	}
	app, ok := (&Launcher{cat: cat}).app("harness-grill")
	if !ok || app.Categoria != "codex" || app.Autor != "Mauricio Poblete" || app.nombreSkill() != "harness-grill" {
		t.Fatalf("Harness Grill en el catálogo: %v %+v", ok, app)
	}
	for _, id := range idiomas[1:] {
		if !strings.Contains(app.Traducciones[id].Frase, "harness-grill") {
			t.Errorf("%s: la frase no nombra el skill", id)
		}
	}
	// La huella es la misma que calcula Git: git hash-object de un archivo con «hola\n».
	if h := huellaGit([]byte("hola\n")); h != "5c1b14949828006ed75a3e8858957f86a2f7e2eb" {
		t.Errorf("huella de Git: %s", h)
	}
}
