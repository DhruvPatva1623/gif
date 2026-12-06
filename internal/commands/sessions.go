package commands

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// listSessions renders past runs under <ws>/.gif/runs for /sessions.
// Empty arg lists runs; a run-id (or unique prefix) arg reopens its
// transcript as text lines. All local — no network.
func listSessions(ws, arg string) string {
	if strings.TrimSpace(ws) == "" {
		return "no workspace configured for sessions"
	}
	runsDir := filepath.Join(ws, ".gif", "runs")
	entries, err := os.ReadDir(runsDir)
	if err != nil || len(entries) == 0 {
		return fmt.Sprintf("no sessions yet under %s (run a task first)", runsDir)
	}
	type runInfo struct{ id, task, status string }
	var runs []runInfo
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		ri := runInfo{id: e.Name()}
		if data, err := os.ReadFile(filepath.Join(runsDir, e.Name(), "meta.json")); err == nil {
			var meta struct {
				Task string `json:"task"`
			}
			_ = json.Unmarshal(data, &meta)
			ri.task = meta.Task
		}
		// status from the finished event, if present
		if evs, err := readEvents(filepath.Join(runsDir, e.Name(), "events.jsonl")); err == nil {
			for _, ev := range evs {
				if ev.Kind == "finished" {
					if s, ok := ev.Payload["status"].(string); ok {
						ri.status = s
					}
				}
			}
		}
		runs = append(runs, ri)
	}
	sort.Slice(runs, func(i, j int) bool { return runs[i].id > runs[j].id }) // newest first (timestamp ids)

	arg = strings.TrimSpace(arg)
	if arg == "" {
		var b strings.Builder
		b.WriteString("sessions (latest first):")
		for _, r := range runs {
			st := r.status
			if st == "" {
				st = "running?"
			}
			fmt.Fprintf(&b, "\n- %s · %s · %s", r.id, st, truncate(r.task, 70))
		}
		b.WriteString("\nopen one with /sessions <run-id>")
		return b.String()
	}
	var match *runInfo
	for i := range runs {
		if runs[i].id == arg || strings.HasPrefix(runs[i].id, arg) {
			match = &runs[i]
			break
		}
	}
	if match == nil {
		return fmt.Sprintf("no run matching %q — try /sessions", arg)
	}
	evs, err := readEvents(filepath.Join(runsDir, match.id, "events.jsonl"))
	if err != nil {
		return fmt.Sprintf("run %s: %v", match.id, err)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "transcript %s — %s (%d events)", match.id, truncate(match.task, 80), len(evs))
	for _, ev := range evs {
		if ln := eventLine(ev); ln != "" {
			b.WriteString("\n" + ln)
		}
		if b.Len() > 6000 {
			b.WriteString("\n…[truncated]")
			break
		}
	}
	return b.String()
}

type rawEvent struct {
	Kind    string
	Payload map[string]any
}

func readEvents(path string) ([]rawEvent, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var out []rawEvent
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1024*1024), 4*1024*1024)
	for sc.Scan() {
		var raw struct {
			Kind    string         `json:"kind"`
			Payload map[string]any `json:"payload"`
		}
		if json.Unmarshal(sc.Bytes(), &raw) != nil {
			continue
		}
		out = append(out, rawEvent{Kind: raw.Kind, Payload: raw.Payload})
	}
	return out, sc.Err()
}

func eventLine(ev rawEvent) string {
	p := ev.Payload
	field := func(keys ...string) string {
		for _, k := range keys {
			if v, ok := p[k].(string); ok && strings.TrimSpace(v) != "" {
				return v
			}
		}
		return ""
	}
	switch ev.Kind {
	case "llm":
		return truncate(field("text"), 160)
	case "tool":
		tool, _ := p["tool"].(string)
		return truncate(fmt.Sprintf("⚙ %s %s", tool, field("result")), 180)
	case "checker", "checker_fail":
		return truncate(field("detail", "output", "command"), 180)
	case "llm_error", "finished":
		return truncate(field("error", "status", "note"), 180)
	case "heal":
		if a, _ := p["action"].(string); a != "" {
			return "♥ " + a
		}
	}
	return ""
}
