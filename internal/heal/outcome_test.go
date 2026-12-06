package heal

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeRun(t *testing.T, ws, id, status string) {
	t.Helper()
	dir := filepath.Join(ws, ".gif", "runs", id)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	events := "{\"kind\":\"system\",\"payload\":{\"system_append\":\"Lessons:\\n- [missing-symbol compile errors] fix it (used ×1)\"}}\n" +
		"{\"kind\":\"finished\",\"payload\":{\"status\":\"" + status + "\"}}\n"
	if err := os.WriteFile(filepath.Join(dir, "events.jsonl"), []byte(events), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestTrackOutcomeReinforcesAndDecays(t *testing.T) {
	ws := t.TempDir()
	if err := SaveLessons(ws, []Lesson{{Pattern: "missing-symbol compile errors", Lesson: "search definitions first", Uses: 3}}); err != nil {
		t.Fatal(err)
	}
	writeRun(t, ws, "r1", "done")
	if err := TrackOutcome(ws, "r1"); err != nil {
		t.Fatal(err)
	}
	writeRun(t, ws, "r2", "partial")
	if err := TrackOutcome(ws, "r2"); err != nil {
		t.Fatal(err)
	}
	writeRun(t, ws, "r3", "partial")
	if err := TrackOutcome(ws, "r3"); err != nil {
		t.Fatal(err)
	}
	lessons, _ := LoadLessons(ws)
	if len(lessons) != 1 || lessons[0].Successes != 1 || lessons[0].Failures != 2 {
		t.Fatalf("counters: %+v", lessons)
	}
	// Net-negative now (failures > successes): no longer injected.
	if ctx := ContextText(ws, "missing symbol compile errors"); strings.Contains(ctx, "missing-symbol") {
		t.Fatalf("net-negative lesson still injected:\n%s", ctx)
	}
	// And consolidation prunes it (uses>=3, failures > successes+1).
	rep, err := Consolidate(ws)
	if err != nil {
		t.Fatal(err)
	}
	if rep.TotalLessons != 0 {
		t.Fatalf("expected pruned to 0, report=%+v lines=%v", rep, rep.Lines)
	}
}
