package heal

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestConsolidateExtractsLessons(t *testing.T) {
	ws := t.TempDir()
	runDir := filepath.Join(ws, ".gif", "runs", "run1")
	_ = os.MkdirAll(runDir, 0o755)
	events := strings.Join([]string{
		`{"kind":"checker","payload":{"command":"go test ./...","pass":false,"output":"./x.go:3: undefined: Foo"}}`,
		`{"kind":"heal","payload":{"action":"loop_blocked_set","tool":"read_file","turn":3}}`,
		`{"kind":"tool","payload":{"tool":"read_file","result":"tool error (read_file): open nope.go: no such file or directory"}}`,
	}, "\n") + "\n"
	if err := os.WriteFile(filepath.Join(runDir, "events.jsonl"), []byte(events), 0o644); err != nil {
		t.Fatal(err)
	}
	rep, err := Consolidate(ws)
	if err != nil {
		t.Fatal(err)
	}
	if rep.RunsScanned != 1 || rep.TotalLessons < 3 {
		t.Fatalf("report=%+v lines=%v", rep, rep.Lines)
	}
	lessons, _ := LoadLessons(ws)
	found := map[string]bool{}
	for _, l := range lessons {
		found[l.Pattern] = true
	}
	for _, want := range []string{"missing-symbol compile errors", "repeated identical tool call loop", "wrong-path tool errors"} {
		if !found[want] {
			t.Fatalf("missing lesson %q in %v", want, found)
		}
	}
	ctx := ContextText(ws, "fix undefined symbol compile errors")
	if !strings.Contains(ctx, "missing-symbol") {
		t.Fatalf("relevant context missing compile lesson:\n%s", ctx)
	}
	// Second consolidation reinforces instead of duplicating.
	rep2, _ := Consolidate(ws)
	if rep2.TotalLessons != rep.TotalLessons || rep2.Reinforced == 0 {
		t.Fatalf("second sleep should reinforce: %+v", rep2)
	}
}
