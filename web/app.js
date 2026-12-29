"use strict";

/* ---------------- Conexión con el launcher ---------------- */

// La clave de sesión llega en el fragmento de la URL; la guardamos y la quitamos de la barra.
const CLAVE = location.hash.slice(1);
history.replaceState(null, "", location.pathname);

async function api(ruta, cuerpo) {
  const opciones = { headers: { "X-Codex": CLAVE } };
  if (cuerpo !== undefined) {
    opciones.method = "POST";
    opciones.headers["Content-Type"] = "application/json";
    opciones.body = JSON.stringify(cuerpo);
  }
  const r = await fetch(ruta, opciones);
  const datos = await r.json().catch(() => ({}));
  if (!r.ok) throw new Error(datos.error ? tm(datos.error) : `Error ${r.status}`);
  return datos;
}

const $ = (s) => document.querySelector(s);
const $$ = (s) => [...document.querySelectorAll(s)];

function el(etiqueta, props = {}, ...hijos) {
  const n = document.createElement(etiqueta);
  for (const [k, v] of Object.entries(props)) {
    if (v === undefined || v === null || v === false) continue;
    if (k === "class") n.className = v;
    else if (k === "text") n.textContent = v;
    else if (k.startsWith("on")) n.addEventListener(k.slice(2), v);
    else if (k === "style") for (const [p, val] of Object.entries(v)) n.style.setProperty(p, val);
    else n.setAttribute(k, v === true ? "" : v);
  }
  for (const h of hijos.flat()) if (h !== null && h !== undefined && h !== false) n.append(h);
  return n;
}

/* ---------------- Estado de la interfaz ---------------- */

function leer(clave, porDefecto) {
  try { return localStorage.getItem(clave) || porDefecto; } catch { return porDefecto; }
}
function guardar(clave, valor) {
  try { localStorage.setItem(clave, valor); } catch { /* sin almacenamiento */ }
}

const ui = {
  estado: null,
  filtro: leer("ca.filtro", "todas"),
  modo: leer("ca.modo", "cuadricula"),
  orden: leer("ca.orden", "suite"),
  busqueda: "",
  bannerOculto: "",
  ultimoAviso: 0,
  firma: "",
};

// Fechas y «hace…» en el idioma elegido (los formatos los pone el propio Windows/Edge).
const formatoFecha = (iso) => new Intl.DateTimeFormat(localeActual(), { day: "numeric", month: "short", year: "numeric" })
  .format(new Date(iso)).replace(".", "");

function haceCuanto(iso) {
  const s = Math.max(0, (Date.now() - new Date(iso)) / 1000);
  if (s < 60) return t("haceSegundos");
  const rtf = new Intl.RelativeTimeFormat(localeActual(), { style: "short" });
  if (s < 3600) return rtf.format(-Math.floor(s / 60), "minute");
  if (s < 86400) return rtf.format(-Math.floor(s / 3600), "hour");
  return rtf.format(-Math.floor(s / 86400), "day");
}

// Descripción y lema de una app en el idioma elegido (si no hay traducción, en español).
const descripcion = (a) => a.traducciones?.[idiomaActual]?.descripcion || a.descripcion;
const similar = (a) => a.traducciones?.[idiomaActual]?.similar || a.similar;
const frase = (a) => a.traducciones?.[idiomaActual]?.frase || a.frase;

/* ---------------- Colores por app ---------------- */

function rgb(hex) {
  const n = parseInt(hex.replace("#", ""), 16);
  return [(n >> 16) & 255, (n >> 8) & 255, n & 255];
}
function luminancia(hex) {
  const [r, g, b] = rgb(hex).map((c) => {
    c /= 255;
    return c <= 0.03928 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4;
  });
  return 0.2126 * r + 0.7152 * g + 0.0722 * b;
}
// Tinta legible sobre fondo oscuro: aclara los colores muy oscuros.
function tintaOscura(hex) {
  if (luminancia(hex) > 0.18) return hex;
  const [r, g, b] = rgb(hex).map((c) => Math.round(c + (255 - c) * 0.4));
  return `rgb(${r}, ${g}, ${b})`;
}
const textoSobre = (hex) => (luminancia(hex) > 0.4 ? "#0b0b0c" : "#ffffff");

/* ---------------- Datos derivados ---------------- */

const ORDEN_ESTADO = { actualizacion: 0, instalada: 1, disponible: 2, "sin-version": 3, proximamente: 4 };
const TAREAS = ["instalar", "actualizar", "desinstalar"];

function pasaFiltro(a) {
  switch (ui.filtro) {
    case "instaladas": return a.instalada;
    case "actualizaciones": return a.estado === "actualizacion";
    case "no-instaladas": return !a.instalada;
    default: return true;
  }
}

function pasaBusqueda(a) {
  const q = ui.busqueda.trim().toLowerCase();
  if (!q) return true;
  return [a.nombre + a.sufijo, descripcion(a), similar(a)].join(" ").toLowerCase().includes(q);
}

function grupos(apps) {
  const visibles = apps.filter((a) => pasaFiltro(a) && pasaBusqueda(a));
  // En «Instaladas» van todas juntas en un solo bloque (en el orden elegido), sin separarlas por
  // colección: es la lista de lo que ya está en el PC.
  if (ui.filtro === "instaladas") {
    const juntas = ordenar(visibles);
    return juntas.length ? [{ id: "instaladas", nombre: t("filtro.instaladas"), apps: juntas }] : [];
  }
  if (ui.orden === "suite") {
    return ui.estado.categorias
      .map((c) => ({ id: c.id, nombre: c.nombre, apps: visibles.filter((a) => a.categoria === c.id) }))
      .concat([{ id: "otras", nombre: t("grupo.otras"), apps: visibles.filter((a) => !ui.estado.categorias.some((c) => c.id === a.categoria)) }])
      .filter((g) => g.apps.length);
  }
  const ordenadas = ordenar(visibles);
  return ordenadas.length ? [{ id: "todas", nombre: t("grupo.todas"), apps: ordenadas }] : [];
}

// ordenar aplica el orden elegido; «Orden de la suite» deja el del catálogo.
function ordenar(apps) {
  const ordenadas = [...apps];
  if (ui.orden === "nombre") ordenadas.sort((a, b) => (a.nombre + a.sufijo).localeCompare(b.nombre + b.sufijo, localeActual()));
  if (ui.orden === "recientes") ordenadas.sort((a, b) => new Date(b.ultima?.fecha || 0) - new Date(a.ultima?.fecha || 0));
  if (ui.orden === "estado") ordenadas.sort((a, b) => ORDEN_ESTADO[a.estado] - ORDEN_ESTADO[b.estado]);
  return ordenadas;
}

/* ---------------- Piezas comunes ---------------- */

// Icono oficial de la app, sin recortarlo (cada creador ya le da su forma); si no carga, queda la
// inicial sobre el color de la app.
function iconoApp(a) {
  const caja = el("div", { class: "icono-app", "data-id": a.id, style: { background: `linear-gradient(145deg, ${a.color}, ${tintaOscura(a.color)})`, color: textoSobre(a.color) } });
  caja.textContent = a.nombre.slice(0, 1).toUpperCase();
  if (a.icono) {
    const poner = () => { caja.textContent = ""; caja.append(img); caja.classList.add("con-imagen"); };
    const img = el("img", { src: a.icono, alt: "", decoding: "async", onerror: () => img.remove(), onload: poner });
    if (img.complete && img.naturalWidth) poner();
  }
  return caja;
}

const nombreCompleto = (a) => a.nombre + a.sufijo;

const etiquetaSkill = (a) => (a.skill ? el("span", { class: "etiqueta-skill", text: "Skill" }) : null);

