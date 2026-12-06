package heal

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSnapshotRestore(t *testing.T) {
	ws := t.TempDir()
	snap := filepath.Join(t.TempDir(), "snap")
	if err := os.WriteFile(filepath.Join(ws, "a.txt"), []byte("v1"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := Snapshot(ws, snap); err != nil {
		t.Fatal(err)
	}
	// Mutate: change a.txt, add b.txt
	_ = os.WriteFile(filepath.Join(ws, "a.txt"), []byte("v2"), 0o644)
	_ = os.WriteFile(filepath.Join(ws, "b.txt"), []byte("new"), 0o644)
	if err := Restore(ws, snap); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(filepath.Join(ws, "a.txt"))
	if string(data) != "v1" {
		t.Fatalf("a.txt=%q want v1", data)
	}
	if _, err := os.Stat(filepath.Join(ws, "b.txt")); !os.IsNotExist(err) {
		t.Fatalf("b.txt should be removed by restore, stat err=%v", err)
	}
}
