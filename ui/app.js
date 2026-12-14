/* GraniteDB graph viewer — talks to the Go backend (no direct DB access).
 *
 * API used:
 *   POST /ai                  {message}            -> query JSON (dto.Query)
 *   POST /query               <query JSON>         -> {cursor, pattern, schema}
 *   GET  /query/{cursor}      ?limit=N             -> {rows: [Binding], end}
 *   GET  /labels                                -> {nodes: [{name,type}], edges: []}
 */
"use strict";

// ---------------------------------------------------------------------------
// State
// ---------------------------------------------------------------------------

const state = {
  nodes: new Map(),   // key -> {key, label, value, degree}
  edges: new Map(),   // key -> {key, fromKey, toKey, label, count}
  network: null,
  nodesDS: null,
  edgesDS: null,
  physicsPaused: false, // true = vis stopSimulation() — layout/stabilization paused
  lastRun: null,      // last executed part(s) — [query] or [query, query, ...]
  history: [],        // previous lastRun values, for the back button
  selectedNode: null, // node currently shown in the node view
  expanded: new Map(), // nodeKey -> Set of "dir|edgeLabel|otherLabel" combos already expanded
  busy: false,         // guard against parallel expansions
  filter: "",
  subgraphs: [],       // [{ nodeKeys: Set, edgeKeys: Set, signature: string }] — 1 row = 1 subgraph
  activeSub: null,     // null = "All"; otherwise a 0-based index into state.subgraphs
};

const $ = (id) => document.getElementById(id);

// ---------------------------------------------------------------------------
// i18n (CS/EN) — dictionary, language switcher, re-render of dynamic texts
// Note: CS plural forms are intentionally not supported — a single genitive
// form ("{n} uzlů") for all counters, acceptable for v1 (spec §3).
// ---------------------------------------------------------------------------

let lang = "en";