function nombreApp(a, etiqueta = "h3") {
  // En la losa la etiqueta va junto al autor: al lado del nombre no cabe.
  return el(etiqueta, { class: "nombre" }, nombreCompleto(a), etiqueta === "h3" ? null : etiquetaSkill(a));
}

// Estado en una línea de texto de color, bajo el nombre (o el avance de la tarea en curso).
function estadoTexto(a) {
  if (a.tarea) {
    const pct = a.tarea.progreso >= 0 && a.tarea.texto === "descargando" ? ` ${Math.round(a.tarea.progreso * 100)} %` : "";
    return el("p", { class: "estado estado-tarea", text: `${t("tarea." + a.tarea.texto)}${pct}` });
  }
  return el("p", { class: `estado estado-${a.estado}`, text: t(a.skill && a.estado === "instalada" ? "estado.skill" : "estado." + a.estado) });
}

// Versión y fecha. En actualización se muestra la versión que se va a instalar. La fecha es la de
// la última versión: si la instalada es otra (va por delante de la que conoce Codex), no se pone.
function versionTexto(a) {
  if (!a.ultima) return { version: "", fecha: t(a.estado === "proximamente" ? "version.aunSin" : "version.sin") };
  const version = a.estado === "actualizacion" ? a.ultima.version : (a.instalada && a.versionInstalada) || a.ultima.version;
  const fecha = version === a.ultima.version && a.ultima.fecha ? formatoFecha(a.ultima.fecha) : "";
  return { version, fecha };
}

function errorApp(a) {
  return a.error && !a.ultima ? el("p", { class: "error-app", text: tm(a.error) }) : null;
}

const botonWeb = (a, texto) => el("button", { class: "boton boton-accion", type: "button", title: a.web, onclick: () => abrirEnlace(a.web) }, el("span", { text: `${t(texto)} ↗` }));

function botonPrincipal(a) {
  if (a.tarea) {
    const b = el("button", { class: "boton boton-progreso", type: "button", disabled: true });
    const p = a.tarea.progreso >= 0 ? a.tarea.progreso : 1;
    b.append(el("span", { class: "relleno", style: { width: `${Math.round(p * 100)}%` } }), el("span", { text: t(TAREAS.includes(a.tarea.tipo) ? "boton." + a.tarea.tipo : "boton.trabajando") }));
    return b;
  }
  // El botón se desactiva mientras dura la acción (evita el doble clic) y se vuelve a activar
  // al terminar: abrir una app no cambia su estado, así que la vista no se redibuja sola.
  const accion = (ruta) => async (ev) => {
    const boton = ev.currentTarget;
    boton.disabled = true;
    try { await api(ruta, { id: a.id }); } catch (e) { avisar(e.message, true); }
    boton.disabled = false;
    refrescar();
  };
  // Si ya hay una carpeta con el nombre del skill que Codex no puso, primero se pregunta.
  if (a.carpetaAjena && (a.estado === "disponible" || a.estado === "actualizacion")) {
    return el("button", { class: "boton boton-accion", type: "button", onclick: () => preguntarReemplazo(a) }, el("span", { text: t(a.estado === "disponible" ? "instalar" : "actualizar") }));
  }
  if (a.skill && a.estado === "instalada") {
    return el("button", { class: "boton boton-abrir", type: "button", onclick: () => mostrarUso(a) }, el("span", { text: t("skill.boton") }));
  }
  switch (a.estado) {
    case "instalada": return el("button", { class: "boton boton-abrir", type: "button", onclick: accion("/api/abrir") }, el("span", { text: t("abrir") }));
    case "actualizacion":
      if (a.instalarDesdeWeb) return botonWeb(a, "actualizar");
      return el("button", { class: "boton boton-accion", type: "button", onclick: accion("/api/instalar") }, el("span", { text: t("actualizar") }));
    case "disponible":
      // Apps que no publican un instalador verificable: «Instalar» abre su página oficial.
      if (a.instalarDesdeWeb) return botonWeb(a, "instalar");
      return el("button", { class: "boton boton-accion", type: "button", onclick: accion("/api/instalar") }, el("span", { text: t("instalar") }));
    default: return el("button", { class: "boton boton-apagado", type: "button", disabled: true }, el("span", { text: t(a.estado === "proximamente" ? "proximamente" : "noDisponible") }));
  }
}

function botonMenu(a) {
  return el("button", { class: "boton-cuadro", type: "button", "aria-label": t("masOpciones", { app: nombreCompleto(a) }), onclick: (ev) => abrirMenu(a, ev.currentTarget) },
    el("span", { class: "puntos", "aria-hidden": "true" }, el("i", {}), el("i", {}), el("i", {})));
}

// Fuera del panel de detalles solo va GitHub: con el sitio web también, el nombre chocaba con los
// enlaces en las losas angostas. El panel trae los tres.
const enlaceGitHub = (a, clase) => a.urlRepo ? el("button", { type: "button", class: clase, text: t("github"), onclick: () => abrirEnlace(a.urlRepo) }) : null;

// Un clic en la app (fuera de sus botones) abre el panel de detalles; con teclado, Enter.
function abreDetalles(a) {
  return {
    "data-id": a.id, tabindex: "0", "aria-label": t("det.ver", { app: nombreCompleto(a) }),
    onclick: (ev) => { if (!ev.target.closest("button, a")) abrirDetalles(a.id); },
    onkeydown: (ev) => { if ((ev.key === "Enter" || ev.key === " ") && ev.target === ev.currentTarget) { ev.preventDefault(); abrirDetalles(a.id); } },
  };
}

/* ---------------- Cuadrícula «Vitrina» ----------------
   Cada colección abre con su nombre grande y un lema, una tira con los iconos de sus apps y las
   losas: icono con nombre y estado, GitHub arriba a la derecha, la descripción y al pie la acción,
   «Detalles ›», la versión con su fecha y el «…». */

function losa(a) {
  const { version, fecha } = versionTexto(a);
  return el("article", { class: "losa", ...abreDetalles(a) },
    el("div", { class: "losa-titulo" }, iconoApp(a),
      el("div", { class: "losa-nombre" }, nombreApp(a), estadoTexto(a)),
      enlaceGitHub(a, "losa-enlace")),
    el("p", { class: "losa-desc", text: descripcion(a) }),
    a.autor && a.categoria !== "artcraft" ? el("p", { class: "autor" }, t("de", { autor: a.autor }), etiquetaSkill(a)) : null,
    errorApp(a),
    el("div", { class: "losa-pie" },
      botonPrincipal(a),
      el("button", { type: "button", class: "losa-detalles", text: t("detalles"), onclick: () => abrirDetalles(a.id) }),
      el("span", { class: "losa-version" }, version && el("span", { text: version }), fecha && el("span", { text: fecha })),
      botonMenu(a)));
}

const lema = (g) => (TEXTOS.es["lema." + g.id] ? t("lema." + g.id) : "");

function pintarCuadricula(lista, contenido) {
  lista.forEach((g) => {
    contenido.append(el("section", { class: "coleccion", "data-grupo": g.id },
      el("header", { class: "coleccion-cabeza" }, el("h2", { text: g.nombre }), lema(g) ? el("p", { text: lema(g) }) : null),
      el("nav", { class: "tira", "aria-label": g.nombre }, g.apps.map((a) => el("button", {
        type: "button", class: "tira-app", title: nombreCompleto(a),
        onclick: () => resaltarLosa(a.id),
      }, iconoApp(a), el("span", { text: nombreCompleto(a) })))),
      el("div", { class: "losas" }, g.apps.map(losa))));
  });
}

