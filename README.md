<div align="center">

<img src="build/logo.png" alt="Logo de Codex" width="96">

# Codex

> Un solo lugar para **instalar, actualizar y abrir** mis apps de Windows: eliges una app, Codex baja su instalador oficial, verifica su firma SHA-256 y la deja lista.

[![Versión](https://img.shields.io/badge/versión-v0.6.1-ffb454)](CHANGELOG.md)
[![CI](https://github.com/MiguelBigott/codex/actions/workflows/ci.yml/badge.svg)](https://github.com/MiguelBigott/codex/actions/workflows/ci.yml)
[![Go](https://img.shields.io/badge/Go-1.27+-00ADD8?logo=go&logoColor=white)](https://go.dev)
[![Windows](https://img.shields.io/badge/Windows-10%20·%2011-0078D4)](#-instalación)
[![Apps](https://img.shields.io/badge/apps-35-c9a45c)](#-catálogo)
[![Licencia](https://img.shields.io/badge/licencia-MIT-3f9d6e)](LICENSE)

[Historial de versiones](CHANGELOG.md) · [Releases](../../releases) · [Descargar el instalador](../../releases/latest)

<img src="https://github.com/MiguelBigott/codex/raw/estadisticas/estadisticas.svg" alt="Actividad del repositorio en los últimos 30 días" width="100%">

<sub>Panel de actividad generado a diario por <a href=".github/workflows/estadisticas.yml">GitHub Actions</a>, sin servicios de terceros.</sub>

</div>

---

## 📖 Índice

- [Funciones](#-funciones)
- [Catálogo](#-catálogo)
- [Stack](#-stack)
- [Instalación](#-instalación)
- [Compilar](#️-compilar)
- [Añadir una app](#-añadir-una-app)
- [Seguridad](#-seguridad)
- [Licencia](#️-licencia)
- [Créditos](#️-créditos)

## ✨ Funciones

- **La biblioteca**: las apps del catálogo en cuadrícula o en tabla, con filtros (todas, instaladas, con actualización, sin instalar), orden y búsqueda.
- **Panel de detalles**: un clic en una app abre su página, como en el launcher de ArtCraft: titular, descripción, funciones y plataformas, y de la última versión el número, la fecha, el tamaño y las novedades. Está en español y en inglés (se abre en el idioma de Codex y un botón ES / EN lo cambia); las flechas pasan de app y Esc lo cierra.
- **Sabe qué tienes**: detecta qué apps están instaladas y en qué versión leyendo el registro de Windows, aunque no las hayas instalado desde Codex.
- **Siempre al día**: consulta la última versión de cada app en sus releases de GitHub y marca las que tienen actualización. Mira primero la página pública de releases, que no cuenta para el límite de consultas de GitHub, y usa la API solo cuando hay una versión nueva; si GitHub pausa las consultas, sigue mostrando las últimas versiones conocidas. VLC no publica en GitHub: su versión y su suma SHA-256 salen del servidor oficial de VideoLAN.
- **Instala con un clic**: baja el instalador, **verifica su SHA-256** y lo ejecuta como administrador (Windows muestra el aviso de UAC). Acepta setups `.exe` (NSIS e Inno Setup) y paquetes `.msi`, y también desinstala.
- **También skills**: los que se publican en GitHub se instalan, se actualizan y se quitan como una app más. Codex copia la carpeta del skill en la de Claude Code (y en `~/.agents/skills` si usas la CLI de Codex de OpenAI o Antigravity), y «Usar» muestra la frase para pedírselo al agente.
- **Accesos directos**: crea uno para cada app instalada del catálogo, tanto las propias como las de ArtCraft; al iniciar, repara los que falten y actualiza los que apunten a una ruta anterior.
- **Se actualiza solo**: avisa cuando hay una versión nueva del propio launcher y se pone al día con un clic.
- **Skin «Vitrina»**: limpio, al estilo Apple. En cuadrícula, cada colección abre con su nombre grande, una tira con sus iconos y losas redondeadas; en tabla, una barra lateral con filtros y colecciones y las apps en listas agrupadas, como los Ajustes de macOS. Modo oscuro por defecto, con los colores del iPhone, y modo claro, que se cambian con un botón de sol y luna. «Abrir» va en azul; «Instalar» y «Actualizar», en naranja.
- **Ventana propia**: ventana nativa de Windows (WebView2) con su icono nítido en la barra de tareas, sin barra de título del sistema.
- **En segundo plano**: al cerrar la ventana, Codex sigue en la bandeja del sistema (clic en el icono para volver, clic derecho para salir), y puede abrirse solo al iniciar sesión. Las dos opciones están en Ajustes.
- **8 idiomas**: español, inglés, francés, alemán, ruso, portugués, chino y japonés. Por defecto usa el idioma del PC (si no es ninguno de esos, inglés), y se puede elegir otro en Ajustes.

## 📚 Catálogo

La tabla numera las apps en el orden del catálogo, desde ClipVault (01) hasta PixelPerch (35). En la sección Codex, Pulso es de Enmanuel Pereira y Harness Grill, que es un skill y no un programa, de Mauricio Poblete. Los colores de ArtCraft son los mismos que en su propio launcher. La colección Gallery reúne apps de terceros: Orchard, SolidCraft, MailCraft (de la comunidad, que el launcher de ArtCraft también instala), OBS Studio, Recordly, Concat, Aeri (antes ytm-rs), Ghost Downloader, Arke, VLC media player y PixelPerch.

| # | App | Qué hace | Autor | Repositorio |
|---|---|---|---|---|
| 01 | <img src="https://raw.githubusercontent.com/MiguelBigott/clipvault/main/build/logo.png" width="20" alt=""> **ClipVault** | Descarga de video y audio · MP4 o MP3 con portada y metadatos | Miguel Bigott | [MiguelBigott/clipvault](https://github.com/MiguelBigott/clipvault) |
| 02 | <img src="https://raw.githubusercontent.com/MiguelBigott/pngwebp/main/build/logo.png" width="20" alt=""> **PngWebp** | Conversión de imágenes a WebP · PNG o JPG con la máxima calidad y el menor peso | Miguel Bigott | [MiguelBigott/pngwebp](https://github.com/MiguelBigott/pngwebp) |
| 03 | <img src="https://raw.githubusercontent.com/MiguelBigott/pdfepub/main/build/logo.png" width="20" alt=""> **PdfEpub** | Conversión de PDF a EPUB · Libros con portada, datos y capítulos editables | Miguel Bigott | [MiguelBigott/pdfepub](https://github.com/MiguelBigott/pdfepub) |
| 04 | <img src="https://raw.githubusercontent.com/MiguelBigott/call-counter/main/logo-contador.png" width="20" alt=""> **Call Counter** | Contador de llamadas · Métricas diarias y mensuales, con reportes en Excel y PDF | Miguel Bigott | [MiguelBigott/call-counter](https://github.com/MiguelBigott/call-counter) |
| 05 | <img src="https://raw.githubusercontent.com/MiguelBigott/easy-grid/main/assets/logo.png" width="20" alt=""> **Easy Grid** | Collages de fotos y recortes · Pega recortes con Ctrl+V y copia el collage listo para enviar | Miguel Bigott | [MiguelBigott/easy-grid](https://github.com/MiguelBigott/easy-grid) |
| 06 | <img src="https://raw.githubusercontent.com/Mrgamessurvivor/Pulso/HEAD/docs/pulso.svg" width="20" alt=""> **Pulso** | Bajo eléctrico y armonía jazz desde cero · 24 lecciones, partituras, escalas y una banda para practicar sin conexión | Enmanuel Pereira | [Mrgamessurvivor/Pulso](https://github.com/Mrgamessurvivor/Pulso) |
| 07 | <img src="https://raw.githubusercontent.com/MiguelBigott/codex/main/iconos/harness-grill.svg" width="20" alt=""> **Harness Grill** | Convierte tu idea en un proyecto listo para agentes · Skill para Claude Code, Codex CLI y Antigravity | Mauricio Poblete | [mauricloudz/harness-grill](https://github.com/mauricloudz/harness-grill) |
| 08 | <img src="https://raw.githubusercontent.com/storytold/photocraft/HEAD/assets/app-icon/hicolor/256x256/apps/ai.storyteller.photocraft.png" width="20" alt=""> **PhotoCraft** | Edición de imágenes | [ArtCraft](https://getartcraft.com) | [storytold/photocraft](https://github.com/storytold/photocraft) |
| 09 | <img src="https://raw.githubusercontent.com/storytold/vectorcraft/HEAD/assets/app-icon/hicolor/256x256/apps/ai.storyteller.vectorcraft.png" width="20" alt=""> **VectorCraft** | Ilustración vectorial | [ArtCraft](https://getartcraft.com) | [storytold/vectorcraft](https://github.com/storytold/vectorcraft) |
| 10 | <img src="https://raw.githubusercontent.com/storytold/filmcraft/HEAD/assets/app-icon/hicolor/256x256/apps/ai.storyteller.filmcraft.png" width="20" alt=""> **FilmCraft** | Edición de video, color y sonido | [ArtCraft](https://getartcraft.com) | [storytold/filmcraft](https://github.com/storytold/filmcraft) |
| 11 | <img src="https://raw.githubusercontent.com/storytold/lightcraft/HEAD/assets/app-icon/hicolor/256x256/apps/ai.storyteller.lightcraft.png" width="20" alt=""> **LightCraft** | Revelado y edición de fotos | [ArtCraft](https://getartcraft.com) | [storytold/lightcraft](https://github.com/storytold/lightcraft) |
| 12 | <img src="https://raw.githubusercontent.com/storytold/pdfcraft/HEAD/assets/app-icon/hicolor/256x256/apps/ai.storyteller.pdfcraft.png" width="20" alt=""> **PdfCraft** | Leer, organizar y proteger PDF | [ArtCraft](https://getartcraft.com) | [storytold/pdfcraft](https://github.com/storytold/pdfcraft) |
| 13 | <img src="https://raw.githubusercontent.com/storytold/effectcraft/HEAD/assets/app-icon/hicolor/256x256/apps/ai.storyteller.effectcraft.png" width="20" alt=""> **EffectCraft** | Gráficos en movimiento y efectos visuales | [ArtCraft](https://getartcraft.com) | [storytold/effectcraft](https://github.com/storytold/effectcraft) |
| 14 | <img src="https://raw.githubusercontent.com/storytold/designcraft/HEAD/assets/app-icon/hicolor/256x256/apps/ai.storyteller.designcraft.png" width="20" alt=""> **DesignCraft** | Maquetación de páginas | [ArtCraft](https://getartcraft.com) | [storytold/designcraft](https://github.com/storytold/designcraft) |
| 15 | <img src="https://raw.githubusercontent.com/storytold/figcraft/HEAD/assets/app-icon/hicolor/256x256/apps/ai.storyteller.figcraft.png" width="20" alt=""> **FigCraft** | Diseño de interfaces y prototipos | [ArtCraft](https://getartcraft.com) | [storytold/figcraft](https://github.com/storytold/figcraft) |
| 16 | <img src="https://raw.githubusercontent.com/storytold/texturecraft/HEAD/assets/app-icon/hicolor/256x256/apps/ai.storyteller.texturecraft.png" width="20" alt=""> **TextureCraft** | Pintura de texturas 3D | [ArtCraft](https://getartcraft.com) | [storytold/texturecraft](https://github.com/storytold/texturecraft) |
| 17 | <img src="https://raw.githubusercontent.com/storytold/materialcraft/HEAD/assets/app-icon/hicolor/256x256/apps/ai.storyteller.materialcraft.png" width="20" alt=""> **MaterialCraft** | Diseño de materiales procedurales | [ArtCraft](https://getartcraft.com) | [storytold/materialcraft](https://github.com/storytold/materialcraft) |
| 18 | <img src="https://raw.githubusercontent.com/storytold/wordcraft/HEAD/assets/app-icon/hicolor/256x256/apps/ai.storyteller.wordcraft.png" width="20" alt=""> **WordCraft** | Escritura y diseño de documentos | [ArtCraft](https://getartcraft.com) | [storytold/wordcraft](https://github.com/storytold/wordcraft) |
| 19 | <img src="https://raw.githubusercontent.com/storytold/soundcraft/HEAD/assets/app-icon/hicolor/256x256/apps/ai.storyteller.soundcraft.png" width="20" alt=""> **SoundCraft** | Grabación, edición y mezcla de audio | [ArtCraft](https://getartcraft.com) | [storytold/soundcraft](https://github.com/storytold/soundcraft) |
| 20 | <img src="https://raw.githubusercontent.com/storytold/deckcraft/HEAD/assets/app-icon/hicolor/256x256/apps/ai.storyteller.deckcraft.png" width="20" alt=""> **DeckCraft** | Presentaciones y diapositivas | [ArtCraft](https://getartcraft.com) | [storytold/deckcraft](https://github.com/storytold/deckcraft) |
| 21 | <img src="https://raw.githubusercontent.com/storytold/cadcraft/HEAD/assets/app-icon/hicolor/256x256/apps/ai.storyteller.cadcraft.png" width="20" alt=""> **CADCraft** | Diseño y dibujo técnico | [ArtCraft](https://getartcraft.com) | [storytold/cadcraft](https://github.com/storytold/cadcraft) |
| 22 | <img src="https://raw.githubusercontent.com/storytold/gridcraft/HEAD/assets/app-icon/hicolor/256x256/apps/ai.storyteller.gridcraft.png" width="20" alt=""> **GridCraft** | Hojas de cálculo y datos | [ArtCraft](https://getartcraft.com) | [storytold/gridcraft](https://github.com/storytold/gridcraft) |
| 23 | <img src="https://raw.githubusercontent.com/storytold/craft-anything/HEAD/assets/app-icon/hicolor/256x256/apps/ai.storyteller.craft-anything.png" width="20" alt=""> **Craft Anything** | Descubre cómo funciona cualquier programa y crea el tuyo | [ArtCraft](https://getartcraft.com) | [storytold/craft-anything](https://github.com/storytold/craft-anything) |
| 24 | <img src="https://raw.githubusercontent.com/storytold/anicraft/HEAD/assets/app-icon/hicolor/128x128/apps/ai.storyteller.anicraft.png" width="20" alt=""> **AniCraft** | Animación vectorial 2D | [ArtCraft](https://getartcraft.com) | [storytold/anicraft](https://github.com/storytold/anicraft) |
| 25 | <img src="https://raw.githubusercontent.com/sfg5453/orchard/HEAD/mobile/assets/icon.png" width="20" alt=""> **Orchard** | Reproductor de música para escritorio | [SFG545](https://sfg545.dev/orchard) | [sfg5453/orchard](https://github.com/sfg5453/orchard) |
| 26 | <img src="https://raw.githubusercontent.com/tangency-labs/solidcraft/HEAD/assets/icons/app/linux/exports/hicolor/256x256/apps/io.tangencylabs.solidcraft.png" width="20" alt=""> **SolidCraft** | CAD 3D paramétrico | [Tangency Labs](https://solidcraft.io) | [tangency-labs/solidcraft](https://github.com/tangency-labs/solidcraft) |
| 27 | <img src="https://raw.githubusercontent.com/UCS-Care-Group/mailcraft/HEAD/assets/app-icon/hicolor/256x256/apps/io.github.billsecond.mailcraft.png" width="20" alt=""> **MailCraft** | Correo, calendario y contactos | [UCS Care Group](https://mailcraft.work) | [UCS-Care-Group/mailcraft](https://github.com/UCS-Care-Group/mailcraft) |
| 28 | **OBS Studio** | Grabación y transmisión de video en directo | [OBS Project](https://obsproject.com) | [obsproject/obs-studio](https://github.com/obsproject/obs-studio) |
| 29 | <img src="https://raw.githubusercontent.com/webadderallorg/recordly/HEAD/icons/icons/png/256x256.png" width="20" alt=""> **Recordly** | Grabación de pantalla para videos de demostración | [webadderall](https://recordly.dev) | [webadderallorg/recordly](https://github.com/webadderallorg/recordly) |
| 30 | <img src="https://raw.githubusercontent.com/jub0t/concat/HEAD/assets/icons/concat_logo_256.png" width="20" alt=""> **Concat** | Editor de video gratuito y de código abierto | [jub0t](https://concatapp.com) | [jub0t/concat](https://github.com/jub0t/concat) |
| 31 | <img src="https://raw.githubusercontent.com/grapedjuice/ytm-rs/HEAD/assets/icon/icon.png" width="20" alt=""> **Aeri** | Reproductor de música nativo y liviano | [grapedjuice](https://aerimusic.app/) | [grapedjuice/ytm-rs](https://github.com/grapedjuice/ytm-rs) |
| 32 | <img src="https://raw.githubusercontent.com/XiaoYouChR/Ghost-Downloader-3/HEAD/app/assets/logo.png" width="20" alt=""> **Ghost Downloader** | Gestor de descargas rápido para todo tipo de enlaces | [XiaoYouChR](https://gd.xychr.com/) | [XiaoYouChR/Ghost-Downloader-3](https://github.com/XiaoYouChR/Ghost-Downloader-3) |
| 33 | <img src="https://raw.githubusercontent.com/Koimsurai/Arke/HEAD/crates/app/assets/brand/arke-96.png" width="20" alt=""> **Arke** | Explorador de archivos rápido que nunca se congela | [Koimsurai](https://github.com/Koimsurai) | [Koimsurai/Arke](https://github.com/Koimsurai/Arke) |
| 34 | <img src="https://raw.githubusercontent.com/videolan/vlc/HEAD/share/icons/256x256/vlc.png" width="20" alt=""> **VLC media player** | Reproductor de video y audio para casi cualquier formato | [VideoLAN](https://www.videolan.org/vlc/) | [videolan/vlc](https://github.com/videolan/vlc) |
| 35 | <img src="https://raw.githubusercontent.com/Rover1218/PixelPerch/HEAD/package/content/Assets/logo.png" width="20" alt=""> **PixelPerch** | Isla dinámica y dock de cristal para Windows 11 | [Rover1218](https://github.com/Rover1218) | [Rover1218/PixelPerch](https://github.com/Rover1218/PixelPerch) |

Cada app nueva entra al catálogo cuando tiene su primera versión publicada.

## 🧱 Stack

| Capa | Tecnología |
|---|---|
| Aplicación | [Go](https://go.dev): servidor local con la biblioteca estándar |
| Ventana | [WebView2](https://developer.microsoft.com/microsoft-edge/webview2/) con [go-webview2](https://github.com/jchv/go-webview2) |
| Interfaz | HTML, CSS y JavaScript embebidos (`go:embed`), tipografías Inter y Space Mono |
| Versiones | API de releases de GitHub, con caché por ETag |
| Instalador | [NSIS](https://nsis.sourceforge.io) |
| CI | GitHub Actions |

## 📦 Instalación

Descarga `Codex-Setup-<versión>.exe` desde [Releases](../../releases/latest) y ejecútalo.

- Todo queda en `C:\Program Files\Codex`: el launcher (`Codex.exe`) y una subcarpeta por app (`C:\Program Files\Codex\<App>`).
- La configuración vive en `%LOCALAPPDATA%\Codex`.
- El instalador ofrece crear un acceso directo en el escritorio.
- Codex también crea el acceso directo de cada app instalada y comprueba los enlaces existentes al iniciar.

## 🛠️ Compilar

Requisitos: [Go](https://go.dev/dl) 1.27 o superior, [NSIS](https://nsis.sourceforge.io) y go-winres (`go install github.com/tc-hib/go-winres@latest`).

```powershell
.\build\compilar.ps1
```

Genera `dist\Codex.exe` y `dist\Codex-Setup-<versión>.exe`. La versión se toma de `const Version` en `main.go`.

El logo «Códice cerrado» se define en `build/generar_logo.py`, que escribe `web/logo.svg`, `build/logo.png`, `build/app.ico` (con una versión simplificada para 16-32 px) y `build/lateral.bmp` (requiere Python con Pillow y Microsoft Edge):

```powershell
python build\generar_logo.py
```

Para revisar la interfaz en un navegador, sin ventana, ejecuta el launcher con `CODEX_NAVEGADOR=1`: la dirección queda en `%LOCALAPPDATA%\Codex\url-desarrollo.txt`.

<details>
<summary>Cómo está hecho</summary>

| Archivo | Contenido |
|---|---|
| `main.go` | Arranque, instancia única y ventana |
| `ventana.go` | Ventana nativa sin barra de título (el encabezado de la interfaz hace de barra) |
| `servidor.go` | Servidor local (solo `127.0.0.1`, con clave por sesión) que usa la interfaz |
| `launcher.go` | Estado, revisión de versiones, descargas verificadas e instalaciones (NSIS, Inno Setup y MSI) |
| `releases.go` | Consulta a la API de GitHub y sumas SHA-256 |
| `instalados.go` | Apps instaladas según el registro de Windows |
| `skill.go` | Skills para agentes: descarga verificada, instalación, actualización y desinstalación |
| `elevar.go` | Ejecución como administrador (UAC) |
| `catalogo.go`, `catalogo.json` | El catálogo de apps |
| `detalles.go`, `detalles.json` | Las páginas del panel de detalles (titular, descripción, funciones y plataformas), en español y en inglés |
| `web/` | Interfaz (HTML, CSS y JS) |
| `build/` | Logo, instalador NSIS y script de compilación |

</details>

## ➕ Añadir una app

Cada app vive en su propio repositorio público y se define en [`catalogo.json`](catalogo.json):

| Campo | Para qué |
|---|---|
| `id` | Identificador único |
| `nombre` + `sufijo` | Se muestran juntos (`Clip` + `vault`) |
| `descripcion`, `similar` | Las líneas bajo el nombre, en español |
| `traducciones` | Las mismas líneas en otros idiomas: `{"en": {"descripcion": "…", "similar": "…"}}`; lo que falte se muestra en español |
| `autor` | Crédito para apps de terceros («de ArtCraft») |
| `color` | Color de la app (icono de respaldo) |
| `icono` | URL `https` de su icono oficial (opcional) |
| `categoria` | Sección donde aparece |
| `repo` | Repositorio de GitHub (`usuario/repo`) donde publica sus versiones |
| `web` | Sitio web (opcional) |
| `formato` | `nsis` (setup `.exe`, por defecto), `msi` o `inno` (setup de Inno Setup) |
| `propiedadCarpeta` | Solo MSI: propiedad que fija la carpeta (p. ej. `INSTALLFOLDER`) |
| `nombreRegistro` | Nombre con el que se registra en Windows (por defecto `nombre`+`sufijo`) |
| `nombresAnteriores` | Nombres con los que se registraba antes, si la app cambió de nombre: `["ytm-rs"]` |
| `ejecutable` | `.exe` dentro de su carpeta (por defecto `nombre`+`sufijo`.exe) |
| `ejemplo` | `true` para mostrarla como «Próximamente» |
| `porUsuario` | `true` si su instalador se instala solo para el usuario, sin permiso de administrador y en su propia carpeta |
| `betas` | `true` para usar la versión beta más reciente con instalador si la estable no lo trae |
| `archivoInstalador` | Nombre exacto del instalador en la release, cuando no se llama «setup» ni «installer» (por ejemplo `Recordly-windows-x64.exe`) |
| `conVentana` | `true` si su setup y su desinstalador no tienen modo silencioso: abren su propia ventana y Codex espera a que se cierre |
| `accesoDirecto` | Nombre del acceso directo que crea su setup, si no es el de la app |
| `instalarDesdeWeb` | `true` si la app no publica un instalador con suma SHA-256 verificable: «Instalar» abre su página oficial (`web`) en vez de descargarlo |
| `skill`, `frase` | Para skills: su carpeta dentro del repo (`skills/harness-grill`) y la frase para pedírselo al agente, que también se traduce. Necesita releases en GitHub, pero no un instalador |
| `manifiestoVersion`, `notasVersion` | Para apps que publican sus versiones fuera de GitHub: el manifiesto de versiones y sus notas, solo para mostrarlos |

Cada release debe incluir el instalador para Windows x64 (un `.exe` con `setup` en el nombre, o un `.msi` con `x64`) y su suma SHA-256: GitHub ya la publica para cada archivo, o puede ir en un `SHA256SUMS.txt`.

## 🔐 Seguridad

- **Sin suma, no instala**: cada instalador se compara con su SHA-256 antes de ejecutarse; si no coincide, se borra.
- **Skills verificados archivo por archivo**: cada archivo tiene que coincidir con la huella de Git que publica GitHub para esa versión, sin faltar ni sobrar ninguno. Codex no ejecuta nada del skill, y si la carpeta no la instaló él o tiene cambios tuyos, la guarda en `%LOCALAPPDATA%\Codex\skills-anteriores` en vez de borrarla.
- **Solo desde GitHub**: los instaladores se bajan de los releases oficiales de cada repositorio del catálogo, por HTTPS. Si una app publica su instalador en otro sitio y sin suma SHA-256 (como Orchard), Codex no lo baja: abre su página oficial de descarga.
- **Servidor cerrado**: la interfaz habla con un servidor en `127.0.0.1` que exige una clave nueva en cada sesión.
- **Administrador solo para instalar**: el launcher corre como usuario normal y pide permiso (UAC) únicamente al instalar o desinstalar.
- **CI con acciones fijadas por SHA** y permisos mínimos en cada workflow.

## ⚖️ Licencia

**Creado por [Miguel Bigott](https://github.com/MiguelBigott)** y publicado con licencia [MIT](LICENSE): cualquiera puede usarlo, copiarlo, modificarlo y compartirlo libremente, también en sus propios proyectos, siempre que mantenga el aviso de autor. Se entrega tal cual, sin garantías.

Las apps del catálogo tienen sus propias licencias y Codex las descarga de sus releases oficiales sin modificarlas. Lo de terceros que va dentro de Codex (Go, go-webview2 y las tipografías) conserva su licencia; el instalador las deja en `LICENCIAS-TERCEROS.txt`, junto a la app.

## 🖋️ Créditos

- [PhotoCraft](https://github.com/storytold/photocraft), [VectorCraft](https://github.com/storytold/vectorcraft), [FilmCraft](https://github.com/storytold/filmcraft), [LightCraft](https://github.com/storytold/lightcraft), [PdfCraft](https://github.com/storytold/pdfcraft), [EffectCraft](https://github.com/storytold/effectcraft), [DesignCraft](https://github.com/storytold/designcraft), [FigCraft](https://github.com/storytold/figcraft), [TextureCraft](https://github.com/storytold/texturecraft), [MaterialCraft](https://github.com/storytold/materialcraft), [WordCraft](https://github.com/storytold/wordcraft), [SoundCraft](https://github.com/storytold/soundcraft), [DeckCraft](https://github.com/storytold/deckcraft), [CADCraft](https://github.com/storytold/cadcraft), [GridCraft](https://github.com/storytold/gridcraft), [Craft Anything](https://github.com/storytold/craft-anything) y [AniCraft](https://github.com/storytold/anicraft) son de [ArtCraft](https://getartcraft.com), con licencia Apache 2.0. Codex las muestra con su nombre, su icono oficial y su crédito, y las descarga de sus releases oficiales sin modificarlas. Los textos de su panel de detalles (y los de SolidCraft y MailCraft) vienen del catálogo de [su launcher](https://github.com/storytold/craft-launcher), tal cual en inglés y traducidos al español.
- [SolidCraft](https://github.com/tangency-labs/solidcraft) es de [Tangency Labs](https://solidcraft.io) y [MailCraft](https://github.com/UCS-Care-Group/mailcraft) de [UCS Care Group](https://mailcraft.work), ambas con licencia Apache 2.0: apps de la comunidad que el launcher de ArtCraft también instala. Codex las muestra con su icono oficial y su crédito, y las descarga de sus releases oficiales sin modificarlas.
- [Orchard](https://github.com/sfg5453/orchard) es de [SFG545](https://sfg545.dev/orchard), con licencia AGPL 3.0 (su motor de mezcla, PolyForm Shield). Codex la muestra con su icono oficial y su crédito; su botón «Instalar» abre la [página oficial de descarga](https://sfg545.dev/orchard), porque su instalador de Windows ya no se publica en GitHub ni trae suma SHA-256, y la app trae su propio actualizador, y Codex también avisa de sus versiones nuevas.
- [OBS Studio](https://github.com/obsproject/obs-studio) es de [OBS Project](https://obsproject.com), con licencia GPL 2.0. Codex la muestra con su crédito y baja su instalador oficial de GitHub sin modificarlo.
- [Recordly](https://github.com/webadderallorg/recordly) es de [webadderall](https://recordly.dev), con licencia AGPL 3.0. Codex la muestra con su icono oficial y su crédito, y baja su instalador oficial de GitHub sin modificarlo; la app trae su propio actualizador, y Codex también avisa de sus versiones nuevas.
- [Concat](https://github.com/jub0t/concat) es de [jub0t](https://concatapp.com), con licencia AGPL 3.0. Codex la muestra con su icono oficial y su crédito, y baja su instalador oficial de GitHub sin modificarlo; la app trae su propio actualizador, y Codex también avisa de sus versiones nuevas.
- [Aeri](https://github.com/grapedjuice/ytm-rs), antes ytm-rs, es de [grapedjuice](https://aerimusic.app/), con licencia GPL 3.0. Codex la muestra con su icono oficial y su crédito, y baja su instalador oficial de GitHub sin modificarlo; la app trae su propio actualizador, y Codex también avisa de sus versiones nuevas.
- [Harness Grill](https://github.com/mauricloudz/harness-grill) es de Mauricio Poblete, con licencia MIT. Su icono en Codex (`iconos/harness-grill.svg`) es una versión de su logo dibujada con el estilo de la sección; el skill se copia sin modificarlo.
- Tipografías [Inter](https://rsms.me/inter/) y [Space Mono](https://fonts.google.com/specimen/Space+Mono), con licencia SIL Open Font License.
- Ventana con [go-webview2](https://github.com/jchv/go-webview2) (MIT).

<div align="center">
<sub>Hecho por <a href="https://github.com/MiguelBigott">Miguel Bigott</a></sub>
</div>
