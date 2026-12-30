/* RetroArch Playlist Doctor - local web UI. Vanilla JS, no network except the
   local API. All data from files is inserted with textContent / createElement
   (never HTML strings), so playlist labels and paths cannot inject markup. */
(function () {
  "use strict";

  // Namespace taken from the inline sprite so no URL literal is needed here.
  var SVGNS = document.getElementById("sprite").namespaceURI;

  // ---------- i18n ----------
  var I18N = {
    en: {
      "app.title": "RetroArch Playlist Doctor",
      "nav.label": "Sections", "lang.label": "Language",
      "tab.playlists": "Playlists", "tab.backups": "Backups",
      "demo.try": "Try with demo data", "demo.mode": "Demo data",
      "demo.confirm.title": "Switch to demo data?",
      "demo.confirm.text": "A fake RetroArch folder with invented games will be created in a temporary location and shown instead. Your real files are not touched.",
      "demo.confirm.yes": "Use demo data", "demo.ready": "Demo data loaded. It is safe to experiment.",
      "safety.note": "Nothing is changed until you preview the changes and confirm. A backup of every changed playlist is made first, and you can restore it from the Backups tab.",
      "fix.title": "What should be fixed?",
      "fix.dead": "Remove dead entries", "fix.dead.d": "Entries whose game file no longer exists.",
      "fix.dupe": "Remove duplicates", "fix.dupe.d": "Same game and core listed more than once.",
      "fix.core": "Reset missing cores", "fix.core.d": "Set to DETECT so RetroArch asks again.",
      "fix.thumb": "Rename thumbnails", "fix.thumb.d": "So RetroArch finds the images it looks for.",
      "fix.remap": "Moved your games? Rewrite a folder path",
      "fix.remap.add": "Add another path", "fix.remap.old": "Old folder path", "fix.remap.new": "New folder path",
      "fix.remap.remove": "Remove this path",
      "fix.preview": "Preview changes",
      "fix.none": "Choose at least one fix first.",
      "scope.all": "Applies to all {n} playlists", "scope.some": "Applies to {n} selected playlist(s)",
      "sel.all": "Select all", "sel.none": "Select none", "sel.card": "Include this playlist",
      "pl.title": "Your playlists", "scan.again": "Scan again", "scanning": "Scanning playlists",
      "sum.playlists": "Playlists", "sum.entries": "Entries", "sum.dead": "Dead paths", "sum.dupes": "Duplicates", "sum.cores": "Missing cores", "sum.thumbs": "Thumbnail mismatches",
      "badge.healthy": "Healthy", "badge.dead": "{n} dead", "badge.dupes": "{n} duplicate(s)", "badge.cores": "{n} missing core(s)", "badge.thumbs": "{n} thumbnail(s)",
      "badge.legacy": "Old format", "badge.unreadable": "Unreadable",
      "card.entries": "{n} entries", "card.details": "Details", "score.label": "Health score {n} out of 100",
      "empty.title": "No playlists found", "empty.text": "There are no .lpl playlist files in this RetroArch folder yet.",
      "err.title": "Could not open a RetroArch folder", "err.hint": "Start with --dir pointing at your RetroArch folder, or try the demo data.",
      "dir.label": "RetroArch folder", "dir.demo": "demo folder",
      "drawer.dead": "Dead paths (game file missing)", "drawer.dupes": "Duplicates", "drawer.cores": "Missing cores", "drawer.thumbs": "Thumbnails",
      "drawer.notes": "Notes", "drawer.ok": "No problems found in this playlist.", "drawer.keeps": "Entry {n} is kept, the rest are duplicates: ",
      "thumb.mismatch": "{kind}: has \u201c{found}\u201d, RetroArch looks for \u201c{expected}\u201d",
      "thumb.missing": "{kind}: missing (info only): \u201c{expected}\u201d",
      "diff.title": "Preview of the changes",
      "diff.note": "Nothing has been written yet. Red lines will be removed or replaced, green lines are what they become.",
      "diff.before": "Before", "diff.after": "After", "diff.apply": "Apply these changes",
      "diff.entries": "{a} \u2192 {b} entries", "diff.nochange": "No changes for this playlist.",
      "diff.nothing": "There is nothing to change with these options.",
      "diff.total": "{n} change(s) in {f} playlist(s)", "diff.skipped": "Skipped: ",
      "d.remap": "path", "d.dead": "dead entry", "d.dupe": "duplicate", "d.core": "core", "d.thumb": "thumbnail",
      "apply.title": "Apply the changes?",
      "apply.text": "{n} change(s) will be written. A backup of the original playlists is made first; you can undo this from the Backups tab.",
      "apply.yes": "Yes, apply", "common.cancel": "Cancel", "common.close": "Close",
      "apply.done": "Done. Backup saved in {dir}", "apply.running": "Applying\u2026",
      "bk.title": "Backups", "bk.refresh": "Refresh", "bk.root": "Backup folder: {dir}",
      "bk.empty": "No backups yet. One is created automatically each time you apply changes.",
      "bk.files": "{n} file(s)", "bk.restore": "Restore",
      "restore.title": "Restore this backup?",
      "restore.text": "The playlists in \u201c{name}\u201d will replace the current ones. The current versions are saved to a new backup first, so this can be undone too.",
      "restore.yes": "Yes, restore", "restore.done": "Restored {n} file(s).",
      "err.generic": "Something went wrong: {msg}", "err.auth": "The session token is missing or wrong. Open the address printed in the terminal again.",
      "err.network": "Cannot reach the local server. Is playlist-doctor still running?"
    },
    es: {
      "app.title": "RetroArch Playlist Doctor",
      "nav.label": "Secciones", "lang.label": "Idioma",
      "tab.playlists": "Listas", "tab.backups": "Copias de seguridad",
      "demo.try": "Probar con datos de demo", "demo.mode": "Datos de demo",
      "demo.confirm.title": "\u00bfCambiar a datos de demo?",
      "demo.confirm.text": "Se crear\u00e1 en una ubicaci\u00f3n temporal una carpeta de RetroArch falsa con juegos inventados y se mostrar\u00e1 en su lugar. Tus archivos reales no se tocan.",
      "demo.confirm.yes": "Usar datos de demo", "demo.ready": "Datos de demo cargados. Puedes experimentar sin riesgo.",
      "safety.note": "No se cambia nada hasta que veas la vista previa y confirmes. Antes se hace una copia de seguridad de cada lista modificada y puedes restaurarla desde la pesta\u00f1a Copias de seguridad.",
      "fix.title": "\u00bfQu\u00e9 se debe arreglar?",
      "fix.dead": "Quitar entradas muertas", "fix.dead.d": "Entradas cuyo archivo de juego ya no existe.",
      "fix.dupe": "Quitar duplicados", "fix.dupe.d": "El mismo juego y n\u00facleo repetido varias veces.",
      "fix.core": "Restablecer n\u00facleos que faltan", "fix.core.d": "Se pone DETECT para que RetroArch vuelva a preguntar.",
      "fix.thumb": "Renombrar miniaturas", "fix.thumb.d": "Para que RetroArch encuentre las im\u00e1genes que busca.",
      "fix.remap": "\u00bfMoviste tus juegos? Reescribe una ruta de carpeta",
      "fix.remap.add": "A\u00f1adir otra ruta", "fix.remap.old": "Ruta de carpeta antigua", "fix.remap.new": "Ruta de carpeta nueva",
      "fix.remap.remove": "Quitar esta ruta",
      "fix.preview": "Vista previa de cambios",
      "fix.none": "Elige primero al menos un arreglo.",
      "scope.all": "Se aplica a las {n} listas", "scope.some": "Se aplica a {n} lista(s) seleccionada(s)",
      "sel.all": "Seleccionar todas", "sel.none": "Quitar selecci\u00f3n", "sel.card": "Incluir esta lista",
      "pl.title": "Tus listas", "scan.again": "Volver a analizar", "scanning": "Analizando listas",
      "sum.playlists": "Listas", "sum.entries": "Entradas", "sum.dead": "Rutas muertas", "sum.dupes": "Duplicados", "sum.cores": "N\u00facleos que faltan", "sum.thumbs": "Miniaturas mal nombradas",
      "badge.healthy": "Sana", "badge.dead": "{n} muerta(s)", "badge.dupes": "{n} duplicado(s)", "badge.cores": "{n} n\u00facleo(s) falta(n)", "badge.thumbs": "{n} miniatura(s)",
      "badge.legacy": "Formato antiguo", "badge.unreadable": "Ilegible",
      "card.entries": "{n} entradas", "card.details": "Detalles", "score.label": "Puntuaci\u00f3n de salud {n} de 100",
      "empty.title": "No se encontraron listas", "empty.text": "Todav\u00eda no hay archivos .lpl en esta carpeta de RetroArch.",
      "err.title": "No se pudo abrir una carpeta de RetroArch", "err.hint": "Inicia con --dir apuntando a tu carpeta de RetroArch, o prueba los datos de demo.",
      "dir.label": "Carpeta de RetroArch", "dir.demo": "carpeta de demo",
      "drawer.dead": "Rutas muertas (falta el archivo del juego)", "drawer.dupes": "Duplicados", "drawer.cores": "N\u00facleos que faltan", "drawer.thumbs": "Miniaturas",
      "drawer.notes": "Notas", "drawer.ok": "No se encontraron problemas en esta lista.", "drawer.keeps": "Se conserva la entrada {n}, el resto son duplicados: ",
      "thumb.mismatch": "{kind}: tiene \u201c{found}\u201d, RetroArch busca \u201c{expected}\u201d",
      "thumb.missing": "{kind}: falta (solo informaci\u00f3n): \u201c{expected}\u201d",
      "diff.title": "Vista previa de los cambios",
      "diff.note": "Todav\u00eda no se ha escrito nada. Las l\u00edneas rojas se quitar\u00e1n o reemplazar\u00e1n; las verdes son en lo que se convierten.",
      "diff.before": "Antes", "diff.after": "Despu\u00e9s", "diff.apply": "Aplicar estos cambios",
      "diff.entries": "{a} \u2192 {b} entradas", "diff.nochange": "Sin cambios en esta lista.",
      "diff.nothing": "No hay nada que cambiar con estas opciones.",
      "diff.total": "{n} cambio(s) en {f} lista(s)", "diff.skipped": "Omitida: ",
      "d.remap": "ruta", "d.dead": "entrada muerta", "d.dupe": "duplicado", "d.core": "n\u00facleo", "d.thumb": "miniatura",
      "apply.title": "\u00bfAplicar los cambios?",
      "apply.text": "Se escribir\u00e1n {n} cambio(s). Antes se hace una copia de las listas originales; puedes deshacerlo desde la pesta\u00f1a Copias de seguridad.",
      "apply.yes": "S\u00ed, aplicar", "common.cancel": "Cancelar", "common.close": "Cerrar",
      "apply.done": "Hecho. Copia guardada en {dir}", "apply.running": "Aplicando\u2026",
      "bk.title": "Copias de seguridad", "bk.refresh": "Actualizar", "bk.root": "Carpeta de copias: {dir}",
      "bk.empty": "Todav\u00eda no hay copias. Se crea una autom\u00e1ticamente cada vez que aplicas cambios.",
      "bk.files": "{n} archivo(s)", "bk.restore": "Restaurar",
      "restore.title": "\u00bfRestaurar esta copia?",
      "restore.text": "Las listas de \u201c{name}\u201d reemplazar\u00e1n a las actuales. Las versiones actuales se guardan antes en una copia nueva, as\u00ed que esto tambi\u00e9n se puede deshacer.",
      "restore.yes": "S\u00ed, restaurar", "restore.done": "Se restauraron {n} archivo(s).",
      "err.generic": "Algo sali\u00f3 mal: {msg}", "err.auth": "Falta el token de sesi\u00f3n o es incorrecto. Abre de nuevo la direcci\u00f3n que aparece en la terminal.",
      "err.network": "No se puede conectar con el servidor local. \u00bfSigue en marcha playlist-doctor?"
    }
  };

  var lang = "en";
  function t(key, vars) {
    var s = (I18N[lang] && I18N[lang][key]) || I18N.en[key] || key;
    if (vars) {
      s = s.replace(/\{(\w+)\}/g, function (m, k) { return vars[k] === undefined ? m : String(vars[k]); });
    }
    return s;
  }

  // ---------- helpers ----------
  function $(id) { return document.getElementById(id); }
  function el(tag, attrs) {
    var n = document.createElement(tag);
    var i, c;
    if (attrs) {
      Object.keys(attrs).forEach(function (k) {
        if (k === "class") n.className = attrs[k];
        else if (k === "text") n.textContent = attrs[k];
        else n.setAttribute(k, attrs[k]);
      });
    }
    for (i = 2; i < arguments.length; i++) {
      c = arguments[i];
      if (c === null || c === undefined || c === false) continue;
      n.appendChild(typeof c === "string" ? document.createTextNode(c) : c);
    }
    return n;
  }
  function icon(name, cls) {
    var s = document.createElementNS(SVGNS, "svg");
    s.setAttribute("class", "ico" + (cls ? " " + cls : ""));
    s.setAttribute("aria-hidden", "true");
    var u = document.createElementNS(SVGNS, "use");
    u.setAttribute("href", "#i-" + name);
    s.appendChild(u);
    return s;
  }
  function clear(n) { while (n.firstChild) n.removeChild(n.firstChild); }
  function sum(arr, f) { return arr.reduce(function (a, x) { return a + f(x); }, 0); }
  function len(a) { return a ? a.length : 0; }

  // ---------- API ----------
  var token = "";
  try {
    var m = /(?:^|[#&])token=([0-9A-Za-z_-]+)/.exec(location.hash);
    if (m) {
      token = m[1];
      try { sessionStorage.setItem("pd-token", token); } catch (e) { /* ignore */ }
      history.replaceState(null, "", location.pathname + location.search);
    } else {
      token = sessionStorage.getItem("pd-token") || "";
    }
  } catch (e) { /* ignore */ }

  function ApiError(status, msg, body) { this.status = status; this.message = msg; this.body = body; }

  function api(path, method, body) {
    var opts = { method: method || "GET", headers: { "X-Token": token }, cache: "no-store" };
    if (body !== undefined) {
      opts.headers["Content-Type"] = "application/json";
      opts.body = JSON.stringify(body);
    }
    return fetch(path, opts).then(function (r) {
      return r.text().then(function (txt) {
        var data = null;
        try { data = txt ? JSON.parse(txt) : null; } catch (e) { data = null; }
        if (!r.ok) {
          var msg = (data && data.error) || ("HTTP " + r.status);
          if (r.status === 401) msg = t("err.auth");
          throw new ApiError(r.status, msg, data);
        }
        return data;
      });
    }, function () { throw new ApiError(0, t("err.network")); });
  }

  // ---------- state ----------
  var state = {
    info: null, infoError: "", playlists: [], selected: {}, loading: false,
    backups: null, backupRoot: "", pending: null, busy: false
  };

  // ---------- toasts ----------
  function toast(kind, msg) {
    var box = $("toasts");
    var n = el("div", { "class": "toast " + kind }, icon(kind === "ok" ? "check" : kind === "err" ? "alert" : "info"), el("span", { text: msg }));
    box.appendChild(n);
    while (box.children.length > 4) box.removeChild(box.firstChild);
    setTimeout(function () {
      n.classList.add("out");
      setTimeout(function () { if (n.parentNode) n.parentNode.removeChild(n); }, 300);
    }, kind === "err" ? 8000 : 4500);
  }
  function fail(e) {
    var msg = e && e.message ? e.message : String(e);
    toast("err", t("err.generic", { msg: msg }));
  }

  // ---------- dialogs (focus management) ----------
  var dialogStack = [];
  var FOCUSABLE = 'button:not([disabled]), input:not([disabled]), [href], [tabindex]:not([tabindex="-1"])';

  function openOverlay(id, focusSel) {
    var ov = $(id);
    dialogStack.push({ ov: ov, opener: document.activeElement });
    ov.hidden = false;
    var target = (focusSel && ov.querySelector(focusSel)) || ov.querySelector(FOCUSABLE);
    if (target) target.focus();
  }
  function closeOverlay(id) {
    var ov = $(id);
    ov.hidden = true;
    for (var i = dialogStack.length - 1; i >= 0; i--) {
      if (dialogStack[i].ov === ov) {
        var op = dialogStack[i].opener;
        dialogStack.splice(i, 1);
        if (op && op.focus && document.contains(op)) op.focus();
        break;
      }
    }
  }
  document.addEventListener("keydown", function (e) {
    if (!dialogStack.length) return;
    var top = dialogStack[dialogStack.length - 1].ov;
    if (e.key === "Escape") {
      e.preventDefault();
      if (top.id === "confirm-ov") resolveConfirm(false);
      else closeOverlay(top.id);
      return;
    }
    if (e.key === "Tab") {
      var f = Array.prototype.filter.call(top.querySelectorAll(FOCUSABLE), function (x) { return x.offsetParent !== null || x === document.activeElement; });
      if (!f.length) return;
      var first = f[0], last = f[f.length - 1];
      if (e.shiftKey && (document.activeElement === first || !top.contains(document.activeElement))) { e.preventDefault(); last.focus(); }
      else if (!e.shiftKey && (document.activeElement === last || !top.contains(document.activeElement))) { e.preventDefault(); first.focus(); }
    }
  });
  Array.prototype.forEach.call(document.querySelectorAll(".overlay"), function (ov) {
    ov.addEventListener("mousedown", function (e) {
      if (e.target !== ov) return;
      if (ov.id === "confirm-ov") resolveConfirm(false);
      else closeOverlay(ov.id);
    });
  });
  Array.prototype.forEach.call(document.querySelectorAll("[data-close]"), function (b) {
    b.addEventListener("click", function () { closeOverlay(b.getAttribute("data-close") + "-ov"); });
  });

  var confirmResolve = null;
  function confirmDialog(title, text, yesLabel, danger) {
    return new Promise(function (resolve) {
      $("confirm-title").textContent = title;
      $("confirm-text").textContent = text;
      $("confirm-yes").textContent = yesLabel;
      $("confirm-no").textContent = t("common.cancel");
      $("confirm-yes").className = "btn " + (danger ? "btn-danger" : "btn-primary");
      confirmResolve = resolve;
      openOverlay("confirm-ov", "#confirm-no");
    });
  }
  function resolveConfirm(v) {
    if (!confirmResolve) return;
    var r = confirmResolve;
    confirmResolve = null;
    closeOverlay("confirm-ov");
    r(v);
  }
  $("confirm-yes").addEventListener("click", function () { resolveConfirm(true); });
  $("confirm-no").addEventListener("click", function () { resolveConfirm(false); });

  // ---------- language ----------
  function applyStatic() {
    document.documentElement.lang = lang;
    Array.prototype.forEach.call(document.querySelectorAll("[data-i18n]"), function (n) { n.textContent = t(n.getAttribute("data-i18n")); });
    Array.prototype.forEach.call(document.querySelectorAll("[data-i18n-aria]"), function (n) { n.setAttribute("aria-label", t(n.getAttribute("data-i18n-aria"))); });
    Array.prototype.forEach.call(document.querySelectorAll(".lang-btn"), function (b) {
      b.setAttribute("aria-pressed", b.getAttribute("data-lang") === lang ? "true" : "false");
    });
    Array.prototype.forEach.call(document.querySelectorAll(".remap-row"), labelRemapRow);
  }
  function setLang(l) {
    lang = I18N[l] ? l : "en";
    try { localStorage.setItem("pd-lang", lang); } catch (e) { /* ignore */ }
    applyStatic();
    renderAll();
    if (state.pending && !$("diff-ov").hidden) renderDiff();
  }
  Array.prototype.forEach.call(document.querySelectorAll(".lang-btn"), function (b) {
    b.addEventListener("click", function () { setLang(b.getAttribute("data-lang")); });
  });

  // ---------- tabs ----------
  var TABS = ["scan", "backups"];
  function showTab(name, focus) {
    TABS.forEach(function (n) {
      var sel = n === name;
      var tab = $("tab-" + n);
      tab.setAttribute("aria-selected", sel ? "true" : "false");
      tab.tabIndex = sel ? 0 : -1;
      $("view-" + n).hidden = !sel;
      if (sel && focus) tab.focus();
    });
    if (name === "backups") loadBackups();
  }
  Array.prototype.forEach.call(document.querySelectorAll(".tab"), function (tab) {
    tab.addEventListener("click", function () { showTab(tab.getAttribute("data-tab")); });
    tab.addEventListener("keydown", function (e) {
      var i = TABS.indexOf(tab.getAttribute("data-tab"));
      if (e.key === "ArrowRight") { e.preventDefault(); showTab(TABS[(i + 1) % TABS.length], true); }
      else if (e.key === "ArrowLeft") { e.preventDefault(); showTab(TABS[(i + TABS.length - 1) % TABS.length], true); }
      else if (e.key === "Home") { e.preventDefault(); showTab(TABS[0], true); }
      else if (e.key === "End") { e.preventDefault(); showTab(TABS[TABS.length - 1], true); }
    });
  });

  // ---------- rendering: summary / cards ----------
  function tone(p) {
    if (p.format !== "json") return "red";
    if (p.score >= 90) return "green";
    if (p.score >= 60) return "amber";
    return "red";
  }
  function thumbMismatches(p) { return (p.thumbnails || []).filter(function (x) { return x.status === "mismatch"; }); }
  function dupCount(p) { return sum(p.duplicates || [], function (g) { return len(g.indexes) - 1; }); }

  function renderDir() {
    var d = $("dirline");
    if (state.info && state.info.dirs) {
      d.textContent = t("dir.label") + ": " + state.info.dirs.root + (state.info.demo ? " (" + t("dir.demo") + ")" : "");
    } else {
      d.textContent = "";
    }
    $("demo-pill").hidden = !(state.info && state.info.demo);
  }

  function stat(cls, n, label, i) {
    var s = el("div", { "class": "stat " + cls }, el("b", { text: String(n) }), el("span", { text: label }));
    s.style.setProperty("animation-delay", (i * 50) + "ms");
    return s;
  }
  function renderSummary() {
    var box = $("summary");
    clear(box);
    var ps = state.playlists;
    if (!ps.length) return;
    var dead = sum(ps, function (p) { return len(p.dead_paths); });
    var dup = sum(ps, dupCount);
    var cores = sum(ps, function (p) { return len(p.missing_cores); });
    var th = sum(ps, function (p) { return thumbMismatches(p).length; });
    box.appendChild(stat("", ps.length, t("sum.playlists"), 0));
    box.appendChild(stat("", sum(ps, function (p) { return p.entries || 0; }), t("sum.entries"), 1));
    box.appendChild(stat(dead ? "bad" : "good", dead, t("sum.dead"), 2));
    box.appendChild(stat(dup ? "warn" : "good", dup, t("sum.dupes"), 3));
    box.appendChild(stat(cores ? "warn" : "good", cores, t("sum.cores"), 4));
    box.appendChild(stat(th ? "warn" : "good", th, t("sum.thumbs"), 5));
  }

  function gauge(p, i) {
    var R = 32, C = 2 * Math.PI * R;
    var score = p.format === "json" ? Math.max(0, Math.min(100, p.score | 0)) : 0;
    var wrap = el("div", { "class": "gauge tone-" + tone(p), role: "img", "aria-label": t("score.label", { n: score }) });
    var svg = document.createElementNS(SVGNS, "svg");
    svg.setAttribute("viewBox", "0 0 80 80");
    svg.setAttribute("aria-hidden", "true");
    var track = document.createElementNS(SVGNS, "circle");
    var arc = document.createElementNS(SVGNS, "circle");
    [track, arc].forEach(function (c) { c.setAttribute("cx", "40"); c.setAttribute("cy", "40"); c.setAttribute("r", String(R)); });
    track.setAttribute("class", "track");
    arc.setAttribute("class", "arc");
    svg.appendChild(track);
    svg.appendChild(arc);
    wrap.appendChild(svg);
    wrap.appendChild(el("div", { "class": "num", "aria-hidden": "true", text: String(score) }));
    wrap.style.setProperty("--len", C.toFixed(2));
    wrap.style.setProperty("--off", (C * (1 - score / 100)).toFixed(2));
    wrap.style.setProperty("--i", String(i));
    return wrap;
  }

  function badge(cls, ic, text) { return el("span", { "class": "badge " + cls }, icon(ic), text); }

  function renderCards() {
    var grid = $("grid");
    clear(grid);
    grid.setAttribute("aria-busy", state.loading ? "true" : "false");
    var empty = $("empty");
    empty.hidden = true;
    if (state.loading) {
      for (var k = 0; k < 3; k++) grid.appendChild(el("div", { "class": "skel", "aria-hidden": "true" }));
      return;
    }
    if (state.infoError) {
      renderEmpty(t("err.title"), state.infoError + " " + t("err.hint"), true);
      return;
    }
    if (!state.playlists.length) {
      renderEmpty(t("empty.title"), t("empty.text"), true);
      return;
    }
    state.playlists.forEach(function (p, i) {
      var badges = el("div", { "class": "badges" });
      if (p.format === "unreadable") badges.appendChild(badge("red", "alert", t("badge.unreadable")));
      else if (p.format === "legacy") badges.appendChild(badge("amber", "alert", t("badge.legacy")));
      var dead = len(p.dead_paths), dup = dupCount(p), cores = len(p.missing_cores), th = thumbMismatches(p).length;
      if (dead) badges.appendChild(badge("red", "trash", t("badge.dead", { n: dead })));
      if (dup) badges.appendChild(badge("amber", "copy", t("badge.dupes", { n: dup })));
      if (cores) badges.appendChild(badge("amber", "cpu", t("badge.cores", { n: cores })));
      if (th) badges.appendChild(badge("amber", "image", t("badge.thumbs", { n: th })));
      if (!badges.children.length) badges.appendChild(badge("green", "check", t("badge.healthy")));

      var cb = el("input", { type: "checkbox", "aria-label": t("sel.card") + ": " + (p.name || p.file) });
      cb.checked = !!state.selected[p.file];
      cb.addEventListener("change", function () { state.selected[p.file] = cb.checked; renderScope(); });

      var details = el("button", { "class": "btn btn-ghost btn-sm", type: "button" }, icon("list"), t("card.details"));
      details.addEventListener("click", function () { openDrawer(p); });

      var card = el("article", { "class": "card" },
        el("div", { "class": "card-top" },
          gauge(p, i),
          el("div", { "class": "card-title" }, el("h3", { text: p.name || p.file }), el("div", { "class": "mono", text: p.file }))),
        badges,
        el("div", { "class": "card-foot" },
          el("label", { "class": "sel" }, cb, el("span", { text: t("card.entries", { n: p.entries || 0 }) })),
          details));
      card.style.setProperty("--i", String(i));
      grid.appendChild(card);
    });
  }

  function renderEmpty(title, text, withDemo) {
    var empty = $("empty");
    clear(empty);
    empty.hidden = false;
    empty.appendChild(el("h3", { text: title }));
    empty.appendChild(el("p", { text: text }));
    if (withDemo) {
      var b = el("button", { "class": "btn btn-primary", type: "button" }, icon("flask"), t("demo.try"));
      b.addEventListener("click", startDemo);
      empty.appendChild(b);
    }
  }

  function renderScope() {
    var ps = state.playlists;
    var n = ps.filter(function (p) { return state.selected[p.file]; }).length;
    $("scope").textContent = n ? t("scope.some", { n: n }) : t("scope.all", { n: ps.length });
    $("btn-selall").textContent = n === ps.length ? t("sel.none") : t("sel.all");
  }

  function renderAll() {
    renderDir();
    renderSummary();
    renderCards();
    $("fixpanel").hidden = !state.playlists.length || state.loading;
    renderScope();
    renderBackups();
  }

  // ---------- drawer ----------
  function section(titleKey, ic, items) {
    var ul = el("ul", { "class": "issue-list" });
    items.forEach(function (it, i) {
      var li = el("li", null, it);
      li.style.setProperty("--i", String(i));
      ul.appendChild(li);
    });
    return el("section", { "class": "issue-sec" }, el("h3", null, icon(ic), t(titleKey) + " (" + items.length + ")"), ul);
  }
  function line(main, sub) {
    var f = document.createDocumentFragment();
    f.appendChild(el("span", { text: main }));
    if (sub) f.appendChild(el("span", { "class": "path mono", text: sub }));
    return f;
  }

  function openDrawer(p) {
    $("drawer-title").textContent = p.name || p.file;
    var body = $("drawer-body");
    clear(body);
    body.appendChild(el("p", { "class": "muted mono", text: p.file + " \u2022 " + t("card.entries", { n: p.entries || 0 }) }));
    var any = false;
    if (p.error) { any = true; body.appendChild(el("div", { "class": "badges" }, badge("red", "alert", p.error))); }
    if (len(p.dead_paths)) {
      any = true;
      body.appendChild(section("drawer.dead", "trash", p.dead_paths.map(function (d) { return line("#" + (d.index + 1) + " " + d.label + " \u2014 " + d.reason, d.path); })));
    }
    if (len(p.duplicates)) {
      any = true;
      body.appendChild(section("drawer.dupes", "copy", p.duplicates.map(function (g) {
        var nums = g.indexes.map(function (x) { return "#" + (x + 1); }).join(", ");
        return line(t("drawer.keeps", { n: (g.indexes[0] || 0) + 1 }) + nums, g.path);
      })));
    }
    if (len(p.missing_cores)) {
      any = true;
      body.appendChild(section("drawer.cores", "cpu", p.missing_cores.map(function (c) { return line("#" + (c.index + 1) + " " + c.label, c.core_path); })));
    }
    if (len(p.thumbnails)) {
      any = true;
      body.appendChild(section("drawer.thumbs", "image", p.thumbnails.map(function (x) {
        var key = x.status === "mismatch" ? "thumb.mismatch" : "thumb.missing";
        return line("#" + (x.index + 1) + " " + x.label, t(key, { kind: x.kind, found: x.found || "", expected: x.expected }));
      })));
    }
    if (len(p.notes)) {
      body.appendChild(section("drawer.notes", "info", p.notes.map(function (n) { return line(n); })));
    }
    if (!any && !len(p.notes)) body.appendChild(el("p", { "class": "good-msg" }, icon("check"), t("drawer.ok")));
    openOverlay("drawer-ov", ".icon-btn");
  }

  // ---------- loading ----------
  function loadAll() {
    state.loading = true;
    state.infoError = "";
    renderAll();
    return api("/api/info").then(function (info) {
      state.info = info;
      return api("/api/scan");
    }).then(function (r) {
      state.playlists = r.playlists || [];
      var keep = {};
      state.playlists.forEach(function (p) { if (state.selected[p.file]) keep[p.file] = true; });
      state.selected = keep;
    }).catch(function (e) {
      state.playlists = [];
      state.info = null;
      state.infoError = e.message;
      if (e.status !== 500) fail(e);
    }).then(function () {
      state.loading = false;
      renderAll();
    });
  }

  // ---------- fix options / preview / apply ----------
  function addRemapRow(oldV, newV) {
    var row = el("div", { "class": "remap-row" });
    var o = el("input", { type: "text", "class": "remap-old", autocomplete: "off", spellcheck: "false" });
    var n = el("input", { type: "text", "class": "remap-new", autocomplete: "off", spellcheck: "false" });
    o.value = oldV || ""; n.value = newV || "";
    var rm = el("button", { "class": "icon-btn", type: "button" }, icon("x"));
    rm.addEventListener("click", function () {
      var rows = $("remap-rows");
      if (rows.children.length > 1) rows.removeChild(row);
      else { o.value = ""; n.value = ""; }
    });
    row.appendChild(o); row.appendChild(n); row.appendChild(rm);
    $("remap-rows").appendChild(row);
    labelRemapRow(row);
  }
  function labelRemapRow(row) {
    var o = row.querySelector(".remap-old"), n = row.querySelector(".remap-new"), b = row.querySelector("button");
    o.setAttribute("aria-label", t("fix.remap.old")); o.setAttribute("placeholder", t("fix.remap.old"));
    n.setAttribute("aria-label", t("fix.remap.new")); n.setAttribute("placeholder", t("fix.remap.new"));
    b.setAttribute("aria-label", t("fix.remap.remove")); b.setAttribute("title", t("fix.remap.remove"));
  }
  $("btn-addremap").addEventListener("click", function () { addRemapRow("", ""); });

  function buildRequest() {
    var req = {
      remove_dead: $("o-dead").checked, dedupe: $("o-dupe").checked,
      reset_missing_cores: $("o-core").checked, rename_thumbs: $("o-thumb").checked,
      remaps: [], files: []
    };
    Array.prototype.forEach.call($("remap-rows").children, function (row) {
      var o = row.querySelector(".remap-old").value.trim();
      var n = row.querySelector(".remap-new").value.trim();
      if (o) req.remaps.push({ old: o, "new": n });
    });
    state.playlists.forEach(function (p) {
      if (state.selected[p.file]) req.files.push(p.file);
    });
    return req;
  }
  function hasFix(r) { return r.remove_dead || r.dedupe || r.reset_missing_cores || r.rename_thumbs || r.remaps.length; }

  function setBusy(b) {
    state.busy = b;
    ["btn-preview", "btn-demo", "btn-rescan"].forEach(function (id) { $(id).disabled = b; });
    $("btn-apply").disabled = b || !(state.pending && state.pending.total);
  }

  $("btn-preview").addEventListener("click", function () {
    var req = buildRequest();
    if (!hasFix(req)) { toast("info", t("fix.none")); return; }
    setBusy(true);
    api("/api/preview", "POST", req).then(function (res) {
      state.pending = { req: req, res: res, total: 0 };
      renderDiff();
      openOverlay("diff-ov", "#btn-apply:not([disabled])");
    }).catch(fail).then(function () { setBusy(false); });
  });

  function parseDetail(s) {
    var m = /^(remap|remove dead|remove duplicate|reset core|rename thumbnail): ([\s\S]*)$/.exec(s);
    if (!m) return null;
    var kind = m[1], rest = m[2];
    if (kind === "remap" || kind === "rename thumbnail") {
      var i = rest.indexOf(" -> ");
      if (i < 0) return null;
      return { kind: kind === "remap" ? "remap" : "thumb", from: rest.slice(0, i), to: rest.slice(i + 4) };
    }
    if (kind === "reset core") {
      var j = rest.lastIndexOf(" (");
      if (j < 0 || rest.slice(-1) !== ")") return null;
      return { kind: "core", from: rest.slice(0, j) + " \u2014 " + rest.slice(j + 2, -1), to: "DETECT" };
    }
    return { kind: kind === "remove dead" ? "dead" : "dupe", from: rest, to: null };
  }
  function dline(cls, sign, text, tag) {
    return el("div", { "class": "dline " + cls },
      el("span", { "class": "sign", "aria-hidden": "true", text: sign }),
      el("span", { text: (tag ? "[" + tag + "] " : "") + text }));
  }
  function changeCount(pr) {
    return (pr.remapped || 0) + (pr.removed_dead || 0) + (pr.removed_duplicates || 0) + (pr.cores_reset || 0) + (pr.thumbnails_renamed || 0);
  }

  function renderDiff() {
    var body = $("diff-body");
    clear(body);
    var res = state.pending.res;
    var total = 0, files = 0;
    (res.playlists || []).forEach(function (pr, i) {
      var box = el("section", { "class": "dfile" });
      box.style.setProperty("animation-delay", (i * 60) + "ms");
      box.appendChild(el("header", null, el("span", { text: pr.file }),
        el("span", { "class": "muted", text: t("diff.entries", { a: pr.entries_before, b: pr.entries_after }) })));
      if (pr.error) {
        box.appendChild(dline("err", "!", t("diff.skipped") + pr.error));
      } else if (!pr.changed || !len(pr.details)) {
        box.appendChild(dline("note", " ", t("diff.nochange")));
      } else {
        files++;
        total += changeCount(pr) || len(pr.details);
        pr.details.forEach(function (d) {
          var p = parseDetail(d);
          if (!p) { box.appendChild(dline("note", " ", d)); return; }
          box.appendChild(dline("del", "\u2212", p.from, t("d." + p.kind)));
          if (p.to !== null) box.appendChild(dline("add", "+", p.to, t("d." + p.kind)));
        });
      }
      body.appendChild(box);
    });
    state.pending.total = total;
    $("diff-total").textContent = total ? t("diff.total", { n: total, f: files }) : t("diff.nothing");
    $("btn-apply").disabled = !total;
  }

  // Apply is only reachable from the preview dialog, and sends exactly the
  // request that was previewed (plus the explicit confirmation).
  $("btn-apply").addEventListener("click", function () {
    var pend = state.pending;
    if (!pend || !pend.total) return;
    confirmDialog(t("apply.title"), t("apply.text", { n: pend.total }), t("apply.yes"), false).then(function (ok) {
      if (!ok) return null;
      setBusy(true);
      toast("info", t("apply.running"));
      var req = Object.assign({}, pend.req, { confirm: true });
      return api("/api/apply", "POST", req).then(function (res) {
        closeOverlay("diff-ov");
        state.pending = null;
        toast("ok", t("apply.done", { dir: res.backup_dir || "-" }));
        state.backups = null;
        return loadAll();
      }).catch(fail).then(function () { setBusy(false); });
    });
  });

  $("btn-selall").addEventListener("click", function () {
    var all = state.playlists.every(function (p) { return state.selected[p.file]; });
    state.playlists.forEach(function (p) { state.selected[p.file] = !all; });
    renderCards();
    renderScope();
  });
  $("btn-rescan").addEventListener("click", function () { loadAll(); });

  // ---------- demo ----------
  function startDemo() {
    confirmDialog(t("demo.confirm.title"), t("demo.confirm.text"), t("demo.confirm.yes"), false).then(function (ok) {
      if (!ok) return;
      setBusy(true);
      api("/api/demo", "POST", {}).then(function () {
        state.selected = {}; state.backups = null; state.pending = null;
        toast("ok", t("demo.ready"));
        return loadAll();
      }).catch(fail).then(function () { setBusy(false); });
    });
  }
  $("btn-demo").addEventListener("click", startDemo);

  // ---------- backups ----------
  function loadBackups() {
    if (state.infoError) { state.backups = []; renderBackups(); return Promise.resolve(); }
    return api("/api/backups").then(function (r) {
      state.backups = (r.backups || []).slice().reverse();
      state.backupRoot = r.backup_root || "";
      renderBackups();
    }).catch(fail);
  }
  $("btn-rebackups").addEventListener("click", loadBackups);

  function fmtDate(s) {
    var d = new Date(s);
    if (isNaN(d.getTime())) return s || "";
    try { return d.toLocaleString(lang === "es" ? "es" : "en"); } catch (e) { return d.toLocaleString(); }
  }
  function renderBackups() {
    var box = $("blist");
    clear(box);
    $("bk-root").textContent = state.backupRoot ? t("bk.root", { dir: state.backupRoot }) : "";
    if (state.backups === null) return;
    if (!state.backups.length) {
      box.appendChild(el("div", { "class": "empty" }, icon("history"), el("p", { text: t("bk.empty") })));
      return;
    }
    state.backups.forEach(function (b, i) {
      var btn = el("button", { "class": "btn btn-ghost btn-sm", type: "button" }, icon("undo"), t("bk.restore"));
      btn.addEventListener("click", function () { restoreBackup(b); });
      var item = el("div", { "class": "bitem" },
        el("div", { "class": "ico-big" }, icon("history")),
        el("div", { "class": "info" }, el("b", { "class": "mono", text: b.name }), el("span", { "class": "muted", text: fmtDate(b.created) + " \u2022 " + t("bk.files", { n: b.files }) })),
        btn);
      item.style.setProperty("--i", String(i));
      box.appendChild(item);
    });
  }
  function restoreBackup(b) {
    confirmDialog(t("restore.title"), t("restore.text", { name: b.name }), t("restore.yes"), true).then(function (ok) {
      if (!ok) return null;
      return api("/api/restore", "POST", { backup: b.name, confirm: true }).then(function (r) {
        var n = r && r.result && r.result.restored ? r.result.restored.length : 0;
        toast("ok", t("restore.done", { n: n }));
        state.backups = null;
        return Promise.all([loadBackups(), loadAll()]);
      }).catch(fail);
    });
  }

  // ---------- init ----------
  (function init() {
    var saved = null;
    try { saved = localStorage.getItem("pd-lang"); } catch (e) { /* ignore */ }
    var guess = saved || ((navigator.language || "en").slice(0, 2).toLowerCase());
    lang = I18N[guess] ? guess : "en";
    addRemapRow("", "");
    applyStatic();
    loadAll();
  })();
})();