// Un clic en la tira lleva a la losa de esa app y la marca un momento.
function resaltarLosa(id) {
  const l = $(`.losa[data-id="${CSS.escape(id)}"]`);
  if (!l) return;
  l.scrollIntoView({ block: "center", behavior: matchMedia("(prefers-reduced-motion: reduce)").matches ? "auto" : "smooth" });
  l.classList.remove("resaltada");
  void l.offsetWidth;
  l.classList.add("resaltada");
  setTimeout(() => l.classList.remove("resaltada"), 1400);
}

/* ---------------- Tabla «Ajustes» ----------------
   Barra lateral con búsqueda, filtros y colecciones; a la derecha, las apps en listas agrupadas
   por colección, numeradas seguido desde la primera (ClipVault). */

function filaTabla(a, indice) {
  const { version, fecha } = versionTexto(a);
  return el("div", { class: "fila", ...abreDetalles(a) },
    el("span", { class: "fila-numero", text: String(indice + 1).padStart(2, "0") }),
    iconoApp(a),
    el("div", { class: "fila-texto" }, nombreApp(a, "div"),
      el("div", { class: "fila-desc" }, descripcion(a), a.autor ? el("span", { text: ` ${t("de", { autor: a.autor })}` }) : null),
      errorApp(a)),
    el("div", { class: "fila-enlaces" }, enlaceGitHub(a, "fila-enlace")),
    el("div", { class: "fila-meta" }, estadoTexto(a), el("p", { text: [version, fecha].filter(Boolean).join(", ") })),
    botonPrincipal(a),
    botonMenu(a));
}

function pintarTabla(lista, contenido) {
  const e = ui.estado;
  const n = lista.reduce((s, g) => s + g.apps.length, 0);
  const instaladas = e.apps.filter((a) => a.instalada).length;
  const titulo = ui.filtro === "todas" ? t("grupo.todas") : t({ instaladas: "filtro.instaladas", actualizaciones: "filtro.actualizaciones", "no-instaladas": "filtro.noInstaladas" }[ui.filtro]);
  contenido.append(el("header", { class: "tabla-titular" }, el("h2", { text: titulo }),
    el("p", { text: `${n === 1 ? t("apps.una") : t("apps.varias", { n })}. ${t("tabla.instaladasPC", { n: instaladas })}` })));
  let indice = 0;
  lista.forEach((g) => {
    contenido.append(el("section", { class: "tabla-grupo", "data-grupo": g.id },
      el("div", { class: "tabla-grupo-cabeza" }, el("h3", { text: g.nombre }), el("span", { text: g.apps.length === 1 ? t("apps.una") : t("apps.varias", { n: g.apps.length }) })),
      el("div", { class: "tabla-lista" }, g.apps.map((a) => filaTabla(a, indice++)))));
  });
}

// Colecciones de la barra lateral, con su cuenta total; un clic lleva a la colección.
function pintarLateral() {
  const e = ui.estado;
  $("#lateral-colecciones").replaceChildren(...e.categorias.map((c) => {
    const chip = c.id === "codex" ? el("span", { class: "chip chip-codex" }, el("img", { src: "logo.svg", alt: "" }))
      : el("span", { class: `chip chip-coleccion chip-${c.id}`, text: c.nombre.slice(0, 1) });
    return el("button", { type: "button", onclick: () => irAColeccion(c.id) }, chip,
      el("span", { class: "lateral-texto", text: c.nombre }), el("span", { class: "cuenta", text: e.apps.filter((a) => a.categoria === c.id).length }));
  }));
}

function irAColeccion(id) {
  if (ui.filtro !== "todas" || ui.busqueda || ui.orden !== "suite") {
    ui.filtro = "todas"; ui.busqueda = ""; ui.orden = "suite";
    guardar("ca.filtro", ui.filtro); guardar("ca.orden", ui.orden);
    $("#orden").value = "suite";
    $$("#buscar, #buscar-lateral").forEach((i) => { i.value = ""; });
    pintar();
  }
  $(`.tabla-grupo[data-grupo="${CSS.escape(id)}"]`)?.scrollIntoView({ block: "start" });
}

function pintarContenido() {
  const e = ui.estado;
  const lista = grupos(e.apps);
  const tabla = ui.modo === "tabla";
  const contenido = tabla ? $("#tabla-contenido") : $("#contenido");
  contenido.replaceChildren();
  (tabla ? $("#contenido") : $("#tabla-contenido")).replaceChildren();
  if (tabla) pintarLateral();
  if (!lista.length) {
    if (tabla) pintarTabla(lista, contenido);
    contenido.append(el("p", { class: "vacio", text: t(ui.busqueda ? "vacio.busqueda" : "vacio.filtro") }));
    return;
  }
  (tabla ? pintarTabla : pintarCuadricula)(lista, contenido);
}

// textosAjustes: las opciones de los selectores de ajustes, que dependen del idioma.
function textosAjustes() {
  $("#aj-idioma").replaceChildren(el("option", { value: "auto", text: t("aj.automatico") }),
    ...Object.entries(IDIOMAS).map(([id, i]) => el("option", { value: id, text: i.nombre, lang: id })));
}

function pintar() {
  const e = ui.estado;
  if (!e) return;

  // Idioma: el que eligió el usuario o, en automático, el del PC (Codex lo resuelve).
  if (e.idioma !== idiomaActual || !$("#aj-idioma").options.length) {
    aplicarIdioma(e.idioma);
    textosAjustes();
    ui.firma = "";
  }
  document.body.classList.remove("cargando");

  // Banner de nueva versión del launcher
  const nueva = e.hayNueva && e.propia && ui.bannerOculto !== e.propia.version;
  $("#banner").hidden = !nueva;
  if (nueva) {
    $("#banner-texto").textContent = t(e.tareaPropia ? "banner.actualizando" : "banner.disponible", { version: e.propia.version });
    $("#banner-actualizar").disabled = !!e.tareaPropia;
  }

  // Cuentas de los filtros
  const cuentas = {
    todas: e.apps.length,
    instaladas: e.apps.filter((a) => a.instalada).length,
    actualizaciones: e.apps.filter((a) => a.estado === "actualizacion").length,
    "no-instaladas": e.apps.filter((a) => !a.instalada).length,
  };
  // Los filtros están dos veces: en la barra (cuadrícula) y en la barra lateral (tabla).
  $$("[data-filtro]").forEach((b) => {
    b.querySelector(".cuenta").textContent = cuentas[b.dataset.filtro];
    b.classList.toggle("activo", b.dataset.filtro === ui.filtro);
    b.setAttribute("aria-pressed", String(b.dataset.filtro === ui.filtro));
  });
  $$(".segmento-vista button").forEach((b) => {
    b.classList.toggle("activo", b.dataset.modo === ui.modo);
    b.setAttribute("aria-pressed", String(b.dataset.modo === ui.modo));
  });
  const tabla = ui.modo === "tabla";
  document.body.classList.toggle("modo-tabla", tabla);
  $("#principal").hidden = tabla;
  $("#vista-tabla").hidden = !tabla;

  // Solo se vuelve a dibujar el contenido si algo cambió (no se pierde el foco ni el hover).
  const firma = JSON.stringify([e.apps, ui.filtro, ui.modo, ui.orden, ui.busqueda, idiomaActual]);
  if (firma !== ui.firma) {
    ui.firma = firma;
    pintarContenido();
  }

  // Pie
  $("#btn-revisar").classList.toggle("girando", e.revisando);
  const pausa = e.limiteHasta && new Date(e.limiteHasta) > new Date()
    ? new Date(e.limiteHasta).toLocaleTimeString(localeActual(), { hour: "2-digit", minute: "2-digit" }) : "";
  const revisado = e.revisando ? t("pie.buscando")
    : pausa ? t("pie.pausa", { hora: pausa })
    : e.revisado ? t("pie.revisado", { cuando: haceCuanto(e.revisado) }) : t("pie.sinRevisar");
  $$(".pie-revisado").forEach((n) => { n.textContent = revisado; });
  $$(".pie-plataforma").forEach((n) => { n.textContent = t("pie.plataforma", { plataforma: e.plataforma }); });
  textoBotonTema();

  // Ajustes
  $("#aj-auto").checked = e.ajustes.revisarAuto;
  // El interruptor y el selector dicen lo mismo: activado = cada 24 horas, apagado = manualmente.
  $("#aj-intervalo").value = e.ajustes.revisarAuto ? "24" : "manual";
  $("#aj-idioma").value = e.ajustes.idioma || "auto";
  $("#aj-bandeja").checked = e.ajustes.bandeja;
  $("#aj-inicio").checked = e.ajustes.iniciarSesion;
  $("#aj-version").textContent = e.version;
  $("#aj-carpeta").textContent = e.carpeta;
  $("#aj-plataforma").textContent = e.plataforma;

  if (e.aviso.id && e.aviso.id !== ui.ultimoAviso) {
    if (ui.ultimoAviso !== 0 || e.aviso.error) avisar(tm(e.aviso.mensaje), e.aviso.error);
    ui.ultimoAviso = e.aviso.id;
  }

  actualizarSelectores();
  pintarDetalles();
}