const I18N = {
  cs: {
    // ui.* — static texts (data-i18n / -placeholder / -title / -aria)
    "ui.title": "GraniteDB — Graph viewer",
    "ui.header.sub": "· graph viewer",
    "ui.theme.aria": "Téma",
    "ui.theme.light": "Světlé",
    "ui.theme.dark": "Tmavé",
    "ui.theme.auto": "Auto",
    "ui.onboard.1": "Popište dotaz (AI) nebo napište Query JSON v pravém panelu",
    "ui.onboard.2": "Spusťte dotaz (v AI sekci automaticky po vytvoření)",
    'ui.onboard.3': 'Klikněte na uzel — v pravém panelu detail; „← Zpět na dotaz“ vrátí',
    "ui.filter.placeholder": "Filtr uzlů…",
    "ui.toolbar.hint": "klik = detail · 2× klik = expand okolí",
    "ui.view.query.aria": "Dotaz",
    "ui.view.query.h2": "Dotaz",
    "ui.view.query.section.ai": "AI",
    "ui.view.query.label.ai": "Dotaz (přirozený jazyk)",
    "ui.view.query.placeholder.ai": "Např. Osoby, které pracují v Brně, a jejich města (Enter = spustit, Shift+Enter = nový řádek)",
    "ui.view.query.title.json": "Ctrl+Enter = spustit",
    "ui.view.query.auto": "po vytvoření rovnou spustit",
    "ui.view.query.btn.ai": "Vytvořit dotaz",
    "ui.view.query.section.json": "Query JSON",
    "ui.view.query.label.json": "Query JSON",
    "ui.view.query.btn.list": "Seznam uzlů",
    "ui.view.query.btn.run": "Spustit",
    "ui.view.query.btn.back": "Předchozí stav",
    "ui.view.query.btn.back.title": "Vrátí graf před posledním krokem",
    "ui.view.query.btn.back.aria": "Vrátit předchozí stav grafu",
    "ui.view.query.btn.clear": "Vymazat graf",
    "ui.view.node.aria": "Uzel",
    "ui.view.node.section": "Uzel",
    "ui.node.placeholder.title": "Klikněte na uzel v grafu…",
    "ui.node.placeholder.edges": "Zatím žádný uzel vybraný",
    "ui.node.btn.expand": "Rozšířit vybraná spojení",
    "ui.node.hint": "Double klik na uzel = expand celého okolí. Klik na řádek spojení = zaměřit souseda; double click na řádek = přidá tento uzel a propojí ho hranou; tlačítko rozšíří zaškrtnuté řádky (prázdný výběr = nic). Nové uzly se přidají k aktuálnímu grafu (Předchozí stav vrátí předchozí graf).",
    "ui.node.btn.back": "← Zpět na dotaz",
    "ui.select.all": "všechny uzly…",
    "ui.graph.no_value": "(bez hodnoty)",
    "ui.graph.btn.export": "Kopírovat Mermaid",
    "ui.graph.btn.export.title": "Kopíruje aktuálně zobrazený graf jako Mermaid do schránky",
    "ui.graph.btn.export.aria": "Kopírovat graf jako Mermaid",
    "ui.graph.btn.pause": "Pauza layoutu",
    "ui.graph.btn.pause.title": "Pozastaví fyziku a stabilizaci pohybu uzlů",
    "ui.graph.btn.pause.aria": "Pozastavit stabilizaci uzlů",
    "ui.graph.btn.resume": "Pokračovat",
    "ui.graph.btn.resume.title": "Obnoví fyziku a stabilizaci pohybu uzlů",
    "ui.graph.btn.resume.aria": "Obnovit stabilizaci uzlů",
    "status.physics.paused": "Stabilizace pozastavena — uzly jsou zafixovány.",
    "status.physics.resumed": "Stabilizace pokračuje.",
    "status.export.ok": "OK — Mermaid zkopírován do schránky.",
    "status.export.empty": "Graf je prázdný — není co exportovat.",
    "status.export.err": "Kopírování do schránky selhalo: {msg}",
    // status.* — footer (app.js only, state.lastStatus)
    "status.ready": "Připraveno · Enter v AI / Ctrl+Enter v editoru = spustit · / = filtr uzlů",
    "status.ai.empty": "Zadej dotaz do AI chatu.",
    "status.ai.busy": "AI generuje dotaz…",
    "status.run.busy": "Spouštím dotaz…",
    "status.ok.rows": "OK — {n} řádků z výsledku.",
    "status.ok.created": "Dotaz vytvořen — viz sekce Query JSON.",
    "status.err.json": "Query JSON: {msg}",
    "status.err.generic": "Chyba: {msg}",
    "status.back.empty": "Žádná historie.",
    "status.back.busy": "Vracím předchozí stav…",
    "status.ok.back": "OK — vraceno.",
    "status.ok.cleared": "Graf vymazán.",
    "status.list.busy": "Načítám seznam uzlů…",
    "status.ok.rows_list": "OK — {n} řádků (seznam uzlů).",
    "status.expand.none": "Žádná spojení nevybrána — zaškrtni aspoň jedno.",
    "status.expand.busy_btn": "Rozšiřuji uzel…",
    "status.ok.rows_expand_btn": "OK — rozšířeno, +{n} řádků.",
    "status.expand.busy_node": "Expanduji okolí uzlu…",
    "status.ok.rows_expand_node": "OK — okolí expandováno, +{n} řádků.",
    "status.err.expand_busy": "Expand je už probíhající…",
    "status.err.no_edges": "Tento typ uzlu nemá ve schématu žádné hrany.",
    "status.ok.expanded": "Okolí tohoto uzlu je už expandované.",
    "status.err.expand_failed": "Expand selhal: {msg}",
    "status.err.detail": "Detail: {msg}",
    "status.err.labels": "Pozor: {msg}",
    "status.neighbor.missing": "Soused není v grafu — double click ho přidá a propojí hranou.",
    "status.node.added": "Uzel {name} přidán do grafu.",
    "status.node.connected": "Uzel {name} je v grafu — přidána propojení (hrana).",
    "status.node.exists": "Uzel {name} je už v grafu.",
    "ui.sub.prev.aria": "Předchozí podgraf",
    "ui.sub.next.aria": "Další podgraf",
    "ui.sub.select.aria": "Podgrafy",
    "ui.sub.all": "Vše ({n}) podgrafů",
    "ui.sub.item": "{i}. {sig}",
    "status.sub.all": "OK — {n} podgrafů (vše zobrazeno).",
    "status.sub.switch": "Podgraf {i}/{n}.",
    "graph.counts.sub": "{nodes} uzlů, {edges} hran (podgraf)",
    // detail.* / graph.* — dynamic
    "detail.edges.live": "Přímá spojení ({n})",
    "detail.edges.graph": "Spojení (z grafu) ({n})",
    "graph.counts": "{nodes} uzlů, {edges} hran",
    "graph.counts.filter": "{visible}/{total} uzlů (filtr)",
  },
  en: {
    // ui.* — static text (data-i18n / -placeholder / -title / -aria)
    "ui.title": "GraniteDB — Graph viewer",
    "ui.header.sub": "· graph viewer",
    "ui.theme.aria": "Theme",
    "ui.theme.light": "Light",
    "ui.theme.dark": "Dark",
    "ui.theme.auto": "Auto",
    "ui.onboard.1": "Describe the query (AI) or write Query JSON in the right panel",
    "ui.onboard.2": "Run the query (auto in the AI section after creating)",
    'ui.onboard.3': 'Click a node — detail in the right panel; “← Back to query” returns',
    "ui.filter.placeholder": "Filter nodes…",
    "ui.toolbar.hint": "click = detail · double-click = expand neighborhood",
    "ui.view.query.aria": "Query",
    "ui.view.query.h2": "Query",
    "ui.view.query.section.ai": "AI",
    "ui.view.query.label.ai": "Query (natural language)",
    "ui.view.query.placeholder.ai": "e.g. People who work in Brno, and their cities (Enter = run, Shift+Enter = newline)",
    "ui.view.query.title.json": "Ctrl+Enter = run",
    "ui.view.query.auto": "run immediately after creating",
    "ui.view.query.btn.ai": "Create query",
    "ui.view.query.section.json": "Query JSON",
    "ui.view.query.label.json": "Query JSON",
    "ui.view.query.btn.list": "List nodes",
    "ui.view.query.btn.run": "Run",
    "ui.view.query.btn.back": "Previous state",
    "ui.view.query.btn.back.title": "Restores the graph to before the last step",
    "ui.view.query.btn.back.aria": "Restore the previous graph state",
    "ui.view.query.btn.clear": "Clear graph",
    "ui.view.node.aria": "Node",
    "ui.view.node.section": "Node",
    "ui.node.placeholder.title": "Click a node in the graph…",
    "ui.node.placeholder.edges": "No node selected yet",
    "ui.node.btn.expand": "Expand selected connections",
    "ui.node.hint": "Double-click a node = expand its whole neighborhood. Click a connection row = focus the neighbor; double-click a row = add this node and connect it with an edge; the button expands the checked rows (empty selection = none). New nodes are added to the current graph (Previous state restores the previous graph).",
    "ui.node.btn.back": "← Back to query",
    "ui.select.all": "all nodes…",
    "ui.graph.no_value": "(no value)",
    "ui.graph.btn.export": "Copy Mermaid",
    "ui.graph.btn.export.title": "Copies the currently visible graph as Mermaid to the clipboard",
    "ui.graph.btn.export.aria": "Copy the graph as Mermaid",
    "ui.graph.btn.pause": "Pause layout",
    "ui.graph.btn.pause.title": "Pauses the physics simulation and node stabilization",
    "ui.graph.btn.pause.aria": "Pause node stabilization",
    "ui.graph.btn.resume": "Resume",
    "ui.graph.btn.resume.title": "Resumes the physics simulation and node stabilization",
    "ui.graph.btn.resume.aria": "Resume node stabilization",
    "status.physics.paused": "Stabilization paused — nodes are fixed in place.",
    "status.physics.resumed": "Stabilization resumed.",
    "status.export.ok": "OK — Mermaid copied to the clipboard.",
    "status.export.empty": "The graph is empty — nothing to export.",
    "status.export.err": "Copy to clipboard failed: {msg}",
    // status.* — footer (app.js only, state.lastStatus)
    "status.ready": "Ready · Enter in AI / Ctrl+Enter in the editor = run · / = filter nodes",
    "status.ai.empty": "Type a query into the AI chat.",
    "status.ai.busy": "AI is generating the query…",
    "status.run.busy": "Running the query…",
    "status.ok.rows": "OK — {n} rows from result.",
    "status.ok.created": "Query created — see the Query JSON section.",
    "status.err.json": "Query JSON: {msg}",
    "status.err.generic": "Error: {msg}",
    "status.back.empty": "No history.",
    "status.back.busy": "Restoring the previous state…",
    "status.ok.back": "OK — restored.",
    "status.ok.cleared": "Graph cleared.",
    "status.list.busy": "Loading the node list…",
    "status.ok.rows_list": "OK — {n} rows (node list).",
    "status.expand.none": "No connections selected — check at least one.",
    "status.expand.busy_btn": "Expanding the node…",
    "status.ok.rows_expand_btn": "OK — expanded, +{n} rows.",
    "status.expand.busy_node": "Expanding the node's neighborhood…",
    "status.ok.rows_expand_node": "OK — neighborhood expanded, +{n} rows.",
    "status.err.expand_busy": "An expansion is already running…",
    "status.err.no_edges": "This node type has no edges in the schema.",
    "status.ok.expanded": "This node's neighborhood is already expanded.",
    "status.err.expand_failed": "Expansion failed: {msg}",
    "status.err.detail": "Detail: {msg}",
    "status.err.labels": "Warning: {msg}",
    "status.neighbor.missing": "Neighbor is not in the graph — double-click adds and connects it.",
    "status.node.added": "Node {name} added to the graph.",
    "status.node.connected": "Node {name} is in the graph — edge added.",
    "status.node.exists": "Node {name} is already in the graph.",
    "ui.sub.prev.aria": "Previous subgraph",
    "ui.sub.next.aria": "Next subgraph",
    "ui.sub.select.aria": "Subgraphs",
    "ui.sub.all": "All ({n}) subgraphs",
    "ui.sub.item": "{i}. {sig}",
    "status.sub.all": "OK — {n} subgraphs (showing all).",
    "status.sub.switch": "Subgraph {i}/{n}.",
    "graph.counts.sub": "{nodes} nodes, {edges} edges (subgraph)",
    // detail.* / graph.* — dynamic
    "detail.edges.live": "Direct connections ({n})",
    "detail.edges.graph": "Connections (from graph) ({n})",
    "graph.counts": "{nodes} nodes, {edges} edges",
    "graph.counts.filter": "{visible}/{total} nodes (filter)",
  },
};

function getLang() {
  const l = localStorage.getItem("granitedb.lang");
  return l === "cs" || l === "en" ? l : "en"; // default EN
}

