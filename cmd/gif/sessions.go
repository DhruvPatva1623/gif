package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/KunjShah95/gif/internal/llm"
	"github.com/KunjShah95/gif/internal/store"
)

// cmdSessions lists past runs stored under <workspace>/.gif/runs. Everything
// stays on this device; the command only reads local JSONL.
func cmdSessions(args []string) error {
	fs := flag.NewFlagSet("sessions", flag.ExitOnError)
	ws := fs.String("workspace", ".", "workspace root")
	asJSON := fs.Bool("json", false, "machine-readable output")
	limit := fs.Int("limit", 30, "max runs to show (0 = all)")
	_ = fs.Parse(args)
	root, err := absRoot(*ws)
	if err != nil {
		return err
	}
	st, err := store.Open(root)
	if err != nil {
		return err
	}
	runs, err := st.ListRuns()
	if err != nil {
		return err
	}
	if *limit > 0 && len(runs) > *limit {
		runs = runs[:*limit]
	}
	if *asJSON {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(runs)
	}
	if len(runs) == 0 {
		fmt.Printf("no sessions in %s yet (run `gif run` first)\n", filepath.Join(root, ".gif", "runs"))
		return nil
	}
	fmt.Printf("sessions in %s\n", filepath.Join(root, ".gif", "runs"))
	fmt.Printf("%-24s %-10s %-6s %s\n", "RUN ID", "STATUS", "TURNS", "TASK")
	for _, r := range runs {
		fmt.Printf("%-24s %-10s %-6d %s\n", r.ID, r.Status, r.Turns, truncate(firstLine(r.Task), 60))
	}
	fmt.Println("\nresume one with: gif run -resume <RUN ID> [-task \"next step\"]")
	return nil
}

// loadResume reconstructs conversational history from a past run's local
// transcript so a new run can continue where it stopped.
func loadResume(root, runID string) ([]llm.Message, string, error) {
	if !store.ValidRunID(runID) {
		return nil, "", fmt.Errorf("invalid run id %q (list ids with: gif sessions)", runID)
	}
	st, err := store.Open(root)
	if err != nil {
		return nil, "", err
	}
	dir := st.RunDir(runID)
	if _, err := os.Stat(dir); err != nil {
		return nil, "", fmt.Errorf("no such run %q under %s (try: gif sessions)", runID, filepath.Join(root, ".gif", "runs"))
	}
	task := ""
	if data, err := os.ReadFile(filepath.Join(dir, "meta.json")); err == nil {
		var meta struct {
			Task string `json:"task"`
		}
		_ = json.Unmarshal(data, &meta)
		task = meta.Task
	}
	events, err := st.ReadEvents(runID)
	if err != nil {
		return nil, task, err
	}
	var hist []llm.Message
	for _, ev := range events {
		switch ev.Kind {
		case "llm":
			text, _ := ev.Payload["text"].(string)
			if strings.TrimSpace(text) != "" {
				hist = append(hist, llm.Message{Role: "assistant", Content: text})
			}
		case "tool":
			name, _ := ev.Payload["tool"].(string)
			result, _ := ev.Payload["result"].(string)
			if strings.TrimSpace(result) != "" {
				hist = append(hist, llm.Message{Role: "tool", Content: fmt.Sprintf("%s result:\n%s", name, result)})
			}
		case "checker_fail":
			detail, _ := ev.Payload["detail"].(string)
			if strings.TrimSpace(detail) != "" {
				hist = append(hist, llm.Message{Role: "tool", Content: "checker output:\n" + detail})
			}
		}
	}
	const maxHistory = 20
	if len(hist) > maxHistory {
		hist = hist[len(hist)-maxHistory:]
	}
	return hist, task, nil
}

func firstLine(s string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return s[:i]
	}
	return s
}