/* ---------------- Ciclo de refresco ---------------- */

let temporizador;
async function refrescar() {
  clearTimeout(temporizador);
  let ocupado = false;
  try {
    ui.estado = await api("/api/estado");
    if (ui.ultimoAviso === 0) ui.ultimoAviso = ui.estado.aviso.id || -1;
    pintar();
    ocupado = ui.estado.revisando || !!ui.estado.tareaPropia || ui.estado.apps.some((a) => a.tarea);
  } catch (e) {
    avisar(t("errorEstado", { detalle: e.message }), true);
    document.body.classList.remove("cargando");
  }
  temporizador = setTimeout(refrescar, ocupado ? 700 : 10000);
}

/* ---------------- Selectores al estilo macOS ----------------
   La lista que despliega un <select> la dibuja Windows y no acepta estilos. Cada selector queda
   en la página (guarda el valor y avisa con «change», así sus funciones no cambian), pero se
   muestra un botón propio que abre un menú como los de macOS: redondeado, translúcido, con ✓ en
   la opción elegida y la fila en azul al pasar. Con teclado: flechas, Enter, Escape, Inicio y Fin. */

let selectorAbierto = null; // { select, boton, lista, activo }

function mejorarSelector(select) {
  const caja = select.closest(".selector");
  caja.classList.add("mejorado");
  select.tabIndex = -1;
  select.setAttribute("aria-hidden", "true");
  const boton = el("button", { type: "button", class: "selector-boton", "aria-haspopup": "listbox", "aria-expanded": "false" },
    el("span", { class: "selector-texto" }),
    el("span", { class: "selector-flechas", "aria-hidden": "true" }));
  boton.addEventListener("click", () => (selectorAbierto?.select === select ? cerrarSelector(true) : abrirSelector(select, boton)));
  boton.addEventListener("keydown", (ev) => {
    if (["ArrowDown", "ArrowUp", "Enter", " "].includes(ev.key) && !selectorAbierto) { ev.preventDefault(); abrirSelector(select, boton); }
  });
  caja.append(boton);
  select._boton = boton;
  select.addEventListener("change", () => actualizarSelector(select));
  actualizarSelector(select);
}

// El botón muestra la opción elegida y lleva el nombre del selector para los lectores de pantalla.
function actualizarSelector(select) {
  const b = select._boton;
  if (!b) return;
  b.querySelector(".selector-texto").textContent = select.selectedOptions[0]?.textContent || "";
  const nombre = select.getAttribute("aria-label") || document.querySelector(`label[for="${select.id}"] span`)?.textContent || "";
  b.setAttribute("aria-label", `${nombre}: ${select.selectedOptions[0]?.textContent || ""}`);
}
const actualizarSelectores = () => $$(".selector.mejorado select").forEach(actualizarSelector);

function abrirSelector(select, boton) {
  cerrarSelector(false);
  cerrarMenu();
  const lista = el("div", { class: "lista-selector", role: "listbox", "aria-label": select.getAttribute("aria-label") || "" },
    [...select.options].map((o, i) => el("button", {
      type: "button", role: "option", class: "opcion" + (o.selected ? " elegida" : ""), "aria-selected": String(o.selected), tabindex: "-1",
      "data-i": i, onclick: () => elegirOpcion(i),
      onmousemove: () => marcarOpcion(i),
    }, el("span", { class: "marca-opcion", "aria-hidden": "true" }), el("span", { text: o.textContent }))));
  document.body.append(lista);
  // Debajo del botón, alineada a su izquierda; si no cabe abajo, se abre hacia arriba.
  const r = boton.getBoundingClientRect();
  const ancho = Math.max(lista.offsetWidth, r.width);
  lista.style.minWidth = `${Math.round(r.width)}px`;
  lista.style.left = `${Math.round(Math.min(r.left, innerWidth - ancho - 8))}px`;
  const alto = lista.offsetHeight;
  lista.style.top = `${Math.round(r.bottom + 6 + alto > innerHeight - 8 ? r.top - alto - 6 : r.bottom + 6)}px`;
  boton.setAttribute("aria-expanded", "true");
  boton.classList.add("abierto");
  selectorAbierto = { select, boton, lista, activo: -1 };
  marcarOpcion(Math.max(0, select.selectedIndex));

}

function marcarOpcion(i) {
  if (!selectorAbierto) return;
  const opciones = selectorAbierto.lista.querySelectorAll(".opcion");
  opciones.forEach((o, j) => o.classList.toggle("activa", j === i));
  selectorAbierto.activo = i;
  opciones[i]?.focus({ preventScroll: true });
}

function elegirOpcion(i) {
  const { select } = selectorAbierto;
  cerrarSelector(true);
  if (select.selectedIndex !== i) {
    select.selectedIndex = i;
    select.dispatchEvent(new Event("change", { bubbles: true }));
  }
}

function cerrarSelector(devolverFoco) {
  if (!selectorAbierto) return;
  const { boton, lista } = selectorAbierto;
  selectorAbierto = null;
  lista.remove();
  boton.setAttribute("aria-expanded", "false");
  boton.classList.remove("abierto");
  if (devolverFoco) boton.focus();
}

document.addEventListener("keydown", (ev) => {
  if (!selectorAbierto) return;
  const n = selectorAbierto.select.options.length;
  const i = selectorAbierto.activo;
  const teclas = {
    ArrowDown: () => marcarOpcion((i + 1) % n),
    ArrowUp: () => marcarOpcion((i - 1 + n) % n),
    Home: () => marcarOpcion(0),
    End: () => marcarOpcion(n - 1),
    Enter: () => elegirOpcion(i),
    " ": () => elegirOpcion(i),
    Escape: () => cerrarSelector(true),
    Tab: () => cerrarSelector(false),
  };
  if (teclas[ev.key]) {
    if (ev.key !== "Tab") ev.preventDefault();
    ev.stopImmediatePropagation();
    teclas[ev.key]();
  }
}, true);
document.addEventListener("mousedown", (ev) => {
  if (selectorAbierto && !ev.target.closest(".lista-selector, .selector-boton")) cerrarSelector(false);
}, true);
addEventListener("resize", () => cerrarSelector(false));
addEventListener("blur", () => cerrarSelector(false));
// Si se desplaza lo que está detrás (la lista de apps, los ajustes), el menú se cierra.
document.addEventListener("scroll", (ev) => { if (!ev.target.closest?.(".lista-selector")) cerrarSelector(false); }, true);

