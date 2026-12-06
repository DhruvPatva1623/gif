package worktree

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func gitRun(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func TestCreateDiffRemove(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	repo := t.TempDir()
	gitRun(t, repo, "init")
	gitRun(t, repo, "config", "user.email", "test@example.com")
	gitRun(t, repo, "config", "user.name", "Test")
	if err := os.WriteFile(filepath.Join(repo, "a.txt"), []byte("one\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	gitRun(t, repo, "add", ".")
	gitRun(t, repo, "commit", "-m", "init")

	tr, err := Create(repo)
	if err != nil {
		t.Fatal(err)
	}
	if tr.Dir == repo {
		t.Fatal("worktree dir must differ from the repo")
	}
	if err := os.WriteFile(filepath.Join(tr.Dir, "a.txt"), []byte("two\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tr.Dir, "new.txt"), []byte("new\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	diff, err := tr.Diff()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(diff, "-one") || !strings.Contains(diff, "+two") || !strings.Contains(diff, "new.txt") {
		t.Fatalf("diff missing changes:\n%s", diff)
	}
	if err := tr.Remove(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(tr.Dir); !os.IsNotExist(err) {
		t.Fatalf("worktree dir still exists: %v", err)
	}
	// The main checkout was never touched.
	data, _ := os.ReadFile(filepath.Join(repo, "a.txt"))
	if string(data) != "one\n" {
		t.Fatalf("main workspace changed: %q", data)
	}
	out, _ := exec.Command("git", "-C", repo, "worktree", "list").Output()
	if n := len(strings.Split(strings.TrimSpace(string(out)), "\n")); n != 1 {
		t.Fatalf("worktree list = %q", out)
	}
}

func TestCreateNotGit(t *testing.T) {
	if _, err := Create(t.TempDir()); !errors.Is(err, ErrNotGit) {
		t.Fatalf("err = %v, want ErrNotGit", err)
	}
}

func TestCreateNeedsCommit(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	repo := t.TempDir()
	gitRun(t, repo, "init")
	if _, err := Create(repo); err == nil {
		t.Fatal("expected an error for a repo with no commits")
	}
}
