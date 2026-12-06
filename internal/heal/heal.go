// Package heal implements checkpoint snapshot/restore (self-healing L3, B8)
// and tree copying for evals.
//
// Two snapshot formats are supported. In a git work tree whose root is the
// workspace, the checkpoint is a git tree object (fast, deduplicated by
// git's own object store, no extra copies of unchanged files); anywhere else
// it falls back to a full-tree copy. Restore handles both transparently.
package heal

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

var excludeDirs = map[string]bool{
	".git": true, ".gif": true, "node_modules": true, "vendor": true,
}

// gitTreeMarker stores the tree hash for a git-based checkpoint.
const gitTreeMarker = "GIT_TREE"

// CopyTree copies src to dst (dst created), skipping excluded dirs.
func CopyTree(src, dst string, skipTop map[string]bool) error {
	return filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, path)
		if rel == "." {
			return os.MkdirAll(dst, 0o755)
		}
		parts := strings.Split(rel, string(filepath.Separator))
		if excludeDirs[parts[0]] || (len(parts) == 1 && skipTop != nil && skipTop[parts[0]]) {
			if info.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		target := filepath.Join(dst, rel)
		if info.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		if !info.Mode().IsRegular() {
			return nil
		}
		return copyFile(path, target)
	})
}

// Snapshot records the whole workspace in dest (a checkpoint directory).
// In a git work tree it writes a tree object marker; otherwise it copies.
func Snapshot(ws, dest string) error {
	if err := os.MkdirAll(dest, 0o755); err != nil {
		return err
	}
	if err := snapshotGit(ws, dest); err == nil {
		return nil
	}
	// Fallback: full copy, and make sure no stale marker survives.
	_ = os.Remove(filepath.Join(dest, gitTreeMarker))
	return CopyTree(ws, dest, nil)
}

// Restore makes ws match the snapshot at src: files absent from the snapshot
// are deleted (never inside excluded dirs such as .git/.gif), then snapshot
// files are restored. This is rollback-to-last-good (L3).
func Restore(ws, src string) error {
	if data, err := os.ReadFile(filepath.Join(src, gitTreeMarker)); err == nil {
		return restoreGit(ws, strings.TrimSpace(string(data)))
	}
	return restoreCopy(ws, src)
}

func restoreCopy(ws, src string) error {
	inSnap := map[string]bool{}
	err := filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, path)
		if rel != "." {
			inSnap[rel] = true
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("restore: reading snapshot: %w", err)
	}
	_ = filepath.Walk(ws, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		rel, _ := filepath.Rel(ws, path)
		if rel == "." {
			return nil
		}
		parts := strings.Split(rel, string(filepath.Separator))
		if info.IsDir() && excludeDirs[parts[0]] {
			return filepath.SkipDir
		}
		if !info.IsDir() && !inSnap[rel] && !excludeDirs[parts[0]] {
			_ = os.Remove(path)
		}
		return nil
	})
	return CopyTree(src, ws, nil)
}

// --- git-backed checkpoints ---

func git(ws string, extraEnv []string, args ...string) (string, error) {
	cmd := exec.Command("git", append([]string{"-C", ws}, args...)...)
	cmd.Env = append(os.Environ(), extraEnv...)
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("git %s: %v: %s", strings.Join(args, " "), err, strings.TrimSpace(errb.String()))
	}
	return strings.TrimSpace(out.String()), nil
}

// gitWorkTreeRoot reports whether ws is exactly the root of a git work tree.
// A workspace nested inside another repo falls back to copying, because tree
// paths are relative to the repository root, not to ws.
func gitWorkTreeRoot(ws string) bool {
	out, err := git(ws, nil, "rev-parse", "--show-toplevel")
	if err != nil {
		return false
	}
	top, err1 := filepath.Abs(out)
	abs, err2 := filepath.Abs(ws)
	if err1 != nil || err2 != nil {
		return false
	}
	// Compare symlink-resolved paths (/var -> /private/var on macOS).
	if e, err := filepath.EvalSymlinks(top); err == nil {
		top = e
	}
	if e, err := filepath.EvalSymlinks(abs); err == nil {
		abs = e
	}
	return filepath.Clean(top) == filepath.Clean(abs)
}

func snapshotGit(ws, dest string) error {
	if !gitWorkTreeRoot(ws) {
		return fmt.Errorf("not a git work tree root")
	}
	idx := filepath.Join(dest, "index.tmp")
	defer os.Remove(idx)
	env := []string{"GIT_INDEX_FILE=" + filepath.ToSlash(idx)}
	// -f includes ignored files (matching the copy format) but the pathspecs
	// keep the excluded dirs out. .gif holds this very checkpoint.
	if _, err := git(ws, env, "add", "-A", "-f", "--", ".",
		":(exclude).git", ":(exclude).gif", ":(exclude)node_modules", ":(exclude)vendor"); err != nil {
		return err
	}
	tree, err := git(ws, env, "write-tree")
	if err != nil {
		return err
	}
	if tree == "" {
		return fmt.Errorf("git write-tree returned no tree")
	}
	return os.WriteFile(filepath.Join(dest, gitTreeMarker), []byte(tree+"\n"), 0o644)
}

// restoreGit checks tree out into ws with a throwaway index, then removes
// files that are not in the tree (same rollback semantics as restoreCopy).
// The user's real git index is never touched.
func restoreGit(ws, tree string) error {
	if !gitWorkTreeRoot(ws) {
		return fmt.Errorf("restore: checkpoint %s is a git tree but %s is not a git work tree root", tree, ws)
	}
	f, err := os.CreateTemp("", "gif-restore-*.index")
	if err != nil {
		return err
	}
	idx := f.Name()
	_ = f.Close()
	_ = os.Remove(idx)
	defer os.Remove(idx)
	env := []string{"GIT_INDEX_FILE=" + filepath.ToSlash(idx)}
	if _, err := git(ws, env, "read-tree", tree); err != nil {
		return err
	}
	if _, err := git(ws, env, "checkout-index", "-a", "-f"); err != nil {
		return err
	}
	keep := map[string]bool{}
	cmd := exec.Command("git", "-C", ws, "ls-tree", "-r", "--name-only", tree)
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("git ls-tree %s: %w", tree, err)
	}
	sc := bufio.NewScanner(&out)
	for sc.Scan() {
		keep[filepath.FromSlash(strings.TrimSpace(sc.Text()))] = true
	}
	return filepath.Walk(ws, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		rel, _ := filepath.Rel(ws, path)
		if rel == "." {
			return nil
		}
		parts := strings.Split(rel, string(filepath.Separator))
		if info.IsDir() && excludeDirs[parts[0]] {
			return filepath.SkipDir
		}
		if !info.IsDir() && !keep[rel] && !excludeDirs[parts[0]] {
			_ = os.Remove(path)
		}
		return nil
	})
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()
	_, err = io.Copy(out, in)
	return err
}