$$(".selector select").forEach(mejorarSelector);

/* ---------------- Barras de desplazamiento al estilo macOS ----------------
   Se ven mientras algo se desplaza o con el mouse junto a su borde derecho (para poder
   arrastrarlas), y se ocultan un momento después. */

const DESPLAZABLES = ".principal, .tabla-contenido, .lateral, .det-cuerpo, .ajustes, .lista-selector";
const ocultarBarra = new WeakMap();

function mostrarBarra(n) {
  n.classList.add("desplazando");
  clearTimeout(ocultarBarra.get(n));
  ocultarBarra.set(n, setTimeout(() => n.classList.remove("desplazando"), 900));
}
document.addEventListener("scroll", (ev) => {
  if (ev.target instanceof Element && ev.target.matches(DESPLAZABLES)) mostrarBarra(ev.target);
}, true);
document.addEventListener("mousemove", (ev) => {
  const n = ev.target.closest?.(DESPLAZABLES);
  if (!n || n.scrollHeight <= n.clientHeight) return;
  if (ev.clientX >= n.getBoundingClientRect().right - 16) mostrarBarra(n);
}, { passive: true });

/* ---------------- Menú «…» ---------------- */

function cerrarMenu() { $("#menu").hidden = true; }

function abrirMenu(a, boton) {
  const menu = $("#menu");
  const opciones = [];
  if (a.skill && a.instalada) opciones.push([t("skill.usar"), () => mostrarUso(a)]);
  if (a.ultima?.notas) opciones.push([t("menu.notas"), () => abrirEnlace(a.ultima.notas)]);
  if (a.urlRepo) opciones.push([t("menu.github"), () => abrirEnlace(a.urlRepo)]);
  if (a.web) opciones.push([t("menu.sitio"), () => abrirEnlace(a.web)]);
  if (a.instalada && !a.tarea) {
    if (a.ultima?.instalador && !a.instalarDesdeWeb) opciones.push([t("menu.reinstalar"), () => a.carpetaAjena ? preguntarReemplazo(a) : api("/api/instalar", { id: a.id }).then(refrescar, (e) => avisar(e.message, true))]);
    opciones.push([t("menu.desinstalar"), () => api("/api/desinstalar", { id: a.id }).then(refrescar, (e) => avisar(e.message, true)), true]);
  }
  if (!opciones.length) opciones.push([t("menu.sinOpciones"), null]);
  menu.replaceChildren(...opciones.map(([texto, f, peligro]) =>
    el("button", { type: "button", role: "menuitem", class: peligro ? "peligro" : null, text: texto, disabled: !f, onclick: () => { cerrarMenu(); f && f(); } })));
  menu.hidden = false;
  const r = boton.getBoundingClientRect();
  const ancho = menu.offsetWidth, alto = menu.offsetHeight;
  menu.style.left = `${Math.min(r.right - ancho, innerWidth - ancho - 12)}px`;
  menu.style.top = `${r.bottom + 6 + alto > innerHeight ? r.top - alto - 6 : r.bottom + 6}px`;
  menu.querySelector("button:not(:disabled)")?.focus();
}

document.addEventListener("click", (ev) => {
  if (!$("#menu").hidden && !ev.target.closest("#menu, .boton-cuadro")) cerrarMenu();
});
document.addEventListener("keydown", (ev) => {
  if ($("#dialogo")) return; // el diálogo abierto atiende su teclado
  if (ev.key === "Escape") {
    if (!$("#menu").hidden) return cerrarMenu();
    if (ui.detalle) return cerrarDetalles();
    cerrarAjustes();
  }
  // En el panel de detalles, las flechas pasan a la app anterior o a la siguiente.
  if (ui.detalle && $("#menu").hidden && !ev.target.closest?.("input, select, textarea")) {
    if (ev.key === "ArrowLeft") navegarDetalles(-1);
    if (ev.key === "ArrowRight") navegarDetalles(1);
  }
});

/* ---------------- Diálogos ----------------
   Los usan los skills: «Cómo usarlo» (la frase para pegar en el agente) y la pregunta antes de
   reemplazar una carpeta que Codex no instaló. */

function abrirDialogo(titulo, cuerpo, acciones) {
  $("#dialogo")?.remove();
  const d = el("dialog", { id: "dialogo", class: "dialogo", "aria-labelledby": "dialogo-titulo" },
    el("h2", { id: "dialogo-titulo", text: titulo }), cuerpo, el("div", { class: "dialogo-acciones" }, acciones));
  d.addEventListener("close", () => d.remove());
  // Un clic fuera (en el velo, que es del propio <dialog>) lo cierra.
  d.addEventListener("mousedown", (ev) => {
    const r = d.getBoundingClientRect();
    if (ev.target === d && (ev.clientX < r.left || ev.clientX > r.right || ev.clientY < r.top || ev.clientY > r.bottom)) d.close();
  });
  document.body.append(d);
  d.showModal();
  return d;
}

async function copiar(texto, nodo) {
  try { await navigator.clipboard.writeText(texto); return true; } catch { /* sin permiso: se copia lo seleccionado */ }
  getSelection().selectAllChildren(nodo);
  return document.execCommand("copy");
}

function mostrarUso(a) {
  const texto = el("p", { class: "dialogo-frase", text: frase(a) });
  const boton = el("button", { type: "button", class: "boton boton-abrir", autofocus: true, onclick: async () => {
    if (await copiar(frase(a), texto)) boton.firstChild.textContent = t("skill.copiada");
  } }, el("span", { text: t("skill.copiar") }));
  const cerrar = el("button", { type: "button", class: "boton boton-neutro", onclick: () => $("#dialogo").close() }, el("span", { text: t("cerrar") }));
  abrirDialogo(t("skill.titulo", { app: nombreCompleto(a) }), [
    el("ol", { class: "dialogo-pasos" }, el("li", { text: t("skill.paso1") }), el("li", { text: t("skill.paso2") })),
    texto,
    a.carpetaSkill ? el("p", { class: "dialogo-nota", text: t("skill.carpeta", { carpeta: a.carpetaSkill }) }) : null,
  ], [cerrar, boton]);
}

function preguntarReemplazo(a) {
  const cancelar = el("button", { type: "button", class: "boton boton-neutro", autofocus: true, onclick: () => $("#dialogo").close() }, el("span", { text: t("skill.cancelar") }));
  const reemplazar = el("button", { type: "button", class: "boton boton-accion", onclick: async () => {
    $("#dialogo").close();
    try { await api("/api/skill/reemplazar", { id: a.id }); } catch (e) { avisar(e.message, true); }
    refrescar();
  } }, el("span", { text: t("skill.reemplazar") }));
  abrirDialogo(t("skill.ajena", { app: nombreCompleto(a) }), [el("p", { text: t("skill.ajenaTexto", { carpeta: a.carpetaAjena }) })], [cancelar, reemplazar]);
}

/* ---------------- Panel de detalles ----------------
   Al hacer clic en una app (fuera de sus botones) se abre su página: titular, descripción,
   funciones y plataformas (de /api/detalles, que se pide al abrirla) y, de la última versión,
   número, fecha, tamaño y notas. El estado sigue llegando por /api/estado, así que los botones
   del panel (instalar, actualizar, abrir...) se ven al día. */

const cacheDetalles = new Map(); // "id@tag" → respuesta de /api/detalles (null mientras carga)

const claveDetalles = (a) => `${a.id}@${a.ultima?.tag || ""}`;
const appsEnOrden = () => grupos(ui.estado.apps).flatMap((g) => g.apps);

