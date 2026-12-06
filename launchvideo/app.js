// MotionLaunch app: gallery, templates, moves, studio, skill/MCP, submit.
(function () {
  const $ = (s) => document.querySelector(s);
  const $$ = (s) => Array.from(document.querySelectorAll(s));

  const TEMPLATES = window.ML_TEMPLATES || [];
  const MOVES = window.ML_MOVES || [];
  const THEMES = window.ML_THEMES || [{ name: "Midnight", bg: "#0B0B10", fg: "#F5F5F7" }];

  function loadJSON(key, fallback) {
    try { const v = JSON.parse(localStorage.getItem(key)); return v == null ? fallback : v; }
    catch { return fallback; }
  }
  function saveJSON(key, val) {
    try { localStorage.setItem(key, JSON.stringify(val)); } catch {}
  }

  let customCards = loadJSON("ml.cards.v1", []);
  const state = Object.assign(
    { template: "launch-film", values: {}, theme: 0, accent: "#FF5C39", aspect: "16:9", duration: 6 },
    loadJSON("ml.studio.v1", {})
  );

  const tpl = (id) => TEMPLATES.find((t) => t.id === id) || TEMPLATES[0];
  function ensureDefaults(t) {
    (t.fields || []).forEach((f) => {
      if (state.values[f.key] === undefined || state.values[f.key] === "") {
        state.values[f.key] = f.def || "";
      }
    });
  }
  function theme() { return THEMES[state.theme] || THEMES[0]; }
  function saveStudio() { saveJSON("ml.studio.v1", state); }

  function getCfg() {
    const t = tpl(state.template);
    const v = state.values;
    const th = theme();
    return {
      template: t.renderer,
      product: v.product || "MotionLaunch",
      headline: v.headline || "",
      sub: v.sub || "",
      cta: v.cta || "",
      metric: v.metric || "3.2x",
      feature1: v.feature1 || "",
      feature2: v.feature2 || "",
      feature3: v.feature3 || "",
      accent: state.accent,
      bg: th.bg, fg: th.fg,
      aspect: state.aspect,
      duration: parseFloat(state.duration) || 6,
    };
  }

  // ---------- toast / clipboard ----------
  let toastTimer = 0;
  function toast(msg) {
    const el = $("#toast");
    el.textContent = msg;
    el.classList.add("show");
    clearTimeout(toastTimer);
    toastTimer = setTimeout(() => el.classList.remove("show"), 2300);
  }
  async function copyText(text, msg) {
    try {
      await navigator.clipboard.writeText(text);
    } catch {
      const ta = document.createElement("textarea");
      ta.value = text; document.body.appendChild(ta);
      ta.select(); document.execCommand("copy"); ta.remove();
    }
    toast(msg || "Copied to clipboard");
  }
  function downloadBlob(blob, name) {
    const url = URL.createObjectURL(blob);
    const a = document.createElement("a");
    a.href = url; a.download = name;
    document.body.appendChild(a); a.click(); a.remove();
    setTimeout(() => URL.revokeObjectURL(url), 4000);
  }
  function el(tag, cls, text) {
    const n = document.createElement(tag);
    if (cls) n.className = cls;
    if (text != null) n.textContent = text;
    return n;
  }

  // ---------- gallery ----------
  let activeCat = "All";
  let query = "";
  const allCards = () => [...customCards, ...(window.ML_CARDS || [])];

  function initials(title) {
    return title.split(/\s+/).slice(0, 2).map((w) => w[0]).join("").toUpperCase();
  }
  function renderChips() {
    const wrap = $("#chips");
    wrap.innerHTML = "";
    const cats = ["All", ...new Set(allCards().map((c) => c.category))];
    cats.forEach((c) => {
      const b = el("button", "chip" + (c === activeCat ? " active" : ""), c);
      b.type = "button";
      b.addEventListener("click", () => { activeCat = c; renderChips(); renderGallery(); });
      wrap.appendChild(b);
    });
  }
  function matches(c) {
    if (activeCat !== "All" && c.category !== activeCat) return false;
    if (!query) return true;
    const hay = `${c.title} ${c.creator} ${c.category} ${c.prompt}`.toLowerCase();
    return query.toLowerCase().split(/\s+/).every((w) => hay.includes(w));
  }
  function renderGallery() {
    const grid = $("#galleryGrid");
    grid.innerHTML = "";
    const list = allCards().filter(matches);
    $("#galleryCount").textContent = `${list.length} videos`;
    $("#noResults").hidden = list.length > 0;
    list.forEach((c) => {
      const card = el("article", "card");
      const poster = el("div", "poster");
      poster.style.setProperty("--h", c.hue ?? 220);
      poster.appendChild(el("span", "glyph", initials(c.title)));
      poster.appendChild(el("span", "cat-pill", c.category));
      poster.appendChild(el("span", "play", "▶"));
      const body = el("div", "card-body");
      body.appendChild(el("h3", null, c.title));
      body.appendChild(el("p", "prompt", c.prompt));
      const foot = el("div", "card-foot");
      foot.appendChild(el("span", "creator", c.creator));
      const acts = el("div", "card-actions");
      const copyBtn = el("button", "btn btn-ghost", "Copy prompt");
      copyBtn.type = "button"; copyBtn.dataset.action = "copy"; copyBtn.dataset.id = c.id;
      const remixBtn = el("button", "btn btn-primary", "Remix");
      remixBtn.type = "button"; remixBtn.dataset.action = "remix"; remixBtn.dataset.id = c.id;
      acts.append(copyBtn, remixBtn);
      foot.appendChild(acts);
      body.appendChild(foot);
      card.append(poster, body);
      grid.appendChild(card);
    });
    $("#heroStats").textContent =
      `${allCards().length} prompts · ${TEMPLATES.length} templates · ${MOVES.length} moves — export WebM in your browser`;
  }
  $("#galleryGrid").addEventListener("click", (e) => {
    const btn = e.target.closest("[data-action]");
    if (!btn) return;
    const card = allCards().find((c) => c.id === btn.dataset.id);
    if (!card) return;
    if (btn.dataset.action === "copy") copyText(card.prompt, "Prompt copied — paste it into your agent");
    else remixCard(card);
  });

  function remixCard(card) {
    selectTemplate(card.template || "launch-film");
    document.getElementById("studio").scrollIntoView({ behavior: "smooth" });
    toast("Remixed “" + card.title + "” — tweak the fields, then export");
  }

  // ---------- templates & moves ----------
  function renderTemplates() {
    const grid = $("#templatesGrid");
    grid.innerHTML = "";
    TEMPLATES.forEach((t, i) => {
      const card = el("article", "card");
      const poster = el("div", "poster");
      poster.style.setProperty("--h", (i * 67 + 18) % 360);
      poster.appendChild(el("span", "glyph", initials(t.name)));
      poster.appendChild(el("span", "cat-pill", "Template"));
      const body = el("div", "card-body");
      body.appendChild(el("h3", null, t.name));
      body.appendChild(el("p", "prompt", t.desc));
      const foot = el("div", "card-foot");
      foot.appendChild(el("span", "tpl-fields", `${t.fields.length} fields`));
      const btn = el("button", "btn btn-primary", "Use template");
      btn.type = "button";
      btn.addEventListener("click", () => {
        selectTemplate(t.id);
        document.getElementById("studio").scrollIntoView({ behavior: "smooth" });
      });
      foot.appendChild(btn);
      body.appendChild(foot);
      card.append(poster, body);
      grid.appendChild(card);
    });
  }
  function renderMoves() {
    const grid = $("#movesGrid");
    grid.innerHTML = "";
    MOVES.forEach((m) => {
      const card = el("article", "card move-card");
      card.appendChild(el("h3", null, m.name));
      card.appendChild(el("p", null, m.desc));
      const btn = el("button", "btn btn-ghost", "Use this move");
      btn.type = "button";
      btn.addEventListener("click", () => {
        const t = TEMPLATES.find((x) => x.renderer === m.template);
        if (t) selectTemplate(t.id);
        document.getElementById("studio").scrollIntoView({ behavior: "smooth" });
        toast("Move loaded: " + m.name);
      });
      card.appendChild(btn);
      grid.appendChild(card);
    });
  }

  // ---------- studio ----------
  function renderTemplateList() {
    const wrap = $("#templateList");
    wrap.innerHTML = "";
    TEMPLATES.forEach((t) => {
      const b = el("button", t.id === state.template ? "active" : "");
      b.type = "button";
      b.innerHTML = "";
      b.appendChild(el("span", null, `${t.name} · ${t.fields.length} fields`));
      b.firstChild.style.display = "inline";
      b.addEventListener("click", () => selectTemplate(t.id));
      wrap.appendChild(b);
    });
  }
  function renderFields() {
    const t = tpl(state.template);
    ensureDefaults(t);
    const form = $("#templateFields");
    form.innerHTML = "";
    t.fields.forEach((f) => {
      const lab = el("label", "fld", f.label);
      const inp = document.createElement("input");
      inp.type = "text";
      inp.placeholder = f.ph || "";
      inp.value = state.values[f.key] || "";
      inp.dataset.key = f.key;
      inp.addEventListener("input", () => {
        state.values[f.key] = inp.value;
        saveStudio(); refreshPreview();
      });
      lab.appendChild(inp);
      form.appendChild(lab);
    });
  }
  function renderThemes() {
    const wrap = $("#themeRow");
    wrap.innerHTML = "";
    THEMES.forEach((th, i) => {
      const b = el("button", "swatch" + (i === state.theme ? " active" : ""));
      b.type = "button";
      b.title = th.name;
      b.style.background = `linear-gradient(135deg, ${th.bg} 55%, ${th.fg} 55%)`;
      b.addEventListener("click", () => {
        state.theme = i; saveStudio(); renderThemes(); refreshPreview();
      });
      wrap.appendChild(b);
    });
  }
  function selectTemplate(id) {
    state.template = id;
    ensureDefaults(tpl(id));
    saveStudio();
    renderTemplateList();
    renderFields();
    refreshPreview();
  }

  const canvas = $("#stage");
  const player = window.MLRender.createPlayer(canvas, getCfg, (t, dur, playing) => {
    const scrub = $("#scrub");
    if (document.activeElement !== scrub) scrub.value = String(Math.round((t / dur) * 1000));
    $("#timeLabel").textContent = `${t.toFixed(1)}s / ${dur.toFixed(1)}s`;
    $("#playBtn").textContent = playing ? "⏸ Pause" : "▶ Play";
  });
  function refreshPreview() {
    player.refresh();
    $("#promptOut").textContent = buildPrompt();
    $("#skillOut").textContent = buildSkill();
  }

  const BEATS = {
    launch: "Hook headline word-stagger → real interface window reveals → feature interactions stagger in with checkmarks → end card holds 1.2s.",
    kinetic: "Giant words slam/scale one per beat on hard cuts, last word lands in accent, brand + role reveal to close.",
    phone: "Handset drifts in with a slight settle, screen moments build top-to-bottom, headline stacks left, CTA pill pops last.",
    charts: "Axes draw, bars grow with elastic ease, metric counts up, takeaway caption lands last.",
    diagram: "Nodes pop in sequence, edges draw themselves, a pulse travels the loop, caption fades in.",
    orbit: "One object on a turntable: slow camera orbit, three-point studio light, soft shadow, name overlay in final second.",
  };
  function buildPrompt() {
    const t = tpl(state.template);
    const cfg = getCfg();
    const fieldLines = t.fields.map((f) => `- ${f.label}: ${state.values[f.key] || f.def || ""}`).join("\n");
    return [
      `Make a ${cfg.duration}s ${cfg.aspect} launch video for "${cfg.product}" using the "${t.name}" structure.`,
      ``,
      `Storyboard beats:`,
      BEATS[cfg.template] || BEATS.launch,
      ``,
      `Fields:`,
      fieldLines,
      ``,
      `Motion spec: ${cfg.aspect}, ${cfg.duration}s, dark ${theme().name} background (${cfg.bg}), ${cfg.accent} accent, bold sans type. Entrances use ease-out-back springs (small overshoot), exits ease-in, holds of at least 0.4s between beats. No stock footage — build everything in code (canvas/Remotion/HyperFrames) so frames are reviewable.`,
      `End card: ${cfg.product} logo type + "${cfg.cta || ""}" CTA pill${state.values.url ? " + " + state.values.url : ""}.`,
      `Render locally and iterate with me in plain words ("hold the logo longer", "bigger headline").`,
    ].join("\n");
  }
  function buildSkill() {
    const t = tpl(state.template);
    const cfg = getCfg();
    const fields = t.fields.map((f) => `| ${f.label} | ${state.values[f.key] || f.def || ""} |`).join("\n");
    return `---
name: motionlaunch
description: Motion design for launch videos — storyboard first, then animate type, shapes and real UI in code with tuned easing/timing tokens. Use for launch films, showreels, promos and changelog clips.
---

# MotionLaunch skill

## Workflow
1. Storyboard the beats with timing before writing scene code.
2. Animate with one rhythm: entrances ease-out-back (slight overshoot),
   exits ease-in, holds >= 0.4s between beats, overlap entrances by ~20%.
3. Build from the product's real interface/components — never stock footage.
4. Render locally; review frames; iterate from plain-word feedback.

## Motion tokens
| Token | Value |
|---|---|
| ease-out-cubic | cubic-bezier(0.215, 0.61, 0.355, 1) |
| ease-in-out (camera) | cubic-bezier(0.65, 0, 0.35, 1) |
| spring pop | stiffness 260, damping 22, mass 1 |
| beat hold | 0.4-1.2s (end card >= 1.2s) |
| stagger | 50-90ms between siblings |

## Current project (${t.name})
| Field | Value |
|---|---|
${fields}
| Aspect / Duration | ${cfg.aspect} / ${cfg.duration}s |
| Accent / Theme | ${cfg.accent} / ${theme().name} |

## Beats
${BEATS[cfg.template] || BEATS.launch}

## Renderer notes
- Canvas: draw per frame, requestAnimationFrame timeline, captureStream for export.
- Remotion/HyperFrames: same storyboard maps 1:1 to compositions/scenes.
- Keep every frame deterministic: state = f(time) only.
`;
  }

  // studio controls wiring
  $("#aspectSel").addEventListener("change", (e) => { state.aspect = e.target.value; saveStudio(); refreshPreview(); });
  $("#durRange").addEventListener("input", (e) => {
    state.duration = parseFloat(e.target.value);
    $("#durLabel").textContent = state.duration + "s";
    saveStudio(); refreshPreview();
  });
  $("#accentInput").addEventListener("input", (e) => {
    state.accent = e.target.value;
    $("#accentHex").textContent = state.accent;
    saveStudio(); refreshPreview();
  });
  $("#playBtn").addEventListener("click", () => player.toggle());
  $("#scrub").addEventListener("input", (e) => {
    player.seek((parseFloat(e.target.value) / 1000) * (parseFloat(state.duration) || 6));
  });
  $("#copyPromptBtn").addEventListener("click", () => copyText($("#promptOut").textContent, "Prompt copied — paste it into your coding agent"));
  $("#copySkillBtn").addEventListener("click", () => copyText($("#skillOut").textContent, "SKILL.md copied"));
  $("#copyMcpBtn").addEventListener("click", () => copyText($("#mcpOut").textContent, "MCP config copied"));
  $("#dlSkillBtn").addEventListener("click", () => {
    downloadBlob(new Blob([$("#skillOut").textContent], { type: "text/markdown" }), "SKILL.md");
    toast("SKILL.md downloaded");
  });
  async function doExport(preference) {
    const btns = [$("#exportBtn"), $("#exportWebmBtn")];
    const status = $("#exportStatus");
    player.pause();
    btns.forEach((b) => { if (b) b.disabled = true; });
    try {
      const { blob, ext } = await window.MLRender.exportVideo(canvas, getCfg, (p) => {
        status.textContent = `Exporting… ${Math.round(p * 100)}%`;
      }, preference);
      downloadBlob(blob, `motionlaunch-${state.template}.${ext}`);
      status.textContent = `Exported ${ext.toUpperCase()} ✓`;
      if (ext === "mp4") {
        toast("MP4 downloaded — ready to post");
      } else {
        toast("This browser can't record MP4 — WebM downloaded instead (latest Chrome/Edge records MP4)");
      }
    } catch (err) {
      status.textContent = "";
      toast("Export failed: " + err.message);
    } finally {
      btns.forEach((b) => { if (b) b.disabled = false; });
    }
  }
  $("#exportBtn").addEventListener("click", () => doExport("mp4"));
  $("#exportWebmBtn").addEventListener("click", () => doExport("webm"));
  $("#posterBtn").addEventListener("click", () => {
    const cfg = getCfg();
    window.MLRender.drawFrame(canvas, cfg, cfg.duration * 0.85);
    canvas.toBlob((blob) => {
      downloadBlob(blob, `motionlaunch-${state.template}-poster.png`);
      toast("Poster PNG downloaded");
    }, "image/png");
    player.refresh();
  });

  // ---------- submit ----------
  function renderSubmitTemplates() {
    const sel = $("#subTemplate");
    sel.innerHTML = "";
    TEMPLATES.forEach((t) => {
      const o = document.createElement("option");
      o.value = t.id; o.textContent = t.name;
      sel.appendChild(o);
    });
  }
  $("#submitForm").addEventListener("submit", (e) => {
    e.preventDefault();
    const creator = $("#subCreator").value.trim();
    const card = {
      id: "mine-" + Date.now(),
      title: $("#subTitle").value.trim(),
      creator: creator.startsWith("@") ? creator : "@" + creator,
      category: $("#subCategory").value,
      template: $("#subTemplate").value,
      prompt: $("#subPrompt").value.trim(),
      hue: Math.floor(Math.random() * 360),
    };
    customCards.unshift(card);
    saveJSON("ml.cards.v1", customCards);
    activeCat = "All"; query = ""; $("#searchInput").value = "";
    renderChips(); renderGallery();
    e.target.reset(); renderSubmitTemplates();
    toast("Published to the gallery (saved in this browser)");
    document.getElementById("explore").scrollIntoView({ behavior: "smooth" });
  });

  // ---------- search / surprise / shortcuts ----------
  $("#searchInput").addEventListener("input", (e) => { query = e.target.value.trim(); renderGallery(); });
  $("#surpriseBtn").addEventListener("click", () => {
    const cards = allCards();
    if (cards.length) remixCard(cards[Math.floor(Math.random() * cards.length)]);
  });
  document.addEventListener("keydown", (e) => {
    if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === "k") {
      e.preventDefault();
      const s = $("#searchInput");
      s.focus(); s.select();
      s.scrollIntoView({ behavior: "smooth", block: "center" });
    }
  });

  // ---------- init ----------
  ensureDefaults(tpl(state.template));
  $("#aspectSel").value = state.aspect;
  $("#durRange").value = state.duration;
  $("#durLabel").textContent = state.duration + "s";
  $("#accentInput").value = state.accent;
  $("#accentHex").textContent = state.accent;
  renderChips();
  renderGallery();
  renderTemplates();
  renderMoves();
  renderTemplateList();
  renderFields();
  renderThemes();
  renderSubmitTemplates();
  refreshPreview();
})();