// t(key, params) — fallback = the key (visible QA bug, never "undefined").
function t(key, params) {
  let s = I18N[lang][key];
  if (s === undefined) s = key;
  if (params) {
    s = s.replace(/\{(\w+)\}/g, (m, name) =>
      params[name] !== undefined ? String(params[name]) : m);
  }
  return s;
}

function applyI18n() {
  document.querySelectorAll("[data-i18n]").forEach((el) => {
    el.textContent = t(el.dataset.i18n);
  });
  document.querySelectorAll("[data-i18n-placeholder]").forEach((el) => {
    el.placeholder = t(el.dataset.i18nPlaceholder);
  });
  document.querySelectorAll("[data-i18n-title]").forEach((el) => {
    el.title = t(el.dataset.i18nTitle);
  });
  document.querySelectorAll("[data-i18n-aria]").forEach((el) => {
    el.setAttribute("aria-label", t(el.dataset.i18nAria));
  });
}

// Defined list of dynamic texts to re-render on language switch (spec §1.4).
function renderDynamic() {
  updateCounts();
  renderDetail(state.selectedNode);
  if (state.network) renderGraph(); // node tooltips
  const s = state.lastStatus;
  if (s) setStatus(s.key, s.params, s.kind);
  const sel = $("label-select");
  if (sel && sel.options.length > 0) sel.options[0].textContent = t("ui.select.all");
  updateThemeToggle();
}

function setLang(l) {
  if (l !== "cs" && l !== "en") return;
  lang = l;
  localStorage.setItem("granitedb.lang", l);
  document.documentElement.lang = l;
  document.title = t("ui.title");
  applyI18n();
  renderDynamic();
  document.querySelectorAll(".lang-btn").forEach((btn) => {
    btn.setAttribute("aria-pressed", String(btn.dataset.lang === l));
  });
}

// ---------------------------------------------------------------------------
// Theme (light | dark | auto) — "auto" follows the OS (prefers-color-scheme).
// The choice is persisted to localStorage ("granite.theme", default "auto")
// and applied as data-theme on <html>; switching also re-renders the graph,
// because the node/edge label colors live in app.js (contrast on a dark surface).
// ---------------------------------------------------------------------------

const THEMES = ["light", "dark", "auto"]; // cycle order of the toggle L→D→A
let theme = (function getInitialTheme() {
  const v = localStorage.getItem("granite.theme");
  return THEMES.includes(v) ? v : "auto"; // default AUTO
})();

function isSystemDark() {
  return typeof window !== "undefined" &&
    typeof window.matchMedia === "function" &&
    window.matchMedia("(prefers-color-scheme: dark)").matches;
}

// Is the dark palette active (explicit DARK, or AUTO + a dark OS)?
function isDarkActive() {
  if (theme === "dark") return true;
  if (theme === "light") return false;
  return isSystemDark();
}

function themeName() {
  return theme === "dark" ? t("ui.theme.dark")
    : theme === "light" ? t("ui.theme.light")
    : t("ui.theme.auto");
}

function updateThemeToggle() {
  const btn = $("theme-toggle");
  if (!btn) return;
  const name = themeName();
  btn.dataset.theme = theme; // CSS-only icon: light ☀ / dark ☾ / auto ◐
  btn.textContent = name;
  btn.setAttribute("title", name);
  btn.setAttribute("aria-label", t("ui.theme.aria") + " — " + name);
}

function applyTheme(value) {
  theme = THEMES.includes(value) ? value : "auto";
  try {
    localStorage.setItem("granite.theme", theme);
  } catch (err) { /* e.g. private mode — theme only for this session */ }
  const root = document.documentElement;
  if (root && root.dataset) root.dataset.theme = theme; // light | dark | auto
  updateThemeToggle();
  if (state.network) renderGraph(); // node/edge label colors
}

function initTheme() {
  applyTheme(theme);
  if (typeof window !== "undefined" && typeof window.matchMedia === "function") {
    const mq = window.matchMedia("(prefers-color-scheme: dark)");
    const onOsChange = () => { if (theme === "auto") applyTheme("auto"); };
    if (typeof mq.addEventListener === "function") mq.addEventListener("change", onOsChange);
    else if (typeof mq.addListener === "function") mq.addListener(onOsChange); // older Safari
  }
}

// ---------------------------------------------------------------------------
// Small helpers
// ---------------------------------------------------------------------------

function nodeKey(label, value) {
  return label + "::" + JSON.stringify(value);
}

function fmtValue(v) {
  if (v === undefined || v === null) return "";
  if (typeof v === "string") return v;
  return JSON.stringify(v);
}

const PALETTE = [
  "#e6194b", "#3cb44b", "#4363d8", "#f58231", "#911eb4", "#0ea5e9",
  "#f032e6", "#65a30d", "#d946ef", "#0d9488", "#b45309", "#475569",
];

function colorFor(label) {
  let h = 0;
  for (const c of String(label)) h = (h * 31 + c.charCodeAt(0)) >>> 0;
  return PALETTE[h % PALETTE.length];
}

// setStatus(key, params, kind) — params are optional; the last status is
// stored in state.lastStatus so setLang() can re-render it in the new language.
function setStatus(key, params, kind) {
  const el = $("status");
  el.textContent = t(key, params);
  el.className = kind || "";
  state.lastStatus = { key: key, params: params || {}, kind: kind || "" };
}

function setBusy(btn, on) {
  btn.disabled = on;
  btn.classList.toggle("busy", on);
}

function nodeRef(label, value, bind) {
  const n = { label: label, bind: bind };
  if (value !== undefined) n.value = value;
  return n;
}

// ---------------------------------------------------------------------------
// Backend
// ---------------------------------------------------------------------------

async function aiQuery(message) {
  const res = await fetch("/ai", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ message: message }),
  });
  if (!res.ok) throw new Error("AI: " + res.status + " " + (await res.text()));
  return res.json();
}

async function prepareQuery(queryObj) {
  const res = await fetch("/query", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(queryObj),
  });
  if (!res.ok) throw new Error("Query: " + res.status + " " + (await res.text()));
  return res.json(); // {cursor, pattern, schema}
}

async function collectRows(cursor) {
  const rows = [];
  for (;;) {
    const res = await fetch("/query/" + cursor + "?limit=1000");
    if (!res.ok) throw new Error("Rows: " + res.status + " " + (await res.text()));
    const page = await res.json();
    if (Array.isArray(page.rows)) rows.push(...page.rows);
    if (page.end) break;
  }
  return rows;
}

async function getLabels() {
  const res = await fetch("/labels");
  if (!res.ok) throw new Error("Labels: " + res.status);
  return res.json();
}

// ---------------------------------------------------------------------------
// Graph ingestion
// ---------------------------------------------------------------------------

function addNode(label, value) {
  const key = nodeKey(label, value);
  if (!state.nodes.has(key)) {
    state.nodes.set(key, { key: key, label: label, value: value, degree: 0 });
  }
  return state.nodes.get(key);
}

// Subgraph signature: up to 3 nodes (degree ↓, then key ↑) as "label/value — …".
function subgraphSignature(nodeKeys) {
  const nodes = [...nodeKeys]
    .map((k) => state.nodes.get(k))
    .filter(Boolean)
    .sort((a, b) => b.degree - a.degree || (a.key < b.key ? -1 : a.key > b.key ? 1 : 0))
    .slice(0, 3);
  return nodes.map((n) => fmtValue(n.value) || n.label).join(" — ");
}

