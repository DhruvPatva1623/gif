# MotionLaunch — launch video platform

A MotionVideo-style platform for **launch videos**: browse prompt cards by
category, steal a template's field structure, preview it live on canvas,
export a real video file — or take the generated prompt/SKILL.md to your
coding agent. Runs 100% in the browser; no build step, no server needed.

## Run it

```powershell
# Option 1: just open the file
Start-Process .\launchvideo\index.html

# Option 2: local server (recommended for WebM export)
cd launchvideo
python -m http.server 8000
# open http://localhost:8000
```

## What's inside

| Section | What it does |
|---|---|
| **Explore** | Prompt-card gallery (search ⌘K, category chips, copy-prompt, remix) |
| **Templates** | Field-based prompt structures — Launch Film (8 fields), Showreel (6), Real-time 3D (5), Phone Promo, Chart Story, Diagram |
| **Moves** | Named motion techniques (Hook→Reveal→End card, Kinetic Cascade, Chart Build…) — one click loads the matching template |
| **Studio** | Fill the fields → live canvas preview (play/scrub) → **Download .MP4** (WebM fallback where the browser can't record MP4) or poster PNG; generated agent prompt updates live |
| **Skill & MCP** | Generated `SKILL.md` (storyboard workflow + motion tokens + your project fields) and MCP server config, both copyable/downloadable |
| **Submit** | Publish your own prompt card to the gallery (stored in localStorage) |

Canvas templates (`player.js`): launch film (hook → UI reveal → features →
end card), kinetic type, phone promo, chart story, diagram pulse, and a
rotating wireframe turntable for real-time-3D-style pieces. Aspects
16:9 / 9:16 / 1:1, themes (Midnight/Paper/Sunset/Forest), accent color,
4–15s duration.

Design inspiration: [motionvideo.xyz](https://motionvideo.xyz) — see
`../docs/22-motionlaunch.md` for the mapping. No content is copied.
