// Package heal implements checkpoint snapshot/restore (self-healing L3, B8)
// and tree copying for evals. Stdlib only; designed for small repos (v1).
package heal

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

var excludeDirs = map[string]bool{
	".git": true, ".gif": true, "node_modules": true, "vendor": true,
}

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

// Snapshot copies the whole workspace to dest (a checkpoint directory).
func Snapshot(ws, dest string) error {
	if err := os.MkdirAll(dest, 0o755); err != nil {
		return err
	}
	return CopyTree(ws, dest, nil)
}

// Restore makes ws match the snapshot at src: files absent from the snapshot
// are deleted (never inside excluded dirs such as .git/.gif), then snapshot
// files are copied over. This is rollback-to-last-good (L3).
func Restore(ws, src string) error {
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
