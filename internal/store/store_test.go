package store

import "testing"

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