const cargandoDetalles = new Map(); // "id@tag" → promesa en curso

function cargarDetalles(a) {
  const clave = claveDetalles(a);
  if (cacheDetalles.get(clave)) return Promise.resolve();
  if (cargandoDetalles.has(clave)) return cargandoDetalles.get(clave);
  cacheDetalles.set(clave, null);
  const promesa = api(`/api/detalles?id=${encodeURIComponent(a.id)}`)
    .then((r) => cacheDetalles.set(clave, r), (e) => cacheDetalles.set(clave, { error: e.message }))
    .then(() => {
      cargandoDetalles.delete(clave);
      if (ui.detalle?.id === a.id) pintarDetalles();
    });
  cargandoDetalles.set(clave, promesa);
  return promesa;
}

// Las apps de al lado se piden por adelantado: al pasar a ellas, su página ya está lista.
function precargarVecinas() {
  const lista = appsEnOrden();
  const i = lista.findIndex((x) => x.id === ui.detalle?.id);
  if (i < 0 || lista.length < 2) return;
  for (const paso of [1, -1]) cargarDetalles(lista[(i + paso + lista.length) % lista.length]);
}

function abrirDetalles(id) {
  cerrarMenu();
  const enfocar = !ui.detalle;
  ui.detalle = { id, firma: "" };
  pintarDetalles();
  const panel = $("#detalles .detalles");
  if (panel) panel.querySelector(".det-cuerpo").scrollTop = 0;
  if (enfocar) $("#detalles .det-cerrar")?.focus();
  precargarVecinas();
}

function cerrarDetalles() {
  const id = ui.detalle?.id;
  ui.detalle = null;
  $("#detalles")?.remove();
  const x = CSS.escape(id || "");
  document.querySelector(`.losa[data-id="${x}"], .fila[data-id="${x}"]`)?.focus();
}

let navegandoDetalles = null;
let destinoDetalles = null; // app a la que va el último cambio pedido (aunque no haya terminado)

async function navegarDetalles(paso) {
  const lista = appsEnOrden();
  const i = lista.findIndex((x) => x.id === (destinoDetalles || ui.detalle?.id));
  if (i < 0) return;
  const destino = lista[(i + paso + lista.length) % lista.length];
  destinoDetalles = destino.id;
  const cambiar = () => abrirDetalles(destino.id);
  if (!document.startViewTransition || matchMedia("(prefers-reduced-motion: reduce)").matches) { destinoDetalles = null; return cambiar(); }
  // Se espera un momento su página (normalmente ya precargada) para no deslizar un «Cargando…».
  await Promise.race([cargarDetalles(destino), new Promise((r) => setTimeout(r, 400))]);
  if (!ui.detalle || destinoDetalles !== destino.id) return; // ya se pidió otra más adelante
  navegandoDetalles?.skipTransition();
  const raiz = document.documentElement;
  raiz.dataset.detDireccion = paso > 0 ? "siguiente" : "anterior";
  const transicion = document.startViewTransition(cambiar);
  navegandoDetalles = transicion;
  transicion.finished.finally(() => {
    if (navegandoDetalles === transicion) { navegandoDetalles = null; destinoDetalles = null; delete raiz.dataset.detDireccion; }
  });
}

function botonNav(trazo, clase, texto, f) {
  const b = el("button", { type: "button", class: `det-nav ${clase}`, "aria-label": texto, title: texto, onclick: f });
  b.innerHTML = `<svg viewBox="0 0 24 24" aria-hidden="true"><path d="${trazo}"/></svg>`;
  return b;
}

