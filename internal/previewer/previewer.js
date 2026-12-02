// previewer is the Alpine component behind the previewer page. The page is
// rendered by PopUI; this filters the examples and shows the selected one,
// as the server renders it, on a true-ratio sheet.
function previewer() {
  const PAGES = { A4: [210, 297], Letter: [215.9, 279.4], DIN5008: [210, 297] };
  // DIN 5008 forms A and B: envelope window (x, y, w, h), fold marks and the
  // punch mark, in mm from the top-left corner of the sheet.
  const DIN = {
    A: { window: [20, 27, 90, 45], folds: [87, 192], punch: 148.5 },
    B: { window: [20, 45, 90, 45], folds: [105, 210], punch: 148.5 },
  };
  const GROUPS = {
    country: (e) => (e.country ? [e.country] : []),
    kind: (e) => [e.kind],
    addon: (e) => e.addons ?? [],
    tag: (e) => e.tags ?? [],
  };
  const FILTERS = ["kind", "addon", "tag"]; // the groups the one filter select covers
  // Parameters an example's own state resets when it is shown. The locale
  // is not among them: a locale chosen in the header applies to every
  // example, and "default" falls back to each example's own.
  const PER_EXAMPLE = ["void", "sandbox", "adjustment_mode", "hide", "snippets"];
  // parseSnippets reads the JSON list in params.snippets, or none.
  const parseSnippets = (src) => {
    try {
      const list = JSON.parse(src || "[]");
      return Array.isArray(list) ? list : [];
    } catch {
      return [];
    }
  };
  let mm = 0;

  return {
    entries: [],
    filters: { country: [], kind: [], addon: [], tag: [] },
    q: "",
    selected: null,
    params: { locale: "", layout: "", label: "", watermark: "", date_format: "", hide: "", snippets: "", void: false, sandbox: false, adjustment_mode: false },
    // snippet is the one snippet the options form edits; params.snippets
    // holds the JSON the renderer receives, which an example may fill
    // with several.
    snippet: { at: "payment.instructions", mode: "after", html: "" },
    window: "",
    zoom: "fit",
    margins: false,
    pages: 0,
    lastShown: null,

    // ---- Boot --------------------------------------------------------
    init() {
      this.entries = JSON.parse(document.getElementById("catalog").textContent);
      const probe = document.createElement("div");
      probe.style.cssText = "position:absolute;visibility:hidden;width:100mm;height:0";
      document.body.appendChild(probe);
      mm = probe.getBoundingClientRect().width / 100;
      probe.remove();

      this.readURL();
      this.ensureSelected();
      this.$watch("q", () => this.filtersChanged());
      this.$watch("params", () => this.show());
      this.$watch("snippet", () => this.snippetChanged());
      new ResizeObserver(() => this.fitPaper()).observe(this.$refs.canvas);
      document.addEventListener("keydown", (ev) => this.keydown(ev));
      this.show();
    },

    // ---- URL state ---------------------------------------------------
    readURL() {
      const u = new URLSearchParams(location.search);
      this.q = u.get("q") ?? "";
      for (const k of Object.keys(GROUPS)) this.filters[k] = (u.get(k) ?? "").split(",").filter(Boolean);
      for (const k of Object.keys(GROUPS)) this.filters[k] = this.filters[k].slice(0, 1);
      // Only one of the filter groups may be set; the first in the URL wins.
      let seen = false;
      for (const k of FILTERS) {
        if (this.filters[k].length && seen) this.filters[k] = [];
        if (this.filters[k].length) seen = true;
      }
      this.selected = u.get("file");
    },
    writeURL() {
      const u = new URLSearchParams();
      if (this.q) u.set("q", this.q);
      for (const k of Object.keys(GROUPS)) if (this.filters[k].length) u.set(k, this.filters[k].join(","));
      if (this.selected) u.set("file", this.selected);
      const qs = u.toString();
      history.replaceState(null, "", qs ? "?" + qs : location.pathname);
    },

    // ---- Filtering ---------------------------------------------------
    matchesSearch(e) {
      const q = this.q.trim().toLowerCase();
      if (!q) return true;
      const hay = [e.file, e.title, e.supplier, e.kind, e.country, ...(e.tags ?? []), ...(e.addons ?? [])].join(" ").toLowerCase();
      return q.split(/\s+/).every((w) => hay.includes(w));
    },
    matchesGroup(e, key) {
      const sel = this.filters[key];
      return sel.length === 0 || GROUPS[key](e).some((v) => sel.includes(v));
    },
    matches(e, except) {
      return this.matchesSearch(e) && Object.keys(GROUPS).every((k) => k === except || this.matchesGroup(e, k));
    },
    get visible() {
      return this.entries.filter((e) => this.matches(e));
    },
    isVisible(file) {
      const e = this.entries.find((x) => x.file === file);
      return !!e && this.matches(e);
    },
    // Facet counts honour the other groups and the search, so they show
    // what each click would leave.
    count(key, value) {
      let n = 0;
      for (const e of this.entries) if (this.matches(e, key) && (value === "" || GROUPS[key](e).includes(value))) n++;
      return n;
    },
    isOn(key, value) {
      return value === "" ? this.filters[key].length === 0 : this.filters[key].includes(value);
    },
    // The country is the scope: the filter only lists the documents, addons
    // and content its examples have, and loses a choice the new country
    // cannot satisfy. The filter itself is one choice across its groups, so
    // picking a document kind, an addon or a content tag replaces the other.
    available(key, value) {
      return this.entries.some((e) => this.matchesGroup(e, "country") && GROUPS[key](e).includes(value));
    },
    choose(key, value) {
      if (key === "country") {
        this.filters.country = value ? [value] : [];
        for (const k of FILTERS) this.filters[k] = this.filters[k].filter((v) => this.available(k, v));
      } else {
        for (const k of FILTERS) this.filters[k] = k === key && value ? [value] : [];
      }
      this.filtersChanged();
    },
    // The filter select's value is "group:value", or empty for all.
    filterValue() {
      for (const k of FILTERS) if (this.filters[k].length) return k + ":" + this.filters[k][0];
      return "";
    },
    chooseFilter(v) {
      const i = v.indexOf(":");
      this.choose(i < 0 ? "kind" : v.slice(0, i), i < 0 ? "" : v.slice(i + 1));
    },
    hasFilters() {
      return !!this.q || Object.values(this.filters).some((f) => f.length);
    },
    clearAll() {
      this.q = "";
      for (const k of Object.keys(GROUPS)) this.filters[k] = [];
      this.filtersChanged();
    },
    filtersChanged() {
      this.ensureSelected();
      this.writeURL();
      this.show();
    },
    ensureSelected() {
      const vis = this.visible;
      if (this.selected && !vis.some((e) => e.file === this.selected)) this.selected = null;
      if (!this.selected && vis.length) this.selected = vis[0].file;
    },

    // ---- Selection ---------------------------------------------------
    get current() {
      return this.entries.find((e) => e.file === this.selected) ?? null;
    },
    currentTitle() {
      const e = this.current;
      return e ? e.title.charAt(0).toUpperCase() + e.title.slice(1) : "—";
    },
    select(file) {
      this.selected = file;
      this.writeURL();
      this.$nextTick(() => document.querySelector(`[data-row][data-file="${file}"]`)?.scrollIntoView({ block: "nearest" }));
      this.show();
    },
    move(delta) {
      const vis = this.visible;
      if (!vis.length) return;
      const i = vis.findIndex((e) => e.file === this.selected);
      const j = Math.min(vis.length - 1, Math.max(0, (i < 0 ? 0 : i) + delta));
      this.select(vis[j].file);
    },
    keydown(ev) {
      const typing = ["INPUT", "SELECT", "TEXTAREA"].includes(ev.target.tagName);
      if (ev.key === "/" && !typing) {
        ev.preventDefault();
        this.$refs.q.focus();
        this.$refs.q.select();
      } else if ((ev.key === "ArrowDown" || ev.key === "ArrowUp") && (!typing || ev.target === this.$refs.q)) {
        ev.preventDefault();
        this.move(ev.key === "ArrowDown" ? 1 : -1);
      } else if (ev.key === "Escape" && ev.target === this.$refs.q) {
        this.q = "";
      }
    },

    // ---- Rendering ---------------------------------------------------
    entryParams(e) {
      const p = {};
      if (e.locale) p.locale = e.locale;
      if (e.void) p.void = true;
      if (e.sandbox) p.sandbox = true;
      if (e.adjustment_mode) p.adjustment_mode = true;
      if (e.hide) p.hide = e.hide;
      // Snippets travel as a JSON string, which the renderer accepts in
      // place of the array, so the options textarea can edit them.
      if (e.snippets) p.snippets = JSON.stringify(e.snippets, null, 2);
      return p;
    },
    requestParams() {
      const p = {};
      for (const [k, v] of Object.entries(this.params)) if (v) p[k] = v;
      // The server applies the state an example's file name implies unless
      // the request names it, so a switch turned off or a hide list cleared
      // against that default is sent explicitly, as false or empty.
      const e = this.current;
      if (e) for (const k of PER_EXAMPLE) if (e[k] && !this.params[k]) p[k] = typeof e[k] === "boolean" ? false : "";
      if (e && e.locale && !this.params.locale) p.locale = e.locale;
      return p;
    },
    // ---- Snippet form ------------------------------------------------
    // snippetChanged sends the form's snippet as the list, or none when
    // its HTML is empty. Alpine runs watchers after the change, so a flag
    // cannot tell a fill from a keystroke; instead the form only clears a
    // list of at most one snippet, its own, and a set of several an
    // example brought stays until the form holds something to replace it.
    snippetChanged() {
      const sn = this.snippet;
      const next = sn.html.trim() ? JSON.stringify([{ at: sn.at, mode: sn.mode, html: sn.html }]) : "";
      const cur = parseSnippets(this.params.snippets);
      if (next ? JSON.stringify(cur) === next : cur.length === 0) return;
      if (!next && cur.length > 1) return;
      this.params.snippets = next;
    },
    // snippetFromParams fills the form from params.snippets when it holds
    // exactly one snippet; otherwise the form starts empty.
    snippetFromParams() {
      const list = parseSnippets(this.params.snippets);
      if (list.length === 1 && list[0] && typeof list[0] === "object") {
        const sn = list[0];
        this.snippet.at = sn.at ?? this.snippet.at;
        this.snippet.mode = sn.mode ?? this.snippet.mode;
        this.snippet.html = sn.html ?? "";
      } else {
        this.snippet.html = "";
      }
    },
    serverURL(file, ext, p = this.requestParams()) {
      const qs = new URLSearchParams(p).toString();
      return "/" + file.replace(/\.json$/, "." + ext) + (qs ? "?" + qs : "");
    },
    // show points the sheet at the server's render of the current example
    // with the request parameters; the frame's load event fits the paper.
    show() {
      const e = this.current;
      const frame = this.$refs.frame;
      if (!e) {
        frame.src = "about:blank";
        return;
      }
      if (e.file !== this.lastShown) {
        // The example's own state replaces the per-example parameters; the
        // persistent ones (layout, label, …) carry over.
        const p = this.entryParams(e);
        for (const k of PER_EXAMPLE) this.params[k] = p[k] ?? (typeof this.params[k] === "boolean" ? false : "");
        this.snippetFromParams();
        this.lastShown = e.file;
      }
      frame.src = this.serverURL(e.file, "html");
    },
    // The envelope window follows the layout: DIN 5008 turns Form B on,
    // any other layout turns the window off. It can still be set by hand
    // afterwards in the options.
    layoutChanged() {
      this.window = this.params.layout === "DIN5008" ? this.window || "B" : "";
      this.fitPaper();
    },

    // ---- Paper -------------------------------------------------------
    // The iframe is laid out at the real page width, so line breaks match
    // print, then scaled to the column. Its height grows to whole pages and
    // page boundaries are drawn where the page would end.
    fitPaper() {
      const r = this.$refs;
      if (!r.frame || !mm) return;
      const [wmm, hmm] = PAGES[this.params.layout || "A4"] ?? PAGES.A4;
      this.pages = this.fitSheet(r.frame, r.sheet, r.paper, r.overlay, wmm, hmm, r.canvas.clientWidth - 56);
    },
    fitSheet(frame, sheet, paper, overlay, wmm, hmm, maxW) {
      const pageW = wmm * mm;
      const pageH = hmm * mm;
      // Measure at one page tall first; the document's min-height would
      // otherwise echo back whatever height was set last.
      frame.style.width = pageW + "px";
      frame.style.height = pageH + "px";
      let contentH = pageH;
      try {
        const d = frame.contentDocument;
        if (d && d.documentElement) contentH = Math.max(d.documentElement.scrollHeight, d.body?.scrollHeight ?? 0);
      } catch (_) {}
      const pages = Math.max(1, Math.ceil((contentH - 1) / pageH));
      const sheetH = pages * pageH;
      frame.style.height = sheetH + "px";

      const s = this.zoom === "fit" ? Math.min(1, maxW / pageW) : Number(this.zoom);
      sheet.style.width = pageW + "px";
      sheet.style.height = sheetH + "px";
      sheet.style.transform = `scale(${s})`;
      paper.style.width = pageW * s + "px";
      paper.style.height = sheetH * s + "px";

      let html = "";
      for (let i = 1; i < pages; i++) html += `<div class="pv-break" style="top:${i * hmm}mm"><span>page ${i + 1}</span></div>`;
      if (this.margins) html += `<div class="pv-edge"></div>`;
      const din = DIN[this.window];
      if (din) {
        const [x, y, w, h] = din.window;
        html += `<div class="pv-window" style="left:${x}mm;top:${y}mm;width:${w}mm;height:${h}mm"><span>DIN 5008 ${this.window} window ${w}×${h} mm</span></div>`;
        for (const f of din.folds) html += `<div class="pv-fold" style="top:${f}mm"></div>`;
        html += `<div class="pv-fold punch" style="top:${din.punch}mm"></div>`;
      }
      overlay.innerHTML = html;
      return pages;
    },
  };
}
