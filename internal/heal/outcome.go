package heal

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
)

// TrackOutcome scores the lessons injected into a finished run: patterns
// named in the run's system_append get +1 success when the run finished
// "done", +1 failure otherwise. This closes the self-learning loop —
// lessons that lead to passes are reinforced, net-negative ones decay
// out of ContextText injection (see RelevantLessons/Consolidate).
var lessonRefRe = regexp.MustCompile(`\[([^\]]+)\]`)

func TrackOutcome(ws, runID string) error {
	path := filepath.Join(ws, ".gif", "runs", runID, "events.jsonl")
	f, err := os.Open(path)
	if err != nil {
		return nil // no transcript: nothing to score (not an error)
	}
	defer f.Close()
	patterns := map[string]bool{}
	status := ""
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1024*1024), 4*1024*1024)
	for sc.Scan() {
		var ev struct {
			Kind    string         `json:"kind"`
			Payload map[string]any `json:"payload"`
		}
		if json.Unmarshal(sc.Bytes(), &ev) != nil {
			continue
		}
		switch ev.Kind {
		case "system":
			if app, ok := ev.Payload["system_append"].(string); ok {
				for _, m := range lessonRefRe.FindAllStringSubmatch(app, -1) {
					patterns[m[1]] = true
				}
			}
		case "finished":
			if s, ok := ev.Payload["status"].(string); ok {
				status = s
			}
		}
	}
	if len(patterns) == 0 || status == "" {
		return nil
	}
	lessons, err := LoadLessons(ws)
	if err != nil {
		return err
	}
	changed := false
	for i := range lessons {
		if !patterns[lessons[i].Pattern] {
			continue
		}
		if status == "done" {
			lessons[i].Successes++
		} else {
			lessons[i].Failures++
		}
		changed = true
	}
	if !changed {
		return nil
	}
	return SaveLessons(ws, lessons)
}