function ingestRows(rows) {
  // Collect edges per batch: multiplicity within this batch determines
  // `count`; on re-ingestion (expansion) we take the max instead of adding,
  // so re-running the same query never inflates the "×N" label.
  const batch = new Map(); // key -> {fromKey, toKey, label, mult}
  const edgeList = (b) =>
    b.type === "edge" && b.from && b.to
      ? [{ from: b.from, to: b.to, label: b.label }]
      : b.type === "path"
        ? (b.edges || []).filter((e) => e && e.from && e.to)
        : [];
  for (const row of rows) {
    const rowNodes = new Set(); // keys of the nodes this row added
    const rowEdges = new Set(); // keys of the edges this row created
    for (const b of Object.values(row)) {
      if (!b || typeof b !== "object") continue;
      if (b.type === "node") {
        const n = addNode(b.label, b.value);
        rowNodes.add(n.key);
        continue;
      }
      // type "lit" — scalar, nothing to render
      for (const e of edgeList(b)) {
        // endpoints (edge and path) must exist as nodes — otherwise vis-network
        // sees dangling edges; keys are counted the same for both types.
        rowNodes.add(addNode(e.from.label, e.from.value).key);
        rowNodes.add(addNode(e.to.label, e.to.value).key);
        const fromKey = nodeKey(e.from.label, e.from.value);
        const toKey = nodeKey(e.to.label, e.to.value);
        const key = fromKey + "|" + e.label + "|" + toKey;
        rowNodes.add(fromKey);
        rowNodes.add(toKey);
        rowEdges.add(key);
        const cur = batch.get(key);
        if (cur) cur.mult += 1;
        else batch.set(key, { fromKey: fromKey, toKey: toKey, label: e.label, mult: 1 });
      }
    }
    if (rowNodes.size > 0) {
      state.subgraphs.push({
        nodeKeys: rowNodes,
        edgeKeys: rowEdges,
        signature: subgraphSignature(rowNodes),
      });
      // Expansion into the open subgraph: merge the keys into the active entry.
      if (state.activeSub !== null) {
        const sg = state.subgraphs[state.activeSub];
        if (sg) {
          for (const k of rowNodes) sg.nodeKeys.add(k);
          for (const k of rowEdges) sg.edgeKeys.add(k);
        }
      }
    }
  }
  for (const [key, b] of batch) {
    const prev = state.edges.get(key);
    state.edges.set(key, {
      key: key,
      fromKey: b.fromKey,
      toKey: b.toKey,
      label: b.label,
      count: Math.max(prev ? prev.count : 0, b.mult),
    });
  }

  for (const n of state.nodes.values()) n.degree = 0;
  for (const e of state.edges.values()) {
    const f = state.nodes.get(e.fromKey);
    const t = state.nodes.get(e.toKey);
    if (f) f.degree++;
    if (t) t.degree++;
  }
}

function clearGraph() {
  state.nodes.clear();
  state.edges.clear();
  state.expanded.clear();
  state.selectedNode = null;
  state.subgraphs = [];
  state.activeSub = null;
  if (state.physicsPaused) {
    if (state.network) state.network.startSimulation();
    state.physicsPaused = false;
    updatePhysicsBtn(); // label back to "Pause layout"
  }
  if (state.nodesDS) state.nodesDS.clear();
  if (state.edgesDS) state.edgesDS.clear();
  $("empty-msg").style.display = "flex";
  renderLegend();
  updateCounts();
  renderSubnav();
  renderDetail(null);
}

// ---------------------------------------------------------------------------
// Rendering
// ---------------------------------------------------------------------------

function renderGraph() {
  const dark = isDarkActive();
  let nodeData = [...state.nodes.values()].map((n) => {
    const color = colorFor(n.label);
    return {
      id: n.key,
      label: fmtValue(n.value) || n.label,
      title: n.label + "\n" + (n.value !== undefined ? fmtValue(n.value) : t("ui.graph.no_value")),
      shape: "dot",
      size: 11 + Math.min(n.degree, 10) * 2,
      color: {
        background: color,
        border: color,
        highlight: { background: color, border: dark ? "#e2e8f0" : "#0f172a" },
        hover: { background: color, border: dark ? "#cbd5e1" : "#334155" },
      },
      font: { size: 13, color: dark ? "#e8edf4" : "#1e293b" },
    };
  });

  let edgeData = [...state.edges.values()].map((e) => ({
    id: e.key,
    from: e.fromKey,
    to: e.toKey,
    label: e.label + (e.count > 1 ? " ×" + e.count : ""),
    arrows: "to",
    color: { color: "#94a3b8", highlight: dark ? "#60a5fa" : "#2563eb", hover: dark ? "#aebdd3" : "#64748b" },
    font: { size: 10.5, color: dark ? "#aebdd3" : "#64748b", multi: false, strokeWidth: 0 },
    smooth: { enabled: true, type: "dynamic", roundness: 0.35 },
  }));

  // Active subgraph: render only its nodes/edges (index null = "All").
  const activeSG = state.activeSub !== null ? state.subgraphs[state.activeSub] : null;
  if (activeSG) {
    nodeData = nodeData.filter((n) => activeSG.nodeKeys.has(n.id));
    edgeData = edgeData.filter((e) => activeSG.edgeKeys.has(e.id));
  }

  if (!state.network) {
    state.nodesDS = new vis.DataSet(nodeData);
    state.edgesDS = new vis.DataSet(edgeData);
    state.network = new vis.Network(
      $("graph"),
      { nodes: state.nodesDS, edges: state.edgesDS },
      {
        // Physics taken verbatim from neo4j_view_neovis (graphview.js).
        physics: {
          barnesHut: {
            damping: 1,
            avoidOverlap: 1,
            centralGravity: 0.0,
            gravitationalConstant: -10000,
            springLength: 100,
          },
          repulsion: {
            centralGravity: 0.0,
          },
          enabled: true,
          stabilization: {
            iterations: 1000,
          },
        },
        interaction: { hover: true, zoomView: true, dragView: true, tooltipDelay: 150 },
        nodes: { borderWidth: 1.5 },
        edges: { width: 1.4 },
      }
    );

    state.network.on("click", (params) => {
      if (!params.nodes || params.nodes.length === 0) return;
      const node = state.nodes.get(String(params.nodes[0]));
      if (!node) return;
      // Single click (also right-click) → node view.
      state.selectedNode = node;
      switchView("node");
      renderDetail(node);
    });

    state.network.on("doubleClick", (params) => {
      if (!params.nodes || params.nodes.length === 0) return;
      const node = state.nodes.get(String(params.nodes[0]));
      if (node) expandNode(node);
    });

    // vis-network always resumes the simulation after a node drag (it emits
    // "startSimulation" on drop), so re-sync the pause flag and button when a
    // node — not the view — was dragged; a view pan leaves physics untouched.
    state.network.on("dragEnd", (params) => {
      if (state.physicsPaused && params.nodes && params.nodes.length > 0) {
        state.physicsPaused = false;
        updatePhysicsBtn();
        setStatus("status.physics.resumed", null, "ok");
      }
    });
  } else {
    state.nodesDS.clear();
    state.nodesDS.add(nodeData);
    state.edgesDS.clear();
    state.edgesDS.add(edgeData);
    // vis-network restarts the simulation on every dataset update (DataSet
    // add/update → "_dataUpdated" → "startSimulation"), so if the user had
    // the layout paused, re-sync the flag (the button is updated below in
    // updatePhysicsBtn()).
    if (state.physicsPaused) {
      state.physicsPaused = false;
      setStatus("status.physics.resumed", null, "ok");
    }
  }

  $("empty-msg").style.display = "none";
  renderLegend();
  updateCounts();
  applyFilter();
  state.network.fit({ animation: false });
  renderSubnav();
  updatePhysicsBtn();
}

