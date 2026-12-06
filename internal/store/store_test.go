package store

import "testing"

func TestValidRunID(t *testing.T) {
	ok := []string{"20261206-193000-abcd1234", "run_1", "a.b"}
	bad := []string{"", "..", "../../etc", "a/b", `a\b`, "a b", "x..y"}
	for _, id := range ok {
		if !ValidRunID(id) {
			t.Errorf("ValidRunID(%q) = false, want true", id)
		}
	}
	for _, id := range bad {
		if ValidRunID(id) {
			t.Errorf("ValidRunID(%q) = true, want false", id)
		}
	}
}

func TestEventTap(t *testing.T) {
	st, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	id, err := st.NewRun("task")
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	st.Tap = func(kind string, _ map[string]any) { got = append(got, kind) }
	if err := st.Event(id, "checker", map[string]any{"pass": true}); err != nil {
		t.Fatal(err)
	}
	st.Tap = nil
	_ = st.Event(id, "policy", nil)
	if len(got) != 1 || got[0] != "checker" {
		t.Fatalf("tap saw %v", got)
	}
}

func TestListRunsAndReadEvents(t *testing.T) {
	st, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	id1, _ := st.NewRun("first task")
	id2, _ := st.NewRun("second task")
	_ = st.Event(id2, "finished", map[string]any{"status": "done", "turns": float64(3)})
	_ = st.Event(id1, "llm", map[string]any{"turn": 1, "text": "hello"})

	runs, err := st.ListRuns()
	if err != nil {
		t.Fatal(err)
	}
	if len(runs) != 2 {
		t.Fatalf("runs = %d", len(runs))
	}
	byID := map[string]RunInfo{}
	for _, r := range runs {
		byID[r.ID] = r
	}
	if byID[id1].Task != "first task" || byID[id1].Status != "unfinished" {
		t.Fatalf("run1 = %+v", byID[id1])
	}
	if byID[id2].Status != "done" || byID[id2].Turns != 3 {
		t.Fatalf("run2 = %+v", byID[id2])
	}
	evs, err := st.ReadEvents(id1)
	if err != nil {
		t.Fatal(err)
	}
	if len(evs) != 1 || evs[0].Kind != "llm" || evs[0].Payload["text"] != "hello" {
		t.Fatalf("events = %+v", evs)
	}
}

func TestReadEventsMissingRun(t *testing.T) {
	st, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	evs, err := st.ReadEvents("nope")
	if err != nil || evs != nil {
		t.Fatalf("events=%v err=%v", evs, err)
	}
}
