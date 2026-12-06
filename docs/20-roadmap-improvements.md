# 20 — Improvement Roadmap: Done (0.7.0 hardening) and What's Next

## Just landed in 0.7.0 (serious-issue batch)

| Issue | Fix | Detection now |
|-------|-----|---------------|
| `-tui` with no `-task` errored out instead of starting the session prompt | Session prompt is the default `-tui` flow; empty task allowed | `gif run -tui` just opens |
| Symlink inside workspace pointing outside escaped the sandbox | `ResolveInWorkspace` evaluates symlinks (target + nearest existing parent) and re-checks containment; tools reuse it | Policy deny events in transcript/audit |
| Secrets (keys, Bearer tokens, `api_key=…`) persisted in transcripts | Store-wide recursive redaction on every event/audit write | `***redacted***` markers; test proves no clear-text secrets on disk |
| Transient LLM failures (429/5xx/timeout/refused) killed runs instantly | Harness retry ×3 with backoff, no model turns spent (healing L0) | `heal llm_retry` events |
| Models with no tool calling burned full budgets silently | Empty-response guard: 3 consecutive empties → partial with diagnostic note | Note points at `gif doctor` |
| Long runs overflow context | Deterministic compaction (keep head + summary of tool results + last 4) at `GIF_CONTEXT_TOKENS` (default 100k) | `heal compaction` events |
| ffmpeg orphaned on TUI quit while recording | Recorder stopped on every quit/cancel path (run + compose) | — |
| Silent fallback to model-claim stops | Warning when no `-checker` and no `go.mod` | stderr warning at run start |
| Unbounded code indexing | 20k-file safety cap in RAG build | `index` command stats (skipped count) |

## P1 — next (highest user impact)

1. **Interactive approvals in the TUI** — policy `Ask` currently denies in
   TUI mode; needs an approval overlay (y/n) wired through a channel from
   the gated tool wrapper to the Bubble Tea model. *Why:* destructive-but-
   legitimate commands (installs, deletes) are impossible in TUI today.
2. **Streaming LLM responses** — token streaming into the transcript
   (OpenAI SSE / Ollama stream) instead of turn-at-a-time blocks;
   *why:* perceived latency on local models is the top UX gap vs OpenCode.
3. **Session resume in TUI** — list past runs (`/sessions`), reopen a
   transcript, resume-from-checkpoint inside the session screen.
4. **Git-based checkpoints** — replaces full-tree copies (faster, handles
   large repos, integrates with `gif restore` UI).
5. **Full T01–T20 suite + ablations** — remaining golden tasks as real
   eval cards, then the thesis tables: healing on/off, sleep on/off,
   single vs plan vs supervisor, RAG on/off, cost-per-success by model
   (incl. Liquid vs qwen-coder vs 0.5B floor measurement).

## P2 — valuable, later

- Embeddings retrieval (local `bge-m3` via Ollama) hybrid with symbol index
- MCP HTTP/streamable transport + A2A streaming/push notifications
- LSP context (gopls definitions/references) feeding `code_context`
- Config profiles (`gif.yaml`: provider/model/checker/budgets per repo)
- Skills/plugin slots (OpenCode `packages/plugin` pattern) for custom tools
- Worktree isolation for parallel delegated agents; packaging (installers,
  signed binaries)

## P3 — research directions (thesis future-work chapter)

- Learned model routing from eval traces (cost/quality per task class)
- True GraphRAG (graph communities + summaries)
- Lesson success-tracking (sleep lessons that lead to passes get reinforced;
  contradicted ones decay) and eval-gated automatic prompt proposals
- Multi-session tabs with a small local session server (OpenCode-style)

## How users detect problems today (summary)

`gif doctor` (connection/env/binary/voice/terminal/workspace checks, exit≠0
on FAIL) → run transcript events (`heal`, `policy`, `checker_fail`,
`llm_error` with hints) → `gif sleep` report (recurring failure patterns
become lessons) → `gif eval` (regressions on golden tasks).
