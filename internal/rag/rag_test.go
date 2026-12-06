package rag

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBuildAndQuery(t *testing.T) {
	root := t.TempDir()
	_ = os.WriteFile(filepath.Join(root, "go.mod"), []byte("module x\n\ngo 1.22\n"), 0o644)
	_ = os.WriteFile(filepath.Join(root, "calc.go"), []byte("package x\n\nimport \"fmt\"\n\n// Add adds.\nfunc Add(a, b int) int { fmt.Println(a); return a + b }\n\ntype Calc struct{}\n"), 0o644)
	_ = os.WriteFile(filepath.Join(root, "notes.md"), []byte("# notes\nunrelated content about cooking\n"), 0o644)

	ix, err := Build(root)
	if err != nil {
		t.Fatal(err)
	}
	files, syms := ix.Stats()
	if files < 2 || syms < 2 {
		t.Fatalf("stats files=%d syms=%d", files, syms)
	}
	pack := ix.Query("Add function sum", 8000)
	if !strings.Contains(pack, "calc.go") || !strings.Contains(pack, "func Add") {
		t.Fatalf("pack missing calc/Add:\n%s", pack)
	}
	if !strings.Contains(pack, "calc.go:5") {
		t.Fatalf("pack missing citation line:\n%s", pack)
	}
}

func TestQueryNoHits(t *testing.T) {
	root := t.TempDir()
	_ = os.WriteFile(filepath.Join(root, "a.txt"), []byte("hello\n"), 0o644)
	ix, _ := Build(root)
	out := ix.Query("zzznomatch", 1000)
	if !strings.Contains(out, "no index hits") {
		t.Fatalf("got %q", out)
	}
}