// Pause/resume node stabilization — vis-network physics:
// stopSimulation() fixes the positions, startSimulation() resumes the simulation.
function updatePhysicsBtn() {
  const btn = $("btn-physics");
  const base = state.physicsPaused ? "ui.graph.btn.resume" : "ui.graph.btn.pause";
  btn.disabled = !state.network;
  btn.dataset.i18n = base;
  btn.dataset.i18nTitle = base + ".title";
  btn.dataset.i18nAria = base + ".aria";
  btn.textContent = (state.physicsPaused ? "▶ " : "⏸ ") + t(base);
  btn.title = t(base + ".title");
  btn.setAttribute("aria-label", t(base + ".aria"));
  btn.setAttribute("aria-pressed", String(state.physicsPaused));
}

function togglePhysics() {
  if (!state.network) return;
  state.physicsPaused = !state.physicsPaused;
  if (state.physicsPaused) state.network.stopSimulation();
  else state.network.startSimulation();
  updatePhysicsBtn();
  setStatus(state.physicsPaused ? "status.physics.paused" : "status.physics.resumed", null, "ok");
}

function renderLegend() {
  const byLabel = {};
  for (const n of state.nodes.values()) {
    byLabel[n.label] = (byLabel[n.label] || 0) + 1;
  }
  const el = $("legend");
  el.innerHTML = "";
  for (const [label, count] of Object.entries(byLabel).sort((a, b) => (a[0] < b[0] ? -1 : 1))) {
    const chip = document.createElement("span");
    chip.className = "chip";
    chip.innerHTML =
      '<span class="swatch" style="background:' + colorFor(label) + '"></span>' +
      label + " <b>" + count + "</b>";
    el.appendChild(chip);
  }
}

function updateCounts() {
  const sg = state.activeSub !== null ? state.subgraphs[state.activeSub] : null;
  const f = state.filter.trim().toLowerCase();
  if (f) {
    let visible = 0;
    const total = sg ? sg.nodeKeys.size : state.nodes.size;
    for (const n of state.nodes.values()) {
      if ((sg ? sg.nodeKeys.has(n.key) : true) &&
          (n.label + " " + fmtValue(n.value)).toLowerCase().includes(f)) visible++;
    }
    $("counts").textContent = t("graph.counts.filter", { visible: visible, total: total });
    return;
  }
  if (sg) {
    $("counts").textContent = t("graph.counts.sub", { nodes: sg.nodeKeys.size, edges: sg.edgeKeys.size });
    return;
  }
  $("counts").textContent = t("graph.counts", { nodes: state.nodes.size, edges: state.edges.size });
}

function applyFilter() {
  if (!state.network) return;
  const f = state.filter.trim().toLowerCase();
  const sg = state.activeSub !== null ? state.subgraphs[state.activeSub] : null;
  const visibleNodes = new Set();
  for (const key of sg ? sg.nodeKeys : state.nodes.keys()) {
    const n = state.nodes.get(key);
    if (!n) continue;
    const hay = (n.label + " " + fmtValue(n.value)).toLowerCase();
    if (!f || hay.includes(f)) visibleNodes.add(n.key);
  }
  // vis-network has no Network#show()/hide() in any version — visibility is
  // the `hidden` property on nodes/edges, applied via DataSet update.
  state.nodesDS.update(
    [...state.nodes.keys()].map((k) => ({ id: k, hidden: !visibleNodes.has(k) }))
  );
  state.edgesDS.update(
    [...state.edges.values()].map((e) => ({
      id: e.key,
      hidden: !(visibleNodes.has(e.fromKey) && visibleNodes.has(e.toKey)),
    }))
  );
}

// ---------------------------------------------------------------------------
// Mermaid export — text = EXACTLY what is currently visible: same sources and
// same activeSub filtering (subgraphs[i].nodeKeys/edgeKeys) as renderGraph.
// ---------------------------------------------------------------------------

