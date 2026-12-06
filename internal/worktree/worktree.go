// Package worktree gives each delegated agent its own git worktree, so
// parallel A2A tasks cannot clobber each other's files. The worktree is a
// detached checkout of HEAD under the OS temp dir; changes are captured as a
// diff and the worktree is removed afterwards.
package worktree

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// ErrNotGit means the workspace is not a git work tree (caller can fall back
// to running in the shared workspace).
var ErrNotGit = errors.New("workspace is not a git work tree")

// Tree is one isolated checkout.
type Tree struct {
	Repo string // original repository
	Dir  string // isolated working directory
}

func git(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("git %s: %v: %s", strings.Join(args, " "), err, strings.TrimSpace(errb.String()))
	}
	return strings.TrimSpace(out.String()), nil
}

// IsRepo reports whether dir is inside a git work tree.
func IsRepo(dir string) bool {
	out, err := git(dir, "rev-parse", "--is-inside-work-tree")
	return err == nil && out == "true"
}

// Create adds a detached worktree of HEAD. It needs at least one commit.
func Create(repo string) (*Tree, error) {
	if !IsRepo(repo) {
		return nil, ErrNotGit
	}
	if _, err := git(repo, "rev-parse", "--verify", "HEAD"); err != nil {
		return nil, fmt.Errorf("worktree isolation needs at least one commit: %w", err)
	}
	base, err := os.MkdirTemp("", "gif-worktree-*")
	if err != nil {
		return nil, err
	}
	dir := filepath.Join(base, "wt")
	if _, err := git(repo, "worktree", "add", "--detach", dir, "HEAD"); err != nil {
		_ = os.RemoveAll(base)
		return nil, err
	}
	return &Tree{Repo: repo, Dir: dir}, nil
}

// Diff returns the worktree's changes (tracked + untracked), capped.
func (t *Tree) Diff() (string, error) {
	_, _ = git(t.Dir, "add", "-N", ".")
	out, err := git(t.Dir, "diff", "--no-color")
	if err != nil {
		return "", err
	}
	const maxDiff = 200_000
	if len(out) > maxDiff {
		out = out[:maxDiff] + "\n...[diff truncated]"
	}
	return out, nil
}

// Remove deletes the worktree and its temporary parent directory.
func (t *Tree) Remove() error {
	_, err := git(t.Repo, "worktree", "remove", "--force", t.Dir)
	_ = os.RemoveAll(filepath.Dir(t.Dir))
	_, _ = git(t.Repo, "worktree", "prune")
	return err
}
