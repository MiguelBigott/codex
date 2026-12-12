"use strict";
// Modo claro u oscuro antes de pintar nada, para que la ventana no parpadee. Oscuro por defecto;
// quien eligió el claro con el botón lo sigue viendo claro.
(() => {
  let tema = "oscuro";
  try { tema = localStorage.getItem("ca.tema") || "oscuro"; } catch { /* sin almacenamiento */ }
  document.documentElement.dataset.tema = tema === "claro" ? "claro" : "oscuro";
})();
