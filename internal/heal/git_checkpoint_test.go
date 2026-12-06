package heal

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func runGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func TestSnapshotRestoreGitBacked(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	ws := t.TempDir()
	runGit(t, ws, "init")
	write := func(rel, body string) {
		t.Helper()
		p := filepath.Join(ws, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("a.txt", "v1")
	write("b.txt", "keep me")
	write(".gitignore", "build/\n")
	write("build/out.bin", "artifact")
	write(".gif/state.json", `{"local":true}`)

	snap := filepath.Join(t.TempDir(), "snap")
	if err := Snapshot(ws, snap); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(snap, gitTreeMarker)); err != nil {
		t.Fatalf("expected a git-backed checkpoint marker: %v", err)
	}

	// Mutate the workspace after the checkpoint.
	write("a.txt", "v2")
	_ = os.Remove(filepath.Join(ws, "b.txt"))
	write("c.txt", "new file")
	write("build/out.bin", "changed artifact")
	write(".gif/state.json", `{"local":"changed"}`)

	if err := Restore(ws, snap); err != nil {
		t.Fatal(err)
	}
	read := func(rel string) string {
		t.Helper()
		b, err := os.ReadFile(filepath.Join(ws, rel))
		if err != nil {
			t.Fatalf("%s: %v", rel, err)
		}
		return string(b)
	}
	if got := read("a.txt"); got != "v1" {
		t.Fatalf("a.txt = %q, want v1", got)
	}
	if got := read("b.txt"); got != "keep me" {
		t.Fatalf("b.txt = %q (deleted file not restored)", got)
	}
	if _, err := os.Stat(filepath.Join(ws, "c.txt")); !os.IsNotExist(err) {
		t.Fatalf("c.txt should be removed by restore, stat err=%v", err)
	}
	if got := read("build/out.bin"); got != "artifact" {
		t.Fatalf("ignored file = %q, want artifact", got)
	}
	if got := read(".gif/state.json"); got != `{"local":"changed"}` {
		t.Fatalf(".gif must never be rolled back, got %q", got)
	}
	// The user's real index was not touched: no staged entries from us.
	cmd := exec.Command("git", "-C", ws, "diff", "--cached", "--name-only")
	if out, _ := cmd.Output(); len(out) != 0 {
		t.Fatalf("real index was modified: %q", out)
	}
}

func TestSnapshotNonGitFallsBackToCopy(t *testing.T) {
	ws := t.TempDir()
	if err := os.WriteFile(filepath.Join(ws, "x.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	snap := filepath.Join(t.TempDir(), "snap")
	if err := Snapshot(ws, snap); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(snap, gitTreeMarker)); !os.IsNotExist(err) {
		t.Fatalf("non-git workspace must not use a git marker, stat err=%v", err)
	}
	if _, err := os.Stat(filepath.Join(snap, "x.txt")); err != nil {
		t.Fatalf("copy fallback missing x.txt: %v", err)
	}
}