function toMermaid() {
  const sg = state.activeSub !== null ? state.subgraphs[state.activeSub] : null;
  const nodes = [...state.nodes.values()].filter((n) => (sg ? sg.nodeKeys.has(n.key) : true));
  const edges = [...state.edges.values()].filter((e) => (sg ? sg.edgeKeys.has(e.key) : true));
  const esc = (s) => String(s).replace(/"/g, "'").replace(/\|/g, "/");
  const lines = ["graph TD"];
  const idOf = new Map();
  for (const [i, n] of nodes.entries()) {
    const id = "n" + i;
    idOf.set(n.key, id);
    const text = n.value !== undefined ? esc(n.label) + ": " + esc(fmtValue(n.value)) : esc(n.label);
    lines.push("  " + id + '["' + text + '"]');
  }
  for (const e of edges) {
    const from = idOf.get(e.fromKey);
    const to = idOf.get(e.toKey);
    if (!from || !to) continue; // endpoint not in the view (cannot happen)
    const label = esc(e.label + (e.count > 1 ? " ×" + e.count : ""));
    lines.push("  " + from + " -->|" + label + "| " + to);
  }
  return lines.join("\n");
}

// Clipboard — navigator.clipboard.writeText first, fallback execCommand('copy').
async function copyText(text) {
  if (typeof navigator !== "undefined" && navigator.clipboard &&
      typeof navigator.clipboard.writeText === "function") {
    await navigator.clipboard.writeText(text);
    return;
  }
  const ta = document.createElement("textarea");
  ta.value = text;
  ta.style.position = "fixed";
  ta.style.left = "-9999px";
  document.body.appendChild(ta);
  try {
    ta.select();
    if (!document.execCommand("copy")) throw new Error("execCommand('copy') failed");
  } finally {
    document.body.removeChild(ta);
  }
}

// ---------------------------------------------------------------------------
// Subgraphs (1 result row = 1 subgraph; null = "All")
// ---------------------------------------------------------------------------

function renderSubnav() {
  const el = $("subnav"), sel = $("subgraph-select");
  const n = state.subgraphs.length;
  el.hidden = n <= 1;
  if (n <= 1) return;
  sel.innerHTML = "";
  const opt0 = document.createElement("option");
  opt0.value = "0";
  opt0.textContent = t("ui.sub.all", { n: n });
  sel.appendChild(opt0);
  state.subgraphs.forEach((sg, i) => {
    const o = document.createElement("option");
    o.value = String(i + 1);
    o.textContent = t("ui.sub.item", { i: i + 1, sig: sg.signature });
    sel.appendChild(o);
  });
  sel.value = state.activeSub === null ? "0" : String(state.activeSub + 1);
}

function applySubgraph(v) {
  const n = state.subgraphs.length;
  if (n <= 1) return;
  state.activeSub = (v === 0 || v === "0") ? null : (v - 1);
  const sg = state.activeSub !== null ? state.subgraphs[state.activeSub] : null;
  if (sg && state.selectedNode && !sg.nodeKeys.has(state.selectedNode.key)) {
    state.selectedNode = null;
    renderDetail(null);
  }
  renderGraph();
  if (state.activeSub === null) setStatus("status.sub.all", { n: n }, "ok");
  else setStatus("status.sub.switch", { i: state.activeSub + 1, n: n }, "ok");
}

// Cycle through positions 0 = "All", 1..n = individual subgraphs (wrap both ways).
function subStep(delta) {
  const n = state.subgraphs.length;
  if (n <= 1) return;
  const cur = state.activeSub === null ? 0 : state.activeSub + 1;
  const next = (cur + delta + (n + 1)) % (n + 1);
  applySubgraph(next);
}

// ---------------------------------------------------------------------------
// Detail panel + expansion
// ---------------------------------------------------------------------------

function incidentEdges(node) {
  const key = nodeKey(node.label, node.value);
  const out = [];
  for (const e of state.edges.values()) {
    if (e.fromKey === key) {
      const other = state.nodes.get(e.toKey);
      out.push({ dir: "out", edgeLabel: e.label, otherLabel: other ? other.label : "?", otherValue: other ? other.value : undefined, count: e.count });
    } else if (e.toKey === key) {
      const other = state.nodes.get(e.fromKey);
      out.push({ dir: "in", edgeLabel: e.label, otherLabel: other ? other.label : "?", otherValue: other ? other.value : undefined, count: e.count });
    }
  }
  return out.sort((a, b) => (a.edgeLabel < b.edgeLabel ? -1 : 1));
}

function focusNeighbor(row) {
  const key = nodeKey(row.otherLabel, row.otherValue);
  if (state.nodes.has(key) && state.network) {
    state.network.selectNodes([key]);
    state.network.focus(key, { scale: 1.1, animation: { duration: 300 } });
  } else {
    setStatus("status.neighbor.missing", null, "");
  }
}

// Double-click on a connection row = add the node + connect it with an edge to the source (the detail panel node).
// Neighborhood expansion: double-click on a node, or checkboxes + the button.
function addNeighbor(row, source) {
  const key = nodeKey(row.otherLabel, row.otherValue);
  const isNew = !state.nodes.has(key);
  const n = addNode(row.otherLabel, row.otherValue);

  // Edge between the source and the new/existing node
  let edgeAdded = false;
  if (source) {
    const sKey = nodeKey(source.label, source.value);
    const fromKey = row.dir === "out" ? sKey : n.key;
    const toKey = row.dir === "out" ? n.key : sKey;
    const ekey = fromKey + "|" + row.edgeLabel + "|" + toKey;
    if (!state.edges.has(ekey)) {
      state.edges.set(ekey, { key: ekey, fromKey, toKey, label: row.edgeLabel, count: 1 });
      edgeAdded = true;
      const src = state.nodes.get(sKey);
      if (src) src.degree++;
      n.degree++;
    }
    // Subgraph: nodes + edge
    if (isNew || edgeAdded) {
      state.subgraphs.push({
        nodeKeys: new Set([sKey, n.key]),
        edgeKeys: edgeAdded ? new Set([ekey]) : new Set(),
        signature: subgraphSignature(new Set([sKey, n.key])),
      });
      if (state.activeSub !== null) {
        const sg = state.subgraphs[state.activeSub];
        if (sg) {
          sg.nodeKeys.add(sKey);
          sg.nodeKeys.add(n.key);
          if (edgeAdded) sg.edgeKeys.add(ekey);
        }
      }
    }
  } else if (isNew) {
    // Without a source — just the node
    state.subgraphs.push({
      nodeKeys: new Set([n.key]),
      edgeKeys: new Set(),
      signature: subgraphSignature(new Set([n.key])),
    });
    if (state.activeSub !== null) {
      const sg = state.subgraphs[state.activeSub];
      if (sg) sg.nodeKeys.add(n.key);
    }
  }

  if (isNew || edgeAdded) renderGraph();

  if (state.network) {
    state.network.selectNodes([n.key]);
    state.network.focus(n.key, { scale: 1.1, animation: { duration: 300 } });
  }
  const statusKey = isNew ? "status.node.added" : (edgeAdded ? "status.node.connected" : "status.node.exists");
  setStatus(statusKey, { name: fmtValue(n.value) || n.label }, "ok");
}

function renderDetailRows(node, listEl, conns, live) {
  listEl.innerHTML = "";
  for (const row of conns) {
    const div = document.createElement("div");
    div.className = "edge-row";

    const cb = document.createElement("input");
    cb.type = "checkbox";
    cb.checked = true;
    cb.dataset.dir = row.dir;
    cb.dataset.edge = row.edgeLabel;
    cb.dataset.other = row.otherLabel;
    cb.addEventListener("click", (e) => e.stopPropagation());
    div.appendChild(cb);

    const dir = document.createElement("span");
    dir.className = "dir";
    dir.textContent = row.dir === "out" ? "→" : "←";
    div.appendChild(dir);

    const el = document.createElement("span");
    el.className = "elabel";
    el.textContent = row.edgeLabel;
    div.appendChild(el);

    const other = document.createElement("span");
    other.className = "other";
    other.textContent = row.otherLabel + (row.otherValue !== undefined ? ": " + fmtValue(row.otherValue) : "");
    div.appendChild(other);

    if (row.count > 1) {
      const count = document.createElement("span");
      count.className = "count";
      count.textContent = "×" + row.count;
      div.appendChild(count);
    }

    // Click (not the checkbox) → focus the neighbor in the graph, like neovis.
    div.addEventListener("click", () => focusNeighbor(row));
    // Double-click → adds this node and connects it with an edge to the source.
    div.addEventListener("dblclick", () => addNeighbor(row, node));
    listEl.appendChild(div);
  }
}

// Query the node's direct connections from the DB (both directions, all edge
// types for its label). Returns [{dir, edgeLabel, otherLabel, otherValue}].
async function fetchConnections(node) {
  const rows = neighborRows(node);
  const out = [];
  for (const row of rows) {
    const prep = await prepareQuery(expandPart(node, row));
    const rws = await collectRows(prep.cursor);
    for (const r of rws) {
      const b = r.b;
      if (b && b.type === "node") {
        out.push({ dir: row.dir, edgeLabel: row.edgeLabel, otherLabel: b.label, otherValue: b.value });
      }
    }
  }
  const seen = new Set();
  const res = [];
  for (const c of out) {
    const k = c.dir + "|" + c.edgeLabel + "|" + JSON.stringify(c.otherValue);
    if (seen.has(k)) continue;
    seen.add(k);
    res.push(c);
  }
  return res.sort((a, b) =>
    a.edgeLabel < b.edgeLabel ? -1 : a.edgeLabel > b.edgeLabel ? 1 : a.dir < b.dir ? -1 : 1);
}

function renderDetail(node) {
  const title = $("detail-title");
  const valueEl = $("detail-value");
  const listEl = $("detail-edges");
  const listTitle = $("detail-edges-title");
  const btn = $("btn-expand");

  if (!node) {
    title.textContent = t("ui.node.placeholder.title");
    valueEl.innerHTML = "";
    listEl.innerHTML = "";
    listTitle.textContent = t("ui.node.placeholder.edges");
    btn.disabled = true;
    switchView("query");
    return;
  }

  title.textContent = node.label;
  valueEl.innerHTML = "";
  if (node.value !== undefined) {
    const pre = document.createElement("pre");
    pre.textContent = fmtValue(node.value);
    valueEl.appendChild(pre);
  }

  const show = (conns, live) => {
    listTitle.textContent = t(live ? "detail.edges.live" : "detail.edges.graph", { n: conns.length });
    renderDetailRows(node, listEl, conns, live);
    btn.disabled = conns.length === 0;
  };

  // Immediate list from the graph; replaced by the live DB query below
  // (like neovis' Node detail — connections come from the database).
  show(incidentEdges(node), false);
  fetchConnections(node)
    .then((conns) => { if (state.selectedNode === node) show(conns, true); })
    .catch((err) => setStatus("status.err.detail", { msg: err.message }, "err"));
}

// Build the expansion queries: one match per selected (direction, edge label,
// other node label) combination, all pinning the node. (A single union cannot
// cover several different labels for one variable — see runParts.)

// Edge orientation — must stay in sync with prompts/schema.md
// (`GET /labels` returns edge names without direction).
const EDGE_ENDPOINTS = {
  name: { from: "Person", to: "Name" },
  surname: { from: "Person", to: "Surname" },
  friends: { from: "Person", to: "Person" },
  lives_in: { from: "Person", to: "City" },
  works_as: { from: "Person", to: "Job" },
  works_at: { from: "Person", to: "Company" },
  located_in: { from: "Company", to: "City" },
  has_skill: { from: "Person", to: "Skill" },
  born_in: { from: "Person", to: "BirthYear" },
};

function expandPart(node, row) {
  const a = nodeRef(node.label, node.value, "a");
  const b = nodeRef(row.otherLabel, undefined, "b");
  const edge = row.dir === "out"
    ? { from: nodeRef(node.label, node.value, "a"), label: row.edgeLabel, to: b }
    : { from: b, label: row.edgeLabel, to: nodeRef(node.label, node.value, "a") };
  return {
    type: "match",
    pattern: [{ type: "pattern", nodes: [a, b], edges: [edge] }],
  };
}

function buildExpandParts(node, selection) {
  const seen = new Set();
  const parts = [];
  for (const row of selection) {
    const sig = row.dir + "|" + row.edgeLabel + "|" + row.otherLabel;
    if (seen.has(sig)) continue;
    seen.add(sig);
    parts.push(expandPart(node, row));
  }
  return parts;
}

// (dir, edgeLabel, otherLabel) combos to query for a node's direct
// connections: what is already visible in the graph + everything from the
// schema (EDGE_ENDPOINTS) that touches the node's label.
function neighborRows(node) {
  const nk = nodeKey(node.label, node.value);
  const rowMap = new Map(); // sig -> {dir, edgeLabel, otherLabel}
  const addRow = (row) => {
    const sig = row.dir + "|" + row.edgeLabel + "|" + row.otherLabel;
    if (!rowMap.has(sig)) rowMap.set(sig, row);
  };

  for (const e of state.edges.values()) {
    let dir, otherKey;
    if (e.fromKey === nk) { dir = "out"; otherKey = e.toKey; }
    else if (e.toKey === nk) { dir = "in"; otherKey = e.fromKey; }
    else continue;
    const other = state.nodes.get(otherKey);
    if (!other) continue;
    addRow({ dir: dir, edgeLabel: e.label, otherLabel: other.label });
  }

  for (const [edgeLabel, ep] of Object.entries(EDGE_ENDPOINTS)) {
    if (ep.from === node.label) addRow({ dir: "out", edgeLabel: edgeLabel, otherLabel: ep.to });
    if (ep.to === node.label) addRow({ dir: "in", edgeLabel: edgeLabel, otherLabel: ep.from });
  }

  return [...rowMap.values()];
}

// Double-click behaviour: expand the node's immediate neighborhood — every
// incident edge type (both directions) that has not been expanded yet.
async function expandNode(node) {
  if (state.busy) return setStatus("status.err.expand_busy", null, "err");
  const nk = nodeKey(node.label, node.value);

  const rows = neighborRows(node);
  if (rows.length === 0) {
    return setStatus("status.err.no_edges", null, "err");
  }

  const done = state.expanded.get(nk) || new Set();
  const todo = [];
  for (const row of rows) {
    const sig = row.dir + "|" + row.edgeLabel + "|" + row.otherLabel;
    if (!done.has(sig)) todo.push({ sig: sig, part: expandPart(node, row) });
  }

  if (todo.length === 0) {
    return setStatus("status.ok.expanded", null, "");
  }

  state.busy = true;
  setBusy($("btn-expand"), true);
  try {
    setStatus("status.expand.busy_node", null, "busy");
    const n = await runParts(todo.map((t) => t.part), false);
    for (const t of todo) done.add(t.sig);
    state.expanded.set(nk, done);
    setStatus("status.ok.rows_expand_node", { n: n }, "ok");
  } catch (err) {
    setStatus("status.err.expand_failed", { msg: err.message }, "err");
  } finally {
    state.busy = false;
    setBusy($("btn-expand"), false);
  }
}

// ---------------------------------------------------------------------------
// Run / history
// ---------------------------------------------------------------------------

// Note: a `union` requires both sides to expose the *identical* variable
// schema (same names, same labels), so "list all labels" and "expand to many
// edge types" are executed as several single queries merged client-side.

function cloneQuery(x) {
  return x === null ? null : JSON.parse(JSON.stringify(x));
}

// Row bindings only exist for *bound* variables. If the AI omits an edge
// bind, the edge disappears from the result rows — add one per edge so the
// graph stays connected. (Skipped for union-like ops: both sides must keep
// identical variable names.)
const SET_OPS = new Set(["union", "intersect", "diff", "join", "left_join", "anti_join"]);

function hasSetOp(q) {
  if (!q || typeof q !== "object") return false;
  if (Array.isArray(q)) return q.some(hasSetOp);
  if (SET_OPS.has(q.type)) return true;
  return Object.values(q).some(hasSetOp);
}

function ensureEdgeBindings(q, counter) {
  if (!q || typeof q !== "object") return q;
  if (Array.isArray(q)) {
    return q.map((x) => ensureEdgeBindings(x, counter));
  }
  const out = {};
  for (const [k, v] of Object.entries(q)) {
    if (k === "edges" && Array.isArray(v)) {
      out[k] = v.map((e) => {
        if (e && typeof e === "object" && !e.bind && (e.from || e.to || e.label)) {
          counter.n += 1;
          return Object.assign({}, e, { bind: "e" + counter.n });
        }
        return e;
      });
    } else {
      out[k] = ensureEdgeBindings(v, counter);
    }
  }
  return out;
}

async function executeAndIngest(queryObj) {
  let q = queryObj;
  if (!hasSetOp(q)) {
    q = ensureEdgeBindings(q, { n: 0 });
  }
  const prep = await prepareQuery(q);
  const rows = await collectRows(prep.cursor);
  ingestRows(rows);
  return rows.length;
}

async function runParts(parts, reset) {
  if (reset) clearGraph();
  state.history.push(state.lastRun ? cloneQuery(state.lastRun) : null);
  let total = 0;
  for (const q of parts) {
    total += await executeAndIngest(q);
  }
  state.lastRun = cloneQuery(parts);
  $("query-json").value = JSON.stringify(parts.length === 1 ? parts[0] : parts, null, 2);
  renderGraph();
  return total;
}

// ---------------------------------------------------------------------------
// Views
// ---------------------------------------------------------------------------

function switchView(view) {          // 'query' | 'node'
  $("view-query").hidden = view !== "query";
  $("view-node").hidden = view !== "node";
}

// ---------------------------------------------------------------------------
// Wiring
// ---------------------------------------------------------------------------

$("filter").addEventListener("input", (e) => {
  state.filter = e.target.value.trim();
  applyFilter();
});

// Subgraph navigation: selection from the list + previous/next buttons.
$("subgraph-select").addEventListener("change", (e) => applySubgraph(Number(e.target.value)));
$("sub-prev").addEventListener("click", () => subStep(-1));
$("sub-next").addEventListener("click", () => subStep(1));

// Language switcher CS|EN (toggle buttons, aria-pressed).
document.querySelectorAll(".lang-btn").forEach((btn) => {
  btn.addEventListener("click", () => setLang(btn.dataset.lang));
});

// Theme switcher LIGHT → DARK → AUTO (cycle; choice stored in localStorage).
$("theme-toggle").addEventListener("click", () => {
  applyTheme(THEMES[(THEMES.indexOf(theme) + 1) % THEMES.length]);
});

// Enter runs the AI query (Shift+Enter = newline); Ctrl+Enter in the AI or the Query JSON editor runs the active editor.
$("ai-message").addEventListener("keydown", (e) => {
  if (e.key === "Enter" && !e.shiftKey) { e.preventDefault(); $("btn-ai").click(); }
});
$("query-json").addEventListener("keydown", (e) => {
  if (e.ctrlKey && e.key === "Enter") { e.preventDefault(); $("btn-run").click(); }
});

// "/" focuses the node filter (when not typing in a field); Esc clears the filter.
document.addEventListener("keydown", (e) => {
  const el = document.activeElement;
  const inField = el && (el.tagName === "INPUT" || el.tagName === "TEXTAREA" || el.isContentEditable);
  if (e.key === "/" && !inField) {
    e.preventDefault();
    $("filter").focus();
  } else if (e.key === "Escape" && el === $("filter")) {
    $("filter").value = "";
    $("filter").dispatchEvent(new Event("input"));
    $("filter").blur();
  }
});

$("btn-ai").addEventListener("click", async () => {
  const message = $("ai-message").value.trim();
  if (!message) return setStatus("status.ai.empty", null, "err");
  const btn = $("btn-ai");
  setBusy(btn, true);
  try {
    setStatus("status.ai.busy", null, "busy");
    const q = await aiQuery(message);
    $("query-json").value = JSON.stringify(q, null, 2);
    if ($("ai-auto").checked) {
      setStatus("status.run.busy", null, "busy");
      const n = await runParts([q], true);
      setStatus("status.ok.rows", { n: n }, "ok");
    } else {
      setStatus("status.ok.created", null, "ok");
    }
  } catch (err) {
    setStatus("status.err.generic", { msg: err.message }, "err");
  } finally {
    setBusy(btn, false);
  }
});

$("btn-run").addEventListener("click", async () => {
  let q;
  try {
    q = JSON.parse($("query-json").value);
  } catch (err) {
    return setStatus("status.err.json", { msg: err.message }, "err");
  }
  const btn = $("btn-run");
  setBusy(btn, true);
  try {
    setStatus("status.run.busy", null, "busy");
    const n = await runParts([q], true);
    setStatus("status.ok.rows", { n: n }, "ok");
  } catch (err) {
    setStatus("status.err.generic", { msg: err.message }, "err");
  } finally {
    setBusy(btn, false);
  }
});

$("btn-back").addEventListener("click", async () => {
  if (state.history.length === 0) return setStatus("status.back.empty", null, "err");
  const prev = state.history.pop();
  if (prev === null) {
    clearGraph();
    setStatus("status.ok.cleared", null, "ok");
    return;
  }
  const btn = $("btn-back");
  setBusy(btn, true);
  try {
    setStatus("status.back.busy", null, "busy");
    await runParts(prev, true);
    setStatus("status.ok.back", null, "ok");
  } catch (err) {
    setStatus("status.err.generic", { msg: err.message }, "err");
  } finally {
    setBusy(btn, false);
  }
});

$("btn-clear").addEventListener("click", () => {
  clearGraph();
  setStatus("status.ok.cleared", null, "ok");
});

$("btn-physics").addEventListener("click", togglePhysics);

$("btn-mermaid").addEventListener("click", async () => {
  if (state.nodes.size === 0) return setStatus("status.export.empty", null, "err");
  try {
    await copyText(toMermaid());
    setStatus("status.export.ok", null, "ok");
  } catch (err) {
    setStatus("status.export.err", { msg: err.message }, "err");
  }
});

$("btn-to-query").addEventListener("click", () => {
  state.selectedNode = null;
  renderDetail(null);   // reset node UI + switchView("query")
});

$("btn-list").addEventListener("click", async () => {
  const sel = $("label-select");
  if (!sel.value) return;
  const btn = $("btn-list");
  setBusy(btn, true);
  try {
    setStatus("status.list.busy", null, "busy");
    const labels = await getLabels();
    const names = (labels.nodes || []).map((n) => n.name);
    const parts = names.map((n) => ({
      type: "match",
      pattern: [{ type: "pattern", nodes: [{ label: n, bind: "n" }] }],
    }));
    if (sel.value !== "__all__") {
      parts.splice(0, parts.length, parts.find((p) => p.pattern[0].nodes[0].label === sel.value));
    }
    const n = await runParts(parts, true);
    setStatus("status.ok.rows_list", { n: n }, "ok");
  } catch (err) {
    setStatus("status.err.generic", { msg: err.message }, "err");
  } finally {
    setBusy(btn, false);
  }
});

$("btn-expand").addEventListener("click", async () => {
  const node = state.selectedNode;
  if (!node) return;
  const boxes = [...document.querySelectorAll("#detail-edges input[type=checkbox]")];
  const rows = boxes
    .filter((b) => b.checked)
    .map((b) => ({ dir: b.dataset.dir, edgeLabel: b.dataset.edge, otherLabel: b.dataset.other }));
  // Empty selection → expand nothing (like neovis: "Show selected" with an
  // empty selection sends an empty query and shows nothing).
  if (rows.length === 0) {
    setStatus("status.expand.none", null, "");
    return;
  }

  const parts = buildExpandParts(node, rows);
  if (parts.length === 0) return;
  const nk = nodeKey(node.label, node.value);
  const done = state.expanded.get(nk) || new Set();
  state.expanded.set(nk, done);
  const btn = $("btn-expand");
  setBusy(btn, true);
  try {
    setStatus("status.expand.busy_btn", null, "busy");
    const n = await runParts(parts, false);
    for (const row of rows) done.add(row.dir + "|" + row.edgeLabel + "|" + row.otherLabel);
    setStatus("status.ok.rows_expand_btn", { n: n }, "ok");
  } catch (err) {
    setStatus("status.err.generic", { msg: err.message }, "err");
  } finally {
    setBusy(btn, false);
  }
});

// ---------------------------------------------------------------------------
// Init
// ---------------------------------------------------------------------------

(async function init() {
  // language before the first status (spec §1.4): setLang → applyI18n + renderDynamic
  setLang(getLang());
  initTheme(); // data-theme on <html> + follow the OS in AUTO mode
  setStatus("status.ready", null, "");
  try {
    const labels = await getLabels();
    const sel = $("label-select");
    sel.innerHTML = "";
    const all = document.createElement("option");
    all.value = "__all__";
    all.textContent = t("ui.select.all");
    sel.appendChild(all);
    for (const n of labels.nodes || []) {
      const o = document.createElement("option");
      o.value = n.name;
      o.textContent = n.name + " (" + n.type + ")";
      sel.appendChild(o);
    }
  } catch (err) {
    setStatus("status.err.labels", { msg: err.message }, "err");
  }
})();





