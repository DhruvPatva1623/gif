package commands

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestListSessions(t *testing.T) {
	ws := t.TempDir()
	runDir := filepath.Join(ws, ".gif", "runs", "20260101-120000-abcd")
	if err := os.MkdirAll(runDir, 0o755); err != nil {
		t.Fatal(err)
	}
	_ = os.WriteFile(filepath.Join(runDir, "meta.json"), []byte(`{"run_id":"20260101-120000-abcd","task":"fix the bug"}`), 0o644)
	events := "{\"kind\":\"llm\",\"payload\":{\"text\":\"looking at the code\"}}\n" +
		"{\"kind\":\"finished\",\"payload\":{\"status\":\"done\"}}\n"
	_ = os.WriteFile(filepath.Join(runDir, "events.jsonl"), []byte(events), 0o644)

	out := listSessions(ws, "")
	if !strings.Contains(out, "20260101-120000-abcd") || !strings.Contains(out, "fix the bug") || !strings.Contains(out, "done") {
		t.Fatalf("list output:\n%s", out)
	}
	out = listSessions(ws, "20260101")
	if !strings.Contains(out, "looking at the code") {
		t.Fatalf("reopen output:\n%s", out)
	}
	out = listSessions(ws, "nope")
	if !strings.Contains(out, "no run matching") {
		t.Fatalf("missing-run output: %s", out)
	}
	if out := listSessions(filepath.Join(ws, "empty"), ""); !strings.Contains(out, "no sessions yet") {
		t.Fatalf("empty output: %s", out)
	}
}
