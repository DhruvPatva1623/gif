// MotionLaunch canvas player: renders launch-video templates frame by frame
// and exports WebM via MediaRecorder + poster PNG. No server needed.
(function () {
  const ASPECTS = { "16:9": [1280, 720], "9:16": [720, 1280], "1:1": [960, 960] };
  const clamp01 = (v) => Math.max(0, Math.min(1, v));
  const seg = (p, a, b) => clamp01((p - a) / (b - a));
  const easeOut = (t) => 1 - Math.pow(1 - t, 3);
  const easeInOut = (t) => (t < 0.5 ? 4 * t * t * t : 1 - Math.pow(-2 * t + 2, 3) / 2);
  const easeOutBack = (t) => { const c = 1.70158; return 1 + (c + 1) * Math.pow(t - 1, 3) + c * Math.pow(t - 1, 2); };
  const lerp = (a, b, t) => a + (b - a) * t;
  const FONT = "Inter, system-ui, -apple-system, 'Segoe UI', sans-serif";

  function rr(ctx, x, y, w, h, r) {
    ctx.beginPath();
    ctx.roundRect(x, y, w, h, Math.min(r, w / 2, h / 2));
  }
  function fitSize(ctx, text, maxW, base, weight) {
    let size = base;
    ctx.font = `${weight} ${size}px ${FONT}`;
    while (ctx.measureText(text).width > maxW && size > 8) {
      size -= 2;
      ctx.font = `${weight} ${size}px ${FONT}`;
    }
    return size;
  }
  function wrap(ctx, text, maxW) {
    const words = String(text || "").split(/\s+/).filter(Boolean);
    const lines = [];
    let cur = "";
    for (const wd of words) {
      const trial = cur ? cur + " " + wd : wd;
      if (ctx.measureText(trial).width <= maxW || !cur) cur = trial;
      else { lines.push(cur); cur = wd; }
    }
    if (cur) lines.push(cur);
    return lines.length ? lines : [""];
  }
  function alpha(ctx, a) { ctx.globalAlpha = Math.max(0, Math.min(1, a)); }
  function resetAlpha(ctx) { ctx.globalAlpha = 1; }

  function drawHeadline(ctx, cfg, x, y, maxW, baseSize, staggerEnd, p, align) {
    const size = fitSize(ctx, cfg.headline || "", maxW, baseSize, 800);
    const lines = wrap(ctx, cfg.headline || "", maxW);
    ctx.textAlign = align || "left";
    const lh = size * 1.12;
    lines.forEach((ln, i) => {
      const local = easeOut(seg(p, 0.02 + i * staggerEnd, 0.16 + i * staggerEnd));
      ctx.save();
      ctx.globalAlpha = local;
      ctx.translate(0, (1 - local) * size * 0.5);
      ctx.font = `800 ${size}px ${FONT}`;
      ctx.fillStyle = cfg.fg;
      ctx.fillText(ln, x, y + i * lh);
      ctx.restore();
    });
    return lines.length * lh;
  }

  function drawWindow(ctx, cfg, x, y, w, h, p) {
    const a = seg(p, 0.30, 0.45);
    if (a <= 0) return;
    ctx.save();
    ctx.globalAlpha = a;
    ctx.translate(0, (1 - easeOut(seg(p, 0.30, 0.52))) * h * 0.35);
    ctx.fillStyle = cfg.fg; ctx.globalAlpha = a * 0.06;
    rr(ctx, x, y, w, h, 14); ctx.fill();
    ctx.globalAlpha = a * 0.22; ctx.strokeStyle = cfg.fg; ctx.lineWidth = 2; ctx.stroke();
    // chrome bar + dots
    ctx.globalAlpha = a * 0.12; ctx.fillStyle = cfg.fg;
    rr(ctx, x, y, w, h * 0.16, 14); ctx.fill();
    ["#FF5F57", "#FEBC2E", "#28C840"].forEach((c, i) => {
      ctx.globalAlpha = a; ctx.fillStyle = c;
      ctx.beginPath(); ctx.arc(x + 18 + i * 18, y + h * 0.08, 5, 0, Math.PI * 2); ctx.fill();
    });
    // bars inside
    const baseY = y + h * 0.92, maxH = h * 0.55, bw = w * 0.09, gap = w * 0.055;
    [0.4, 0.68, 0.52, 0.88, 1.0].forEach((v, i) => {
      const grow = easeOut(seg(p, 0.40 + i * 0.05, 0.58 + i * 0.05));
      const bh = maxH * v * grow;
      ctx.globalAlpha = a;
      ctx.fillStyle = i === 4 ? cfg.accent : cfg.fg;
      if (i < 4) ctx.globalAlpha = a * 0.35;
      rr(ctx, x + w * 0.09 + i * (bw + gap), baseY - bh, bw, bh, 6); ctx.fill();
    });
    ctx.restore();
  }

  function endCard(ctx, cfg, w, h, p) {
    const e = easeInOut(seg(p, 0.84, 0.94));
    if (e <= 0) return;
    ctx.save();
    ctx.globalAlpha = e; ctx.fillStyle = cfg.bg;
    ctx.fillRect(0, 0, w, h);
    ctx.textAlign = "center";
    const ps = fitSize(ctx, cfg.product || "", w * 0.8, h * 0.13, 800);
    ctx.font = `800 ${ps}px ${FONT}`; ctx.fillStyle = cfg.fg;
    ctx.globalAlpha = e * easeOut(seg(p, 0.85, 0.95));
    ctx.fillText(cfg.product || "", w / 2, h * 0.46);
    const ss = Math.max(14, h * 0.032);
    ctx.font = `500 ${ss}px ${FONT}`; ctx.fillStyle = cfg.fg;
    ctx.globalAlpha = e * seg(p, 0.88, 0.97);
    ctx.fillText(cfg.sub || "", w / 2, h * 0.46 + ss * 1.9);
    const cs = Math.max(14, h * 0.03);
    ctx.font = `700 ${cs}px ${FONT}`;
    const tw = ctx.measureText(cfg.cta || "").width;
    const pw = tw + cs * 2.4, ph = cs * 2.0;
    const px = w / 2 - pw / 2, py = h * 0.58;
    const pop = easeOutBack(seg(p, 0.90, 1.0));
    ctx.save();
    ctx.translate(w / 2, py + ph / 2); ctx.scale(Math.max(0.01, pop), Math.max(0.01, pop)); ctx.translate(-w / 2, -(py + ph / 2));
    ctx.globalAlpha = e; ctx.fillStyle = cfg.accent;
    rr(ctx, px, py, pw, ph, ph / 2); ctx.fill();
    ctx.globalAlpha = e; ctx.fillStyle = "#FFFFFF"; ctx.textAlign = "center";
    ctx.font = `700 ${cs}px ${FONT}`;
    ctx.fillText(cfg.cta || "", w / 2, py + ph / 2 + cs * 0.35);
    ctx.restore();
    ctx.restore();
  }

  const RENDERERS = {
    launch(ctx, w, h, p, cfg) {
      drawHeadline(ctx, cfg, w * 0.08, h * 0.20, w * 0.84, h * 0.11, 0.05, p, "left");
      drawWindow(ctx, cfg, w * 0.18, h * 0.40, w * 0.64, h * 0.30, p);
      const feats = [cfg.feature1, cfg.feature2, cfg.feature3].filter(Boolean);
      feats.forEach((f, i) => {
        const a = seg(p, 0.55 + i * 0.07, 0.68 + i * 0.07);
        if (a <= 0) return;
        ctx.save(); ctx.globalAlpha = a;
        ctx.font = `600 ${Math.max(13, h * 0.03)}px ${FONT}`;
        ctx.fillStyle = cfg.accent; ctx.textAlign = "left";
        ctx.fillText("✓", w * 0.18, h * (0.76 + i * 0.055));
        ctx.fillStyle = cfg.fg;
        ctx.fillText(f, w * 0.18 + h * 0.045, h * (0.76 + i * 0.055));
        ctx.restore();
      });
      endCard(ctx, cfg, w, h, p);
    },
    kinetic(ctx, w, h, p, cfg) {
      const words = (cfg.headline || cfg.product || "MOVE").split(/\s+/).filter(Boolean);
      const slot = 0.72 / Math.max(1, words.length);
      // ambient dots
      ctx.save(); ctx.fillStyle = cfg.accent;
      for (let i = 0; i < 7; i++) {
        ctx.globalAlpha = 0.10 + 0.06 * Math.sin(p * 6 + i);
        ctx.beginPath();
        ctx.arc(w * (0.08 + i * 0.14), h * (0.16 + 0.09 * Math.sin(i * 2.1)), h * 0.008 + i, 0, Math.PI * 2);
        ctx.fill();
      }
      ctx.restore();
      words.forEach((word, i) => {
        const start = i * slot;
        let a = seg(p, start, start + slot * 0.35);
        if (i < words.length - 1) a *= 1 - seg(p, start + slot * 0.75, start + slot);
        if (a <= 0) return;
        const size = fitSize(ctx, word, w * 0.84, h * 0.21, 900);
        const scale = 0.82 + 0.18 * easeOutBack(clamp01(seg(p, start, start + slot * 0.4)));
        ctx.save();
        ctx.globalAlpha = a;
        ctx.translate(w / 2, h * 0.47); ctx.scale(scale, scale); ctx.translate(-w / 2, -h * 0.47);
        ctx.font = `900 ${size}px ${FONT}`; ctx.textAlign = "center";
        ctx.fillStyle = i === words.length - 1 ? cfg.accent : cfg.fg;
        ctx.fillText(word.toUpperCase(), w / 2, h * 0.47 + size * 0.35);
        ctx.restore();
      });
      const a = seg(p, 0.78, 0.92);
      if (a > 0) {
        ctx.save(); ctx.globalAlpha = a; ctx.textAlign = "center";
        const ps = fitSize(ctx, cfg.product || "", w * 0.6, h * 0.055, 800);
        ctx.font = `800 ${ps}px ${FONT}`; ctx.fillStyle = cfg.fg;
        ctx.fillText(cfg.product || "", w / 2, h * 0.76);
        ctx.font = `500 ${Math.max(13, h * 0.028)}px ${FONT}`; ctx.fillStyle = cfg.fg; ctx.globalAlpha = a * 0.7;
        ctx.fillText(cfg.sub || "", w / 2, h * 0.76 + ps * 1.5);
        ctx.restore();
      }
    },
    phone(ctx, w, h, p, cfg) {
      drawHeadline(ctx, cfg, w * 0.07, h * 0.30, w * 0.46, h * 0.085, 0.06, p, "left");
      const sa = seg(p, 0.18, 0.34);
      if (sa > 0) {
        ctx.save(); ctx.globalAlpha = sa * 0.7;
        ctx.font = `500 ${Math.max(13, h * 0.03)}px ${FONT}`; ctx.textAlign = "left"; ctx.fillStyle = cfg.fg;
        ctx.fillText(cfg.sub || "", w * 0.07, h * 0.30 + h * 0.20);
        ctx.restore();
      }
      const pw = Math.min(w * 0.34, h * 0.60), ph = Math.min(h * 0.80, pw * 2.05);
      const px = w * 0.60 + (1 - easeOut(seg(p, 0.12, 0.36))) * w * 0.07;
      const py = (h - ph) / 2 + Math.sin(p * Math.PI * 2) * h * 0.006;
      ctx.save();
      ctx.globalAlpha = seg(p, 0.12, 0.26); ctx.strokeStyle = cfg.fg; ctx.lineWidth = 3;
      ctx.fillStyle = cfg.fg; ctx.globalAlpha *= 0.05;
      rr(ctx, px, py, pw, ph, pw * 0.14); ctx.fill();
      ctx.globalAlpha = seg(p, 0.12, 0.26) * 0.5; rr(ctx, px, py, pw, ph, pw * 0.14); ctx.stroke();
      ctx.globalAlpha = seg(p, 0.12, 0.26);
      ctx.fillStyle = cfg.fg;
      rr(ctx, px + pw * 0.36, py + ph * 0.03, pw * 0.28, ph * 0.035, 8); ctx.fill();
      const feats = [cfg.feature1, cfg.feature2, cfg.cta].filter(Boolean);
      feats.forEach((f, i) => {
        const a = seg(p, 0.30 + i * 0.12, 0.44 + i * 0.12);
        if (a <= 0) return;
        const cy = py + ph * (0.16 + i * 0.17);
        ctx.save(); ctx.globalAlpha = a;
        if (i === feats.length - 1) {
          ctx.fillStyle = cfg.accent;
          rr(ctx, px + pw * 0.10, cy, pw * 0.80, ph * 0.11, ph * 0.055); ctx.fill();
          ctx.fillStyle = "#FFFFFF"; ctx.textAlign = "center";
          ctx.font = `700 ${Math.max(11, ph * 0.042)}px ${FONT}`;
          ctx.fillText(f, px + pw / 2, cy + ph * 0.07);
        } else {
          ctx.fillStyle = cfg.fg; ctx.globalAlpha = a * 0.10;
          rr(ctx, px + pw * 0.10, cy, pw * 0.80, ph * 0.11, 12); ctx.fill();
          ctx.globalAlpha = a; ctx.fillStyle = cfg.fg; ctx.textAlign = "left";
          ctx.font = `600 ${Math.max(11, ph * 0.045)}px ${FONT}`;
          ctx.fillText(f, px + pw * 0.16, cy + ph * 0.07);
        }
        ctx.restore();
      });
      ctx.restore();
    },
    charts(ctx, w, h, p, cfg) {
      drawHeadline(ctx, cfg, w * 0.08, h * 0.20, w * 0.84, h * 0.075, 0.05, p, "left");
      const x0 = w * 0.12, x1 = w * 0.88, y0 = h * 0.80, y1 = h * 0.34;
      ctx.save();
      ctx.strokeStyle = cfg.fg; ctx.globalAlpha = 0.25; ctx.lineWidth = 2;
      ctx.beginPath(); ctx.moveTo(x0, y1); ctx.lineTo(x0, y0); ctx.lineTo(x1, y0); ctx.stroke();
      ctx.globalAlpha = 0.08;
      for (let i = 1; i <= 3; i++) {
        ctx.beginPath(); ctx.moveTo(x0, y0 - (y0 - y1) * i / 4); ctx.lineTo(x1, y0 - (y0 - y1) * i / 4); ctx.stroke();
      }
      ctx.restore();
      const data = [0.35, 0.52, 0.44, 0.68, 0.84, 1.0];
      const bw = (x1 - x0) / data.length * 0.55, gap = (x1 - x0) / data.length;
      data.forEach((v, i) => {
        const grow = easeOut(seg(p, 0.15 + i * 0.06, 0.45 + i * 0.06));
        const bh = (y0 - y1) * v * grow;
        ctx.save();
        ctx.fillStyle = i === data.length - 1 ? cfg.accent : cfg.fg;
        ctx.globalAlpha = i === data.length - 1 ? 1 : 0.35;
        rr(ctx, x0 + gap * i + (gap - bw) / 2, y0 - bh, bw, bh, 8); ctx.fill();
        ctx.restore();
      });
      const m = String(cfg.metric || "3.2x").match(/^([\d.]+)(.*)$/);
      if (m) {
        const val = parseFloat(m[1]) * easeOut(seg(p, 0.35, 0.80));
        const txt = (val % 1 > 0.05 ? val.toFixed(1) : Math.round(val)) + (m[2] || "");
        const a = seg(p, 0.35, 0.55);
        if (a > 0) {
          ctx.save(); ctx.globalAlpha = a; ctx.textAlign = "right";
          ctx.font = `900 ${Math.max(20, h * 0.13)}px ${FONT}`; ctx.fillStyle = cfg.accent;
          ctx.fillText(txt, w * 0.92, h * 0.34);
          ctx.restore();
        }
      }
      const sa = seg(p, 0.70, 0.85);
      if (sa > 0) {
        ctx.save(); ctx.globalAlpha = sa; ctx.textAlign = "left";
        ctx.font = `500 ${Math.max(13, h * 0.03)}px ${FONT}`; ctx.fillStyle = cfg.fg;
        ctx.fillText(cfg.sub || "", w * 0.12, h * 0.90);
        ctx.restore();
      }
    },
    diagram(ctx, w, h, p, cfg) {
      drawHeadline(ctx, cfg, w / 2, h * 0.18, w * 0.84, h * 0.07, 0.04, p, "center");
      const labels = [cfg.feature1 || "Step 1", cfg.feature2 || "Step 2", cfg.feature3 || "Step 3", cfg.product || "Done"];
      const pos = [[0.26, 0.40], [0.74, 0.40], [0.74, 0.72], [0.26, 0.72]];
      const nw = Math.min(w * 0.30, h * 0.52), nh = Math.min(nw * 0.42, h * 0.16);
      // edges first (draw-in)
      for (let i = 0; i < 4; i++) {
        const a = pos[i], b = pos[(i + 1) % 4];
        const pr = seg(p, 0.20 + i * 0.10, 0.32 + i * 0.10);
        if (pr <= 0) continue;
        ctx.save();
        ctx.strokeStyle = cfg.accent; ctx.lineWidth = 3; ctx.globalAlpha = 0.85;
        ctx.beginPath();
        ctx.moveTo(a[0] * w, a[1] * h);
        ctx.lineTo(lerp(a[0] * w, b[0] * w, pr), lerp(a[1] * h, b[1] * h, pr));
        ctx.stroke();
        ctx.restore();
      }
      // travelling pulse after edges complete
      const pa = seg(p, 0.62, 0.98);
      if (pa > 0) {
        const total = pa * 4, idx = Math.floor(total) % 4, fr = total - Math.floor(total);
        const a = pos[idx], b = pos[(idx + 1) % 4];
        ctx.save(); ctx.fillStyle = cfg.accent;
        ctx.beginPath();
        ctx.arc(lerp(a[0] * w, b[0] * w, fr), lerp(a[1] * h, b[1] * h, fr), h * 0.012, 0, Math.PI * 2);
        ctx.fill(); ctx.restore();
      }
      labels.forEach((lab, i) => {
        const pop = easeOutBack(seg(p, 0.06 + i * 0.09, 0.20 + i * 0.09));
        if (pop <= 0) return;
        const cx = pos[i][0] * w, cy = pos[i][1] * h;
        ctx.save();
        ctx.translate(cx, cy); ctx.scale(Math.max(0.01, pop), Math.max(0.01, pop)); ctx.translate(-cx, -cy);
        ctx.fillStyle = cfg.fg; ctx.globalAlpha = 0.08;
        rr(ctx, cx - nw / 2, cy - nh / 2, nw, nh, 14); ctx.fill();
        ctx.globalAlpha = 0.55; ctx.strokeStyle = i === 3 ? cfg.accent : cfg.fg; ctx.lineWidth = 2.5;
        rr(ctx, cx - nw / 2, cy - nh / 2, nw, nh, 14); ctx.stroke();
        ctx.globalAlpha = 1; ctx.fillStyle = cfg.fg; ctx.textAlign = "center";
        const fs = fitSize(ctx, lab, nw * 0.86, Math.max(13, nh * 0.30), 700);
        ctx.font = `700 ${fs}px ${FONT}`;
        ctx.fillText(lab, cx, cy + fs * 0.35);
        ctx.restore();
      });
      const sa = seg(p, 0.80, 0.95);
      if (sa > 0) {
        ctx.save(); ctx.globalAlpha = sa; ctx.textAlign = "center";
        ctx.font = `500 ${Math.max(13, h * 0.03)}px ${FONT}`; ctx.fillStyle = cfg.fg;
        ctx.fillText(cfg.sub || "", w / 2, h * 0.92);
        ctx.restore();
      }
    },
    orbit(ctx, w, h, p, cfg) {
      const glow = ctx.createRadialGradient(w / 2, h / 2, 10, w / 2, h / 2, Math.max(w, h) * 0.55);
      glow.addColorStop(0, cfg.accent + "2E"); glow.addColorStop(1, "transparent");
      ctx.fillStyle = glow; ctx.fillRect(0, 0, w, h);
      const cx = w < h ? w / 2 : w * 0.36, cy = h * 0.52;
      const s = Math.min(w, h) * 0.20;
      const verts = [];
      for (let i = 0; i < 8; i++) {
        let x = (i & 1 ? 1 : -1) * s, y = (i & 2 ? 1 : -1) * s, z = (i & 4 ? 1 : -1) * s;
        const ay = p * Math.PI * 3, ax = 0.55;
        let x1 = x * Math.cos(ay) - z * Math.sin(ay), z1 = x * Math.sin(ay) + z * Math.cos(ay);
        let y1 = y * Math.cos(ax) - z1 * Math.sin(ax), z2 = y * Math.sin(ax) + z1 * Math.cos(ax);
        const f = 3.2 / (3.2 + z2 * 0.35);
        verts.push([cx + x1 * f, cy + y1 * f + Math.sin(p * Math.PI * 4) * h * 0.01, z2]);
      }
      const edges = [[0,1],[1,3],[3,2],[2,0],[4,5],[5,7],[7,6],[6,4],[0,4],[1,5],[2,6],[3,7]];
      ctx.save();
      ctx.strokeStyle = cfg.accent; ctx.lineWidth = 2.5;
      edges.forEach(([a, b]) => {
        ctx.globalAlpha = 0.55 + 0.35 * Math.sin(p * Math.PI * 2 + a);
        ctx.beginPath();
        ctx.moveTo(verts[a][0], verts[a][1]); ctx.lineTo(verts[b][0], verts[b][1]); ctx.stroke();
      });
      ctx.fillStyle = cfg.fg;
      verts.forEach((v) => { ctx.globalAlpha = 0.9; ctx.beginPath(); ctx.arc(v[0], v[1], 4, 0, Math.PI * 2); ctx.fill(); });
      ctx.restore();
      // floor shadow ellipse
      ctx.save(); ctx.globalAlpha = 0.18; ctx.fillStyle = "#000000";
      ctx.beginPath(); ctx.ellipse(cx, cy + s * 1.7, s * 1.25, s * 0.22, 0, 0, Math.PI * 2); ctx.fill(); ctx.restore();
      const tx = w < h ? w / 2 : w * 0.66, ty = w < h ? h * 0.20 : h * 0.42;
      const ps = fitSize(ctx, cfg.product || "", w * 0.42, h * 0.085, 800);
      const a = seg(p, 0.10, 0.30);
      ctx.save(); ctx.globalAlpha = a; ctx.textAlign = w < h ? "center" : "left";
      ctx.font = `800 ${ps}px ${FONT}`; ctx.fillStyle = cfg.fg;
      ctx.fillText(cfg.product || "", tx, ty);
      ctx.globalAlpha = a * 0.75;
      ctx.font = `500 ${Math.max(13, h * 0.03)}px ${FONT}`;
      ctx.fillText(cfg.headline || "", tx, ty + ps * 1.5);
      ctx.globalAlpha = a * 0.55;
      ctx.font = `400 ${Math.max(12, h * 0.024)}px ${FONT}`;
      ctx.fillText(cfg.sub || "", tx, ty + ps * 1.5 + h * 0.05);
      ctx.restore();
    },
  };

  function drawFrame(canvas, cfg, t) {
    const dims = ASPECTS[cfg.aspect] || ASPECTS["16:9"];
    if (canvas.width !== dims[0] || canvas.height !== dims[1]) {
      canvas.width = dims[0]; canvas.height = dims[1];
    }
    const ctx = canvas.getContext("2d");
    const dur = cfg.duration || 6;
    const p = clamp01(t / dur);
    ctx.fillStyle = cfg.bg || "#0B0B10";
    ctx.fillRect(0, 0, canvas.width, canvas.height);
    const fn = RENDERERS[cfg.template] || RENDERERS.launch;
    fn(ctx, canvas.width, canvas.height, p, cfg);
  }

  function createPlayer(canvas, getCfg, onTick) {
    let t = 0, playing = false, raf = 0, last = 0;
    function draw() {
      const cfg = getCfg();
      drawFrame(canvas, cfg, t);
      if (onTick) onTick(t, cfg.duration || 6, playing);
    }
    function loop(ts) {
      if (!playing) return;
      if (!last) last = ts;
      t += (ts - last) / 1000;
      last = ts;
      const dur = getCfg().duration || 6;
      if (t >= dur) { t = dur; playing = false; draw(); return; }
      draw();
      raf = requestAnimationFrame(loop);
    }
    return {
      play() {
        const dur = getCfg().duration || 6;
        if (t >= dur - 0.01) t = 0;
        playing = true; last = 0;
        cancelAnimationFrame(raf);
        raf = requestAnimationFrame(loop);
      },
      pause() { playing = false; cancelAnimationFrame(raf); draw(); },
      toggle() { playing ? this.pause() : this.play(); },
      seek(v) { t = Math.max(0, v); draw(); },
      refresh() { draw(); },
      time: () => t,
      isPlaying: () => playing,
    };
  }

  const MP4_MIMES = [
    "video/mp4;codecs=avc1.640028,mp4a.40.2",
    "video/mp4;codecs=avc1",
    "video/mp4",
  ];
  const WEBM_MIMES = ["video/webm;codecs=vp9", "video/webm;codecs=vp8", "video/webm"];

  // pickMime returns the best supported recording mime for a preference
  // ("mp4" | "webm"), falling back to the other container when unsupported.
  function pickMime(preference) {
    if (typeof window === "undefined" || !window.MediaRecorder || !MediaRecorder.isTypeSupported) return null;
    const ordered = preference === "webm" ? [...WEBM_MIMES, ...MP4_MIMES] : [...MP4_MIMES, ...WEBM_MIMES];
    return ordered.find((m) => MediaRecorder.isTypeSupported(m)) || null;
  }

  // exportVideo records the canvas to a downloadable file.
  // Resolves { blob, ext, mime } — ext is "mp4" when the browser can record
  // MP4 (latest Chrome/Edge/Safari), otherwise "webm" (honest fallback).
  function exportVideo(canvas, getCfg, onProgress, preference) {
    return new Promise((resolve, reject) => {
      const cfg = getCfg();
      const dur = cfg.duration || 6;
      const stream = canvas.captureStream(30);
      const mime = pickMime(preference || "mp4");
      if (!mime) { reject(new Error("MediaRecorder is not supported in this browser")); return; }
      const ext = mime.includes("mp4") ? "mp4" : "webm";
      const rec = new MediaRecorder(stream, { mimeType: mime, videoBitsPerSecond: 8000000 });
      const chunks = [];
      rec.ondataavailable = (e) => { if (e.data.size) chunks.push(e.data); };
      rec.onstop = () => resolve({ blob: new Blob(chunks, { type: mime.split(";")[0] }), ext, mime });
      const start = performance.now();
      rec.start(200);
      function frame(now) {
        const t = (now - start) / 1000;
        drawFrame(canvas, cfg, Math.min(t, dur));
        if (onProgress) onProgress(Math.min(1, t / dur));
        if (t < dur) requestAnimationFrame(frame);
        else rec.stop();
      }
      requestAnimationFrame(frame);
    });
  }

  // Back-compat wrapper: resolves just the Blob (WebM-preferred).
  function exportWebM(canvas, getCfg, onProgress) {
    return exportVideo(canvas, getCfg, onProgress, "webm").then((r) => r.blob);
  }

  window.MLRender = { drawFrame, createPlayer, exportWebM, exportVideo, pickMime, ASPECTS };
})();
