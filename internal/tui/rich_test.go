package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestHighlightCodePreservesTextAndColors(t *testing.T) {
	src := "package add\n\n// Add sums.\nfunc Add(a, b int) int {\n\ts := \"x\" /* c */\n\treturn a + b + 42\n}"
	got := HighlightCode(src, "go", nil)
	if ansi.Strip(strings.Join(got, "\n")) != strings.ReplaceAll(src, "\t", "    ") { // lipgloss expands tabs to 4 cells
		t.Fatalf("highlighting must not change text:\n%s", ansi.Strip(strings.Join(got, "\n")))
	}
	if !strings.Contains(got[3], DefaultSyntax["keyword"].Render("func")) {
		t.Fatalf("keyword not styled: %q", got[3])
	}
	if !strings.Contains(got[2], DefaultSyntax["comment"].Render("// Add sums.")) {
		t.Fatalf("comment not styled: %q", got[2])
	}
}

func TestHighlightBlockCommentAcrossLines(t *testing.T) {
	got := HighlightCode("/* a\nb */ x", "go", nil)
	if !strings.Contains(got[1], DefaultSyntax["comment"].Render("b */")) {
		t.Fatalf("block comment state lost: %q", got[1])
	}
}

func TestLineNumbersAndFiletype(t *testing.T) {
	out := ansi.Strip(RenderCode("a\nb\nc", "", true, 2))
	if !strings.Contains(out, "  1  a") || !strings.Contains(out, "  2  b") || !strings.Contains(out, "1 more lines") {
		t.Fatalf("gutter/clip:\n%s", out)
	}
	for p, want := range map[string]string{"x.go": "go", "a.tsx": "typescript", "s.py": "python", "r.txt": ""} {
		if got := FiletypeFromPath(p); got != want {
			t.Fatalf("%s → %q want %q", p, got, want)
		}
	}
}

func TestRenderMarkdown(t *testing.T) {
	md := "# Fixed\nChanged **Add** to use `+` — see [docs](https://x.io).\n\n- [x] tests pass\n- [ ] add more\n1. first\n> note\n\n| file | change |\n|---|---|\n| add.go | `-` → `+` |\n\n```go\nfunc Add(a, b int) int { return a + b }\n```"
	out := ansi.Strip(RenderMarkdown(md, 60))
	for _, want := range []string{"█ Fixed", "Changed Add to use  +  — see docs (https://x.io).", "☑ tests pass", "☐ add more", "1. first", "▎ note", "file   │ change", "add.go │", "╭─ go", "  1  func Add"} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q in:\n%s", want, out)
		}
	}
	if strings.Contains(out, "**") || strings.Contains(out, "```") {
		t.Fatalf("markers should be concealed:\n%s", out)
	}
}

func TestFormatEventReadFileAsCode(t *testing.T) {
	ev := FormatEvent("tool", map[string]any{"tool": "read_file", "args": `{"path":"add.go"}`, "result": "package add\n\tfunc X() {}"})
	if ev.Code == "" || ev.Filetype != "go" || !strings.HasPrefix(ev.Code, "package") || !strings.Contains(ev.Code, "\tfunc") {
		t.Fatalf("read_file event: %+v", ev)
	}
	ev = FormatEvent("tool", map[string]any{"tool": "write_file", "args": `{"path":"a.py","content":"def f():\n    return 1"}`, "result": "wrote 2 lines"})
	if ev.Filetype != "python" || !strings.Contains(ev.Code, "    return") {
		t.Fatalf("write_file event: %+v", ev)
	}
}
