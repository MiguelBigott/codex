# Historial de versiones

Todas las versiones siguen [Versionado Semántico](https://semver.org/lang/es/). Cada una tiene su
etiqueta `vX.Y.Z` y su página en [Releases](../../releases).

## [0.6.1] - 2026-12-29

### Cambiado
- Harness Grill lleva un icono con el estilo de la sección Codex: su collar sobre la parrilla, en pergamino, dorado y rojo.

## [0.6.0] - 2026-12-28

### Añadido
- Codex también instala skills para agentes. El primero es Harness Grill, de Mauricio Poblete, en la sección Codex: te entrevista sobre tu idea y prepara el proyecto para que Claude Code trabaje con orden.
- Los skills se instalan, se actualizan y se quitan como una app más. «Usar» muestra la frase para pedírselo al agente y la copia.
- Si ya tenías una carpeta con el nombre del skill, Codex pregunta antes de reemplazarla. Las carpetas con cambios tuyos se guardan aparte, no se borran.

## [0.5.12] - 2026-12-28

### Cambiado
- Pulso estrena icono, y su color y su panel de detalles en Codex van a juego con la 4.1.2: cinco juegos cortos y dos tomas por lección para comparar.

## [0.5.11] - 2026-12-28

### Añadido
- Pulso en la sección Codex, creada por Enmanuel Pereira: bajo eléctrico y armonía jazz desde cero, con lecciones, partituras, escalas y una banda para practicar sin conexión. Su instalador abre su propia ventana, y Codex espera a que termine.

## [0.5.10] - 2026-12-25

### Corregido
- Codex avisa de las actualizaciones de todas las apps. Hasta ahora las ocultaba en las que traen su propio actualizador (Orchard, Recordly, Concat, Aeri, Ghost Downloader, Arke y PixelPerch) y siempre las mostraba «al día». Las de Orchard se descargan desde su página oficial.
- Si una app publica una versión y sube su instalador más tarde, Codex vuelve a preguntar hasta encontrarlo. Antes podía quedarse sin mostrar esa versión.
- Las versiones previas se comparan bien: de `2.0.14-canary.1` a `2.0.14-canary.2`, o de una beta a la versión final, hay actualización.
- El botón «···» ya no se sale de la losa cuando la ventana es angosta.

### Cambiado
- ytm-rs ahora se llama Aeri, como la renombró su autor. Codex reconoce las instalaciones con los dos nombres.

## [0.5.9] - 2026-12-11

### Cambiado
- Codex abre en modo oscuro por defecto. Quien ya eligió el modo claro con el botón del sol y la luna lo sigue viendo claro.

## [0.5.8] - 2026-12-11

### Agregado
- PixelPerch en la colección Gallery: una isla dinámica y un dock de cristal para Windows 11, con música, búsqueda, calendario, estante de archivos, portapapeles y más. Se instala solo para tu usuario, sin permiso de administrador, y se actualiza por su cuenta.

### Corregido
- El botón «Versiones ↗» del panel de detalles abre la página de versiones de la app; antes Codex lo rechazaba sin avisar.
- Las apps cuyo desinstalador pregunta en su propia ventana se dan por desinstaladas cuando de verdad se van, no al abrirse esa ventana.

## [0.5.7] - 2026-12-10

### Agregado
- VLC media player en la colección Gallery: el reproductor de video y audio de VideoLAN, gratuito y de código abierto, que abre casi cualquier formato. Codex lo instala, lo actualiza y lo desinstala.
- Codex puede instalar apps que publican su instalador en su propio servidor y no en GitHub, como VLC. Lee la versión y la suma SHA-256 del servidor oficial y solo ejecuta el instalador si coincide.

## [0.5.6] - 2026-12-08

### Agregado
- Arke en la colección Gallery: explorador de archivos para Windows, rápido y de código abierto, que nunca se congela. Búsqueda instantánea en todo el disco, pestañas, paneles divididos y vista rápida. Se instala solo para tu usuario, sin permiso de administrador, y se actualiza por su cuenta.

## [0.5.5] - 2026-12-08

### Agregado
- Easy Grid en la sección Codex: collages de fotos y recortes. Pega recortes con Ctrl+V, el lienzo toma el formato exacto de las fotos y el collage se copia al portapapeles listo para enviar.

## [0.5.4] - 2026-12-03

### Agregado
- Ghost Downloader en la colección Gallery: gestor de descargas rápido, de código abierto, que maneja enlaces HTTP, magnet, FTP y de streaming. Se instala solo para tu usuario, sin permiso de administrador, y se actualiza por su cuenta.

### Cambiado
- Las notas de versión del panel de detalles se ven limpias: sin las citas ni los avisos `[!NOTE]` de GitHub, y las notas publicadas en dos idiomas (inglés y chino) muestran solo el de la interfaz.
- Un nombre largo de app pasa a una segunda línea en la tarjeta, en vez de cortarse con «…».

## [0.5.3] - 2026-12-03

### Agregado
- Call Counter en la sección Codex: contador de llamadas con métricas diarias y mensuales y reportes en Excel y PDF. Se instala solo para tu usuario, sin permiso de administrador.

## [0.5.2] - 2026-11-29

### Cambiado
- Las luces del semáforo son un poco más grandes y cada botón tiene el área de clic de los botones de Windows: 46 px de ancho y todo el alto de la barra.

## [0.5.1] - 2026-11-29

### Cambiado
- En el filtro «Instaladas», todas las apps instaladas se ven juntas en un solo bloque, en cuadrícula y en tabla, sin separarlas por colección.
- Los selectores (el orden de la barra y los de Ajustes) abren un menú propio al estilo macOS, translúcido y con ✓ en la opción elegida, en vez de la lista de Windows. Se manejan igual con el teclado.
- Las barras de desplazamiento son como las de macOS: finas, redondeadas y sin flechas. Aparecen al desplazar o al acercar el mouse al borde, y se ocultan solas.
- Los botones de la ventana son el semáforo de macOS, arriba a la derecha y en el orden de Windows: minimizar en amarillo, maximizar en verde y cerrar en rojo, en la esquina. Muestran sus símbolos al pasar el mouse y se ponen grises cuando la ventana no está activa.
- Arriba a la izquierda dice «Codex app suite», sin el logo.
- En el panel de detalles, pasar a la app siguiente o anterior (flechas de arriba o del teclado) desliza el contenido hacia el lado que corresponde, con la curva de iOS. Las apps vecinas se cargan por adelantado, así que el cambio es inmediato.

### Corregido
- El panel de detalles ya no repite su animación de entrada cada vez que se redibuja, por ejemplo durante una instalación.

## [0.5.0] - 2026-11-29

### Cambiado
- Nuevo skin «Vitrina», limpio y al estilo Apple:
  - **Cuadrícula:** cada colección abre con su nombre grande y un lema, una tira con los iconos de sus apps y losas redondeadas. Cada losa trae nombre y estado, el enlace a GitHub, la descripción y, al pie, la acción, «Detalles ›», la versión con su fecha y el menú «…».
  - **Tabla:** barra lateral con búsqueda, filtros y colecciones, y las apps en listas agrupadas por colección, numeradas seguido desde ClipVault.
  - **Panel de detalles:** pasa a ser una hoja redondeada, como en iOS, con el sitio web, GitHub y las versiones.
  - **Colores:** «Abrir» va en el azul de Apple; «Instalar» y «Actualizar», en naranja.
  - **Iconos:** se muestran tal como los entrega cada app, sin recortarlos. El de Orchard lleva las esquinas curvas.
- Modo claro por defecto y modo oscuro con los colores de sistema del iPhone. El botón de sol y luna los cambia con un revelado circular desde el botón, y Codex recuerda la elección.

## [0.4.4] - 2026-11-29

### Añadido
- Concat, el editor de video gratuito y de código abierto, y ytm-rs, un reproductor de música nativo y liviano, en la colección Gallery, con su icono, su crédito y su página de detalles en español y en inglés. Se instalan para el usuario, sin permiso de administrador, y se mantienen al día con su propio actualizador.
- Formato de instalador `inno` en el catálogo: Codex instala y desinstala en silencio los setups de Inno Setup.

### Corregido
- Los instaladores marcados `x86_64` se reconocen como de 64 bits; antes se descartaban como si fueran de 32.
- Se detectan como instaladas las apps que Inno Setup registra con su nombre por defecto («ytm-rs version 0.4.0»).

## [0.4.3] - 2026-11-26

### Añadido
- Recordly, el grabador y editor de pantalla para videos de demostración, en la colección Gallery, con su icono, su crédito y su página de detalles en español y en inglés. Se instala para el usuario, sin permiso de administrador, y se mantiene al día con su propio actualizador.
- Opción del catálogo `archivoInstalador`, para apps cuyo instalador no se llama «setup» ni «installer».

### Corregido
- Se detectan como instaladas las apps que registran su nombre junto a la versión («Recordly 1.4.0»), como hacen los instaladores de electron-builder.

## [0.4.2] - 2026-11-25

### Corregido
- Orchard ya no publica su instalador de Windows en GitHub (solo la app de Android), así que Codex ofrecía instalar la 5.0.0-beta.9 de septiembre, una línea abandonada. Ahora la última versión y sus novedades se leen del manifiesto oficial de Orchard, sin gastar la API de GitHub, y «Instalar» abre su página oficial de descarga: ese instalador no trae suma SHA-256 y Codex no instala nada sin verificar.

## [0.4.1] - 2026-11-11

### Corregido
- El aviso de una versión nueva de Codex llega aunque la cuota de la API de GitHub esté agotada: Codex lee su versión de la página pública y la suma del SHA256SUMS.txt de la release, sin consultar la API.

## [0.4.0] - 2026-11-11

### Añadido
- Panel de detalles: un clic en una app abre su página, como en el launcher de ArtCraft. Muestra el titular, la descripción, las funciones y las plataformas, y de la última versión el número, la fecha, el tamaño de la descarga y las novedades. Las flechas pasan a la app anterior o siguiente y Esc lo cierra.
- Los textos del panel están en español y en inglés para las 24 apps: se abre en español si Codex está en español y en inglés en los demás idiomas, y un botón ES / EN lo cambia. Los de ArtCraft, SolidCraft y MailCraft vienen de su launcher (traducidos al español); los de ClipVault, PngWebp, PdfEpub, Orchard y OBS Studio, de sus README.
- OBS Studio en el catálogo, con su icono, su crédito y su instalador oficial de GitHub.
- La colección Gallery reúne las apps de terceros: Orchard, SolidCraft, MailCraft y OBS Studio.

### Cambiado
- Tarjetas nuevas: cada app en su propia tarjeta, con la versión arriba a la izquierda, el nombre junto al icono, el estado y la fecha en una línea y una barra de botones al pie. La cuadrícula es más compacta.
- Fondo negro con grises neutros, textos en Inter con mayúsculas normales, esquinas rectas en los filtros, el selector de vista y las tarjetas, y una rejilla de fondo más visible.
- Las apps de ArtCraft ya no llevan número en la cuadrícula; la tabla numera todas las filas seguidas, desde ClipVault.
- Las notas de cada versión llegan en la misma respuesta de GitHub que la versión, sin consultas aparte. La primera vez después de actualizar, Codex vuelve a leer una vez la versión de cada app para traer sus notas.
- Se reconocen los instaladores que se llaman «installer» en vez de «setup», como el de OBS Studio.

### Corregido
- Codex crea el acceso directo de las apps propias y de ArtCraft después de instalarlas o actualizarlas, y repara al iniciar los enlaces que falten o apunten a una ruta anterior.

## [0.3.6] - 2026-11-10

### Añadido
- TextureCraft, MaterialCraft y Craft Anything, las apps nuevas de ArtCraft, con el número y los colores de su web: TextureCraft 09, MaterialCraft 10 y Craft Anything 16.
- AniCraft, también de ArtCraft (sin número todavía: no está en su web), y SolidCraft (de Tangency Labs) y MailCraft (de UCS Care Group), las apps de la comunidad que el launcher de ArtCraft también instala.

### Corregido
- Los MSI se instalan para todo el PC (ALLUSERS=1), como en el launcher de ArtCraft: los que permiten elegir entre usuario y PC quedaban solo para el usuario.

### Cambiado
- Las apps de ArtCraft siguen la numeración actual de getartcraft.com: WordCraft pasa a 11, SoundCraft a 12, DeckCraft a 13, CADCraft a 14 y GridCraft a 15.

## [0.3.5] - 2026-11-09

### Añadido
- Orchard, el reproductor de música de SFG545, en su propia sección del catálogo. Se instala para el usuario sin pedir permiso de administrador y se mantiene al día con su propio actualizador, así que Codex no le ofrece actualizaciones.
- Opciones del catálogo `porUsuario`, `seActualizaSola` y `betas` para apps de terceros con instaladores así.

## [0.3.4] - 2026-10-22

### Añadido
- PdfEpub en el catálogo: convierte libros PDF a EPUB, con portada, datos y capítulos editables.

### Seguridad
- Los desinstaladores registrados para el usuario actual se ejecutan sin elevar permisos; solo se eleva una entrada registrada para toda la máquina.
- Actualiza el runtime de Go a 1.27.3.

## [0.3.3] - 2026-10-20

### Cambiado
- Buscar actualizaciones tiene dos opciones: cada 24 horas o manualmente. Van unidas al interruptor: activado es cada 24 horas; apagado es manual, con el botón de buscar actualizaciones junto al engranaje; en modo manual, Codex igual revisa una vez al abrirse. Las revisiones cada 1, 6 o 12 horas de antes pasan a 24.

## [0.3.2] - 2026-10-19

### Corregido
- Al instalar ClipVault o PngWebp, Codex crea su acceso directo en el escritorio si falta. Con una cuenta de Windows que no es administradora, el instalador lo dejaba en el escritorio de la cuenta que dio el permiso.

## [0.3.1] - 2026-10-19

### Corregido
- Al actualizar, el escritorio y la barra de tareas seguían mostrando el icono anterior: el instalador ahora le pide a Windows que refresque sus iconos.
- Si un repositorio del catálogo se muda a otra cuenta u organización de GitHub, Codex sigue la redirección y no lo da por «sin versiones».

## [0.3.0] - 2026-10-19

### Añadido
- Codex puede seguir abierto en la bandeja del sistema al cerrar la ventana (activado por defecto): clic en el icono para volver y clic derecho para «Abrir Codex» o «Salir». Mientras tanto sigue buscando actualizaciones cada 6 horas, sin gastar el límite de GitHub.
- Opción para abrir Codex al iniciar sesión, directo en la bandeja (desactivada por defecto). El desinstalador la quita.
- Idiomas: español, inglés, francés, alemán, ruso, portugués, chino y japonés, con la descripción de cada app traducida. Por defecto, el idioma del PC.

### Cambiado
- El icono de la app y el logo del encabezado son el libro solo, sin el cuadro café, y más grandes.
- Cuadrícula tenue de fondo detrás de las tarjetas.
- La imagen del instalador muestra el libro sin marco y «~/codex_» más grande, sobre el café del logo.
- Licencia MIT a nombre de Miguel Bigott: el código es de uso libre manteniendo el aviso de autor. El instalador deja la licencia y las de terceros (`LICENCIAS-TERCEROS.txt`) junto a la app, y el instalador y el .exe dicen «© 2026 Miguel Bigott».

### Corregido
- Las tildes del instalador se veían rotas (por ejemplo «tambiÃ©n»).

## [0.2.2] - 2026-10-19

### Cambiado
- Al pasar el mouse por una app de ArtCraft, la barra de arriba de su tarjeta toma el color de esa app, como en el launcher de ArtCraft. Las apps propias la mantienen en el dorado del skin.
- ClipVault se escribe con V mayúscula.

### Corregido
- Después de abrir una app, el botón «abrir» quedaba gris y no se podía volver a usar hasta reiniciar Codex.

## [0.2.1] - 2026-10-18

### Corregido
- Codex ya no agota las 60 consultas por hora que GitHub permite sin cuenta. Sin cuenta, la API gasta una consulta incluso cuando responde «sin cambios», así que cada revisión costaba 16. Ahora Codex mira primero la página pública de releases de cada app, que no cuenta para el límite, y usa la API solo cuando hay una versión nueva. Una revisión normal no gasta ninguna consulta.

## [0.2.0] - 2026-10-18

### Cambiado
- Skin «Nítido»: Codex se ve más limpio y claro. El fondo es gris neutro, las líneas son continuas y bien visibles (antes eran casi invisibles y algunas punteadas), los textos son más blancos, los nombres de las apps van en Inter, los estados llevan borde y las esquinas son más finas. El ámbar sigue en los botones y en el cursor.

## [0.1.9] - 2026-10-18

### Cambiado
- Las apps de ArtCraft muestran solo su nombre, su lema y su autor, como en su propio launcher.
- PNGWebp se muestra como «PngWebp», para que su nombre se vea parejo con el resto en la letra del launcher.

## [0.1.8] - 2026-10-18

### Cambiado
- Codex recuerda lo último que supo de cada app aunque lo cierres (en `%LOCALAPPDATA%\Codex\releases.json`): al abrirlo muestra las versiones al instante, y al revisar, GitHub solo responde «sin cambios», que no gasta su límite de 60 consultas por hora.
- Si GitHub pausa las consultas, Codex deja de preguntar hasta la hora que indica, sigue mostrando las últimas versiones conocidas y lo avisa en el pie, en lugar de un error rojo en cada app.

## [0.1.7] - 2026-10-18

### Cambiado
- «vault» y «Webp» se ven en el dorado del skin de Codex, como el resto de sus acentos.

## [0.1.6] - 2026-10-18

### Cambiado
- Las apps de ArtCraft llevan su numeración oficial (PhotoCraft 01, VectorCraft 02 … GridCraft 13), en un recuadro del color de cada app, y aparecen en ese mismo orden. Mis apps ya no llevan número.
- «Craft» (y «vault» o «Webp» en mis apps) se ve en el color de cada app, con los colores oficiales de ArtCraft.

### Quitado
- La app principal ArtCraft: el catálogo lleva las apps de ArtCraft, no su app principal.

## [0.1.5] - 2026-10-18

### Añadido
- Todo ArtCraft en el catálogo: [ArtCraft](https://github.com/storytold/artcraft) (la app principal), [LightCraft](https://github.com/storytold/lightcraft), [VectorCraft](https://github.com/storytold/vectorcraft), [DesignCraft](https://github.com/storytold/designcraft), [FigCraft](https://github.com/storytold/figcraft), [DeckCraft](https://github.com/storytold/deckcraft) y [CADCraft](https://github.com/storytold/cadcraft).
- Cada app lleva su número (01, 02...) en el color de la app, en la cuadrícula y en la tabla.

### Cambiado
- La sección de mis apps se llama «codex» en lugar de «multimedia».
- Los nombres de las apps se ven en blanco puro.
- Leyendas nuevas para FilmCraft, PdfCraft, EffectCraft, WordCraft, GridCraft y SoundCraft.

### Corregido
- Las versiones de apps cuyas etiquetas llevan el nombre delante (ArtCraft publica «artcraft-v0.41.0») ahora se leen bien («0.41.0»), así que los avisos de actualización funcionan con ellas.
- En la vista de tabla, las fechas largas («26 sept 2026») ya no se cortan.

## [0.1.4] - 2026-10-18

### Añadido
- En el catálogo: [PNGWebp](https://github.com/MiguelBigott/pngwebp), que convierte imágenes PNG y JPG a WebP con la máxima calidad y el menor peso.

## [0.1.3] - 2026-10-18

### Cambiado
- El título dice `~/codex app suite`.
- En la vista de tabla, el estado de cada app se lee completo («disponible para instalar» ya no se corta).

## [0.1.2] - 2026-10-18

### Quitado
- Las apps de ejemplo que quedaban (PantallaAngel, PdfAngel, NotaAngel y ArchivoAngel) y la categoría Productividad, que quedó vacía. El catálogo muestra solo apps reales: Clipvault y las siete de ArtCraft.

## [0.1.1] - 2026-10-18

### Añadido
- En el catálogo, de ArtCraft: [PdfCraft](https://github.com/storytold/pdfcraft) (PDF), [EffectCraft](https://github.com/storytold/effectcraft) (animación gráfica) y [SoundCraft](https://github.com/storytold/soundcraft) (audio).

### Quitado
- Las apps de ejemplo FotoAngel y AudioAngel.

## [0.1.0] - 2026-10-18

Primera versión de **Codex**, el launcher de mis apps de Windows.

### Añadido
- La biblioteca de apps en cuadrícula o en tabla, con filtros, orden y búsqueda.
- Detección de las apps instaladas y su versión desde el registro de Windows.
- Instalación, actualización y desinstalación con un clic, desde los releases de GitHub de cada app, con verificación SHA-256. Acepta setups NSIS y paquetes MSI.
- Aviso y actualización del propio launcher.
- Skin «Terminal» y logo «Códice cerrado».
- Ventana nativa de Windows (WebView2) con icono nítido en la barra de tareas.
- En el catálogo: [Clipvault](https://github.com/MiguelBigott/clipvault) y, de ArtCraft, [PhotoCraft](https://github.com/storytold/photocraft), [FilmCraft](https://github.com/storytold/filmcraft), [WordCraft](https://github.com/storytold/wordcraft) y [GridCraft](https://github.com/storytold/gridcraft).

[0.2.2]: https://github.com/MiguelBigott/codex/releases/tag/v0.2.2
[0.2.1]: https://github.com/MiguelBigott/codex/releases/tag/v0.2.1
[0.2.0]: https://github.com/MiguelBigott/codex/releases/tag/v0.2.0
[0.1.9]: https://github.com/MiguelBigott/codex/releases/tag/v0.1.9
[0.1.8]: https://github.com/MiguelBigott/codex/releases/tag/v0.1.8
[0.1.7]: https://github.com/MiguelBigott/codex/releases/tag/v0.1.7
[0.1.6]: https://github.com/MiguelBigott/codex/releases/tag/v0.1.6
[0.1.5]: https://github.com/MiguelBigott/codex/releases/tag/v0.1.5
[0.1.4]: https://github.com/MiguelBigott/codex/releases/tag/v0.1.4
[0.1.3]: https://github.com/MiguelBigott/codex/releases/tag/v0.1.3
[0.1.2]: https://github.com/MiguelBigott/codex/releases/tag/v0.1.2
[0.1.1]: https://github.com/MiguelBigott/codex/releases/tag/v0.1.1
[0.1.0]: https://github.com/MiguelBigott/codex/releases/tag/v0.1.0
