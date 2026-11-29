"use strict";
// Modo claro u oscuro antes de pintar nada, para que la ventana no parpadee. Claro por defecto.
(() => {
  let tema = "claro";
  try { tema = localStorage.getItem("ca.tema") || "claro"; } catch { /* sin almacenamiento */ }
  document.documentElement.dataset.tema = tema === "oscuro" ? "oscuro" : "claro";
})();