// limpiarMd deja una línea de las notas de GitHub en texto plano: enlaces como su texto, los
// pedidos de cambio como #número y sin negritas ni etiquetas.
function limpiarMd(s) {
  return s
    .replace(/\[([^\]]+)\]\([^)]*\)/g, "$1")
    .replace(/\s+by @[\w-]+ in https?:\/\/github\.com\/\S+?\/(?:pull|issues)\/(\d+)/g, " #$1")
    .replace(/https?:\/\/github\.com\/\S+?\/(?:pull|issues)\/(\d+)/g, "#$1")
    .replace(/<[^>]+>/g, "")
    .replace(/\*\*|__|`/g, "")
    .trim();
}

// soloIdioma: algunas apps publican sus notas dos veces, una por idioma y separadas por una línea
// «---» (inglés y chino). Se deja la parte que corresponde al idioma de la interfaz; si no se
// puede distinguir, se dejan todas.
function soloIdioma(md) {
  const partes = md.split(/^[ \t]*-{3,}[ \t]*$/m);
  if (partes.length < 2) return md;
  const cjk = (s) => {
    const letras = s.match(/\p{L}/gu) || [];
    return letras.length > 0 && letras.filter((c) => /[\u3040-\u30ff\u4e00-\u9fff]/.test(c)).length / letras.length > 0.3;
  };
  const asiaticas = partes.filter(cjk), otras = partes.filter((p) => !cjk(p) && /\p{L}/u.test(p));
  if (!asiaticas.length || !otras.length) return md;
  return (idiomaActual === "zh" || idiomaActual === "ja" ? asiaticas : otras).join("\n");
}

// entradasMd convierte las notas en títulos, viñetas y párrafos.
function entradasMd(md) {
  const entradas = [];
  for (const crudo of soloIdioma(md || "").split("\n")) {
    // Citas («> texto») como texto normal, y sin los avisos de GitHub («> [!NOTE]»).
    const linea = crudo.trim().replace(/^(?:>\s?)+/, "").trim();
    if (!linea || /^(-{3,}|<!--.*|\[!(?:NOTE|TIP|IMPORTANT|WARNING|CAUTION)\])$/i.test(linea) || /^\**full changelog/i.test(linea)) continue;
    let m;
    if ((m = linea.match(/^#{1,6}\s+(.*)$/))) entradas.push({ tipo: "h", texto: limpiarMd(m[1]) });
    else if ((m = linea.match(/^[-*+]\s+(.*)$/))) entradas.push({ tipo: "li", texto: limpiarMd(m[1]) });
    else entradas.push({ tipo: "p", texto: limpiarMd(linea) });
  }
  // Codex no nombra al sitio de videos ni a su motor de descarga, tampoco en notas de terceros.
  return entradas.filter((e) => e.texto && !/youtube|yt-dlp/i.test(e.texto));
}

// bloquesMd arma los nodos: las viñetas seguidas van en una misma lista.
function bloquesMd(entradas) {
  const nodos = [];
  let lista = null;
  for (const e of entradas) {
    if (e.tipo === "li") {
      if (!lista) nodos.push(lista = el("ul"));
      lista.append(el("li", { text: e.texto }));
      continue;
    }
    lista = null;
    nodos.push(el(e.tipo === "h" ? "h4" : "p", { text: e.texto }));
  }
  return nodos;
}

const VINETAS_VISIBLES = 6;

function notasDeVersion(md, abiertas) {
  const entradas = entradasMd(md);
  if (!entradas.length) return el("p", { class: "det-vacio", text: t("det.sinNotas") });
  // Se ven las primeras viñetas; el resto queda tras «Mostrar N cambios más».
  let vistas = 0, corte = entradas.length;
  for (let i = 0; i < entradas.length; i++) {
    if (entradas[i].tipo === "li" && ++vistas > VINETAS_VISIBLES) { corte = i; break; }
  }
  const resto = entradas.slice(corte);
  const restantes = resto.filter((e) => e.tipo === "li").length;
  return el("div", { class: "det-notas" }, bloquesMd(entradas.slice(0, corte)),
    resto.length ? el("details", { open: abiertas || null },
      el("summary", { text: t("det.masCambios", { n: restantes || resto.length }) }), bloquesMd(resto)) : null);
}

// idiomaDetalles: el texto del panel sale en español si Codex está en español (por defecto, el
// idioma del PC) y en inglés en los demás; el botón ES / EN lo cambia mientras Codex esté abierto.
const idiomaDetalles = () => ui.idiomaDetalles || (idiomaActual === "es" ? "es" : "en");

// detalleEnIdioma devuelve la página en ese idioma: la original o su traducción. Las plataformas
// son las mismas en los dos.
function detalleEnIdioma(d) {
  if (!d) return null;
  const idioma = idiomaDetalles();
  const x = d.idioma === idioma ? d : d.traducciones?.[idioma];
  return x ? { ...d, ...x, plataformas: x.plataformas || d.plataformas } : d;
}

function selectorIdioma() {
  const actual = idiomaDetalles();
  return el("div", { class: "det-idioma", role: "group", "aria-label": t("det.idioma") },
    ["es", "en"].map((idioma) => el("button", {
      type: "button", lang: idioma, text: idioma.toUpperCase(), class: idioma === actual ? "activo" : null,
      "aria-pressed": String(idioma === actual),
      onclick: () => { ui.idiomaDetalles = idioma; pintarDetalles(); },
    })));
}

function pintarDetalles() {
  if (!ui.detalle || !ui.estado) return;
  const a = ui.estado.apps.find((x) => x.id === ui.detalle.id);
  if (!a) return cerrarDetalles();
  const clave = claveDetalles(a);
  if (!cacheDetalles.has(clave)) cargarDetalles(a);
  const datos = cacheDetalles.get(clave);
  // Solo se vuelve a dibujar si algo cambió: así no se pierde el desplazamiento ni el foco.
  const firma = JSON.stringify([a, datos ? Object.keys(datos).length : 0, datos?.cambios?.length, idiomaActual, idiomaDetalles()]);
  if (firma === ui.detalle.firma) return;
  ui.detalle.firma = firma;

  const viejo = $("#detalles");
  const desplazado = viejo?.querySelector(".det-cuerpo")?.scrollTop || 0;
  const notasAbiertas = !!viejo?.querySelector(".det-notas details")?.open;
  const enfocado = viejo?.contains(document.activeElement) ? document.activeElement.className : "";

  const d = detalleEnIdioma(datos?.detalle);
  const ultima = a.ultima;
  const fecha = ultima?.fecha ? formatoFecha(ultima.fecha) : "";
  const lineaVer = ultima ? [t("version", { version: ultima.version }), fecha].filter(Boolean).join(" · ") : t("version.sin");
  // Sin página propia, la descripción ya va como titular: abajo queda solo el lema.
  const parrafos = d ? d.acerca.split(/\n\s*\n/) : [similar(a)].filter(Boolean);
  const tamano = ultima?.instalador?.tamano ? `${Math.max(1, Math.round(ultima.instalador.tamano / 1048576))} MB` : "—";
  const enlaces = [
    a.web && [t("sitioWeb"), a.web],
    a.urlRepo && [t("github"), a.urlRepo],
    a.urlRepo && !a.descargaOficial && [t("det.versiones"), `${a.urlRepo}/releases`],
  ].filter(Boolean);

  const notas = !datos ? el("p", { class: "det-vacio", text: t("det.cargando") })
    : datos.error ? el("p", { class: "det-vacio", text: datos.error })
    : notasDeVersion(datos.cambios, notasAbiertas);

  const panel = el("div", { id: "detalles" },
    el("div", { class: "velo-detalles", onclick: cerrarDetalles }),
    el("section", { class: viejo ? "detalles sin-entrada" : "detalles", role: "dialog", "aria-modal": "true", "aria-labelledby": "det-nombre", style: { "--color-app": a.color } },
      el("header", { class: "det-cabecera" },
        el("div", { class: "det-barra" },
          el("span", { class: "det-etiqueta", text: t("det.etiqueta") }),
          el("div", { class: "det-navegacion" },
            d ? selectorIdioma() : null,
            botonNav("M15 6l-6 6 6 6", "det-anterior", t("det.anterior"), () => navegarDetalles(-1)),
            botonNav("M9 6l6 6-6 6", "det-siguiente", t("det.siguiente"), () => navegarDetalles(1)),
            botonNav("M7 7l10 10M17 7L7 17", "det-cerrar", t("det.cerrar"), cerrarDetalles))),
        el("div", { class: "det-identidad" },
          iconoApp(a),
          el("div", { class: "det-titulos" },
            Object.assign(nombreApp(a, "h2"), { id: "det-nombre" }),
            el("p", { class: "det-titular", text: d?.titular || descripcion(a) }),
            el("p", { class: "det-version", text: lineaVer }),
            a.autor ? el("p", { class: "det-autor", text: t("de", { autor: a.autor }) }) : null),
          el("div", { class: "det-acciones acciones" }, botonPrincipal(a), botonMenu(a))),
        enlaces.length ? el("div", { class: "det-enlaces" },
          enlaces.map(([texto, url]) => el("button", { type: "button", text: texto, onclick: () => abrirEnlace(url) }))) : null),
      el("div", { class: "det-cuerpo" },
        el("div", { class: "det-izq" },
          el("div", { class: "det-acerca" }, parrafos.map((p) => el("p", { text: p }))),
          d?.funciones?.length ? el("h3", { class: "det-h", text: t("det.funciones") }) : null,
          d?.funciones?.length ? el("ol", { class: "det-funciones" }, d.funciones.map((f, i) =>
            el("li", {}, el("span", { class: "num", text: String(i + 1).padStart(2, "0") }), el("b", { text: f.titulo }), el("p", { text: f.texto })))) : null),
        el("div", { class: "det-der" },
          el("h3", { class: "det-h", text: t("det.ultima") }),
          el("dl", { class: "det-datos" }, [
            [t("det.version"), ultima?.version || "—"],
            [t("det.publicada"), ultima?.fecha ? formatoFecha(ultima.fecha) : "—"],
            !a.skill && [t("det.descarga"), tamano],
            [t("det.plataformas"), d?.plataformas || "Windows"],
          ].filter(Boolean).map(([k, v]) => el("div", {}, el("dt", { text: k }), el("dd", { text: v })))),
          el("h3", { class: "det-h", text: t("det.novedades") }),
          notas,
          ultima?.notas ? el("button", { type: "button", class: "det-registro", text: t("det.registro"), onclick: () => abrirEnlace(ultima.notas) }) : null))));

  if (viejo) viejo.replaceWith(panel);
  else document.body.append(panel);
  panel.querySelector(".det-cuerpo").scrollTop = desplazado;
  if (enfocado) panel.querySelector(`.${enfocado.split(" ").filter(Boolean).join(".")}`)?.focus();
}

/* ---------------- Acciones generales ---------------- */

function abrirEnlace(url) {
  api("/api/enlace", { url }).catch((e) => avisar(e.message, true));
}

let temporizadorAviso;
function avisar(texto, esError = false) {
  const a = $("#aviso");
  a.textContent = texto;
  a.classList.toggle("error", esError);
  a.hidden = false;
  clearTimeout(temporizadorAviso);
  temporizadorAviso = setTimeout(() => { a.hidden = true; }, esError ? 7000 : 4500);
}

$$(".segmento-vista button").forEach((b) => b.addEventListener("click", () => { ui.modo = b.dataset.modo; guardar("ca.modo", ui.modo); pintar(); }));
$$("[data-filtro]").forEach((b) => b.addEventListener("click", () => { ui.filtro = b.dataset.filtro; guardar("ca.filtro", ui.filtro); pintar(); }));
$("#orden").value = ui.orden;
$("#orden").addEventListener("change", (ev) => { ui.orden = ev.target.value; guardar("ca.orden", ui.orden); pintar(); });
// Dos buscadores (barra y barra lateral) con la misma búsqueda.
$$("#buscar, #buscar-lateral").forEach((campo) => campo.addEventListener("input", (ev) => {
  ui.busqueda = ev.target.value;
  $$("#buscar, #buscar-lateral").forEach((otro) => { if (otro !== campo) otro.value = ui.busqueda; });
  pintar();
}));
// En la cuadrícula el buscador se despliega con la lupa; Escape lo cierra y borra la búsqueda.
$("#btn-buscar").addEventListener("click", () => {
  const abierto = document.body.classList.toggle("buscando");
  if (abierto) return $("#buscar").focus();
  if (ui.busqueda) { ui.busqueda = ""; $$("#buscar, #buscar-lateral").forEach((i) => { i.value = ""; }); pintar(); }
});
$("#buscar").addEventListener("keydown", (ev) => { if (ev.key === "Escape") { ev.stopPropagation(); $("#btn-buscar").click(); } });

/* ---------------- Modo claro / oscuro ----------------
   Oscuro por defecto (tema.js lo aplica antes de pintar). Al cambiar, el modo nuevo se abre en un
   círculo desde el botón; la página anterior se queda quieta y solo se apaga un poco cuando llega
   la noche. Al terminar, el sol y la luna se cambian con un pequeño rebote. */

const temaActual = () => (document.documentElement.dataset.tema === "oscuro" ? "oscuro" : "claro");

function textoBotonTema() {
  const b = $("#btn-tema");
  const texto = t(temaActual() === "oscuro" ? "tema.aClaro" : "tema.aOscuro");
  b.title = texto;
  b.setAttribute("aria-label", texto);
}

function ponerTema(tema) {
  document.documentElement.dataset.tema = tema;
  guardar("ca.tema", tema);
  textoBotonTema();
}
const iconoTema = () => { $("#btn-tema").dataset.icono = temaActual() === "oscuro" ? "sol" : "luna"; };
iconoTema();

let temaEnCurso = false;
$("#btn-tema").addEventListener("click", () => {
  // Un clic durante el cambio se ignora: si no, el anterior se corta a medias.
  if (temaEnCurso) return;
  const nuevo = temaActual() === "oscuro" ? "claro" : "oscuro";
  if (matchMedia("(prefers-reduced-motion: reduce)").matches || !document.startViewTransition) {
    ponerTema(nuevo);
    iconoTema();
    return;
  }
  const r = $("#btn-tema").getBoundingClientRect();
  const x = r.left + r.width / 2, y = r.top + r.height / 2;
  // El círculo termina un 10 % más allá de la esquina más lejana: así esa esquina queda cubierta
  // antes del final de la curva, sin un pedazo del modo anterior achicándose lento.
  const radio = Math.hypot(Math.max(x, innerWidth - x), Math.max(y, innerHeight - y)) * 1.1;
  temaEnCurso = true;
  const transicion = document.startViewTransition(() => ponerTema(nuevo));
  transicion.ready.then(() => {
    const opciones = { duration: 460, easing: "cubic-bezier(.6, 0, .3, 1)" };
    document.documentElement.animate({ clipPath: [`circle(0px at ${x}px ${y}px)`, `circle(${radio}px at ${x}px ${y}px)`] },
      { ...opciones, pseudoElement: "::view-transition-new(root)" });
    if (nuevo === "oscuro") {
      document.documentElement.animate({ filter: ["brightness(1)", "brightness(.72)"] }, { ...opciones, pseudoElement: "::view-transition-old(root)" });
    }
  }).catch(() => {});
  // Lo que pasa durante el revelado queda tapado por las capturas: el icono gira al terminar.
  transicion.finished.then(iconoTema, iconoTema).finally(() => { temaEnCurso = false; });
});

$("#btn-revisar").addEventListener("click", async () => {
  try { await api("/api/revisar", {}); } catch (e) { avisar(e.message, true); }
  setTimeout(refrescar, 150);
});

$("#banner-cerrar").addEventListener("click", () => { ui.bannerOculto = ui.estado?.propia?.version || ""; pintar(); });
$("#banner-novedades").addEventListener("click", () => ui.estado?.propia && abrirEnlace(ui.estado.propia.notas));
$("#banner-actualizar").addEventListener("click", async () => {
  try { await api("/api/launcher/actualizar", {}); } catch (e) { avisar(e.message, true); }
  refrescar();
});

/* Ajustes */
function abrirAjustes() { $("#velo").hidden = false; $("#ajustes").hidden = false; $("#aj-auto").focus(); }
function cerrarAjustes() { $("#velo").hidden = true; $("#ajustes").hidden = true; }
$("#btn-ajustes").addEventListener("click", abrirAjustes);
$("#ajustes-cerrar").addEventListener("click", cerrarAjustes);
$("#velo").addEventListener("click", cerrarAjustes);
async function guardarAjustes() {
  const a = {
    revisarAuto: $("#aj-auto").checked, intervaloHoras: 24,
    idioma: $("#aj-idioma").value, bandeja: $("#aj-bandeja").checked, iniciarSesion: $("#aj-inicio").checked,
  };
  try { await api("/api/ajustes", a); } catch (e) { avisar(e.message, true); }
  refrescar();
}
// Elegir «manualmente» apaga el interruptor y «cada 24 horas» lo enciende (y al revés).
$("#aj-intervalo").addEventListener("change", (ev) => { $("#aj-auto").checked = ev.target.value === "24"; guardarAjustes(); });
$("#aj-auto").addEventListener("change", () => { $("#aj-intervalo").value = $("#aj-auto").checked ? "24" : "manual"; guardarAjustes(); });
["#aj-idioma", "#aj-bandeja", "#aj-inicio"].forEach((s) => $(s).addEventListener("change", guardarAjustes));

/* ---------------- Ventana (solo dentro del launcher, no en un navegador) ---------------- */

if (typeof window.caArrastrar === "function") {
  $("#controles").hidden = false;
  const barra = $("#barra");
  const interactivo = "button, a, input, select, nav button";
  barra.addEventListener("mousedown", (ev) => {
    if (ev.button !== 0 || ev.detail > 1 || ev.target.closest(interactivo)) return;
    window.caArrastrar();
  });
  barra.addEventListener("dblclick", (ev) => {
    if (!ev.target.closest(interactivo)) window.caMaximizar().then(actualizarMaximizada);
  });
  $$(".redim").forEach((r) => r.addEventListener("mousedown", (ev) => {
    if (ev.button === 0) window.caRedimensionar(r.dataset.borde);
  }));
  $("#btn-min").addEventListener("click", () => window.caMinimizar());
  $("#btn-max").addEventListener("click", () => window.caMaximizar().then(actualizarMaximizada));
  $("#btn-cerrar").addEventListener("click", () => window.caCerrar());
  const actualizarMaximizada = async () => {
    const max = await window.caMaximizada();
    document.body.classList.toggle("maximizada", max);
    $("#btn-max").setAttribute("aria-label", t(max ? "restaurar" : "maximizar"));
    $("#btn-max").title = t(max ? "restaurar" : "maximizar");
  };
  window.addEventListener("resize", actualizarMaximizada);
  actualizarMaximizada();
  // Como en macOS: con la ventana en segundo plano, el semáforo se pone gris.
  const actualizarActiva = () => document.body.classList.toggle("inactiva", !document.hasFocus());
  window.addEventListener("focus", actualizarActiva);
  window.addEventListener("blur", actualizarActiva);
  actualizarActiva();
} else {
  $$(".redim").forEach((r) => r.remove());
}

refrescar();
