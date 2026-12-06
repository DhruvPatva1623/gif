package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
)

// cmdPrivacy explains exactly where GIF keeps data and what leaves the
// machine. It performs no network calls.
func cmdPrivacy(args []string) error {
	fs := flag.NewFlagSet("privacy", flag.ExitOnError)
	ws := fs.String("workspace", ".", "workspace root")
	_ = fs.Parse(args)
	root, err := absRoot(*ws)
	if err != nil {
		return err
	}
	cfgDir, _ := os.UserConfigDir()
	data := filepath.Join(root, ".gif")
	fmt.Printf(`GIF local-data summary

Where your data lives (on this device only):
  %s
    runs/<id>/meta.json      task, start time
    runs/<id>/events.jsonl   transcript (LLM text, tool calls/results)
    runs/<id>/audit.jsonl    policy decisions
    runs/<id>/checkpoints/   workspace snapshots before mutations
    index.json              code index for RAG-lite
    lessons.json            sleep-time consolidation notes
  TUI preferences: %s

What leaves this device:
  - Your prompts, file excerpts and tool results are sent ONLY to the
    LLM provider endpoint you selected (and to a TTS/STT provider when
    you enable voice). GIF has no telemetry, analytics, crash upload or
    cloud sync of its own.
  - API keys are read from environment variables; they are never written
    to .gif or to gif.yaml.

Keep it private / wipe it:
  - .gif/ is git-ignored by default; do not commit it.
  - Delete %s to erase every local run, index, lesson and checkpoint.
  - Use a local provider (ollama, lmstudio, vllm, llamacpp) for fully
    offline operation: gif run -provider ollama -model <tag> ...
`, data, filepath.Join(cfgDir, "gif"), data)
	return nil
}
