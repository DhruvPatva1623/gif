package tui

import (
	"context"
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

// assertGrid checks a view is exactly w×h cells (no wrap/overflow).
func assertGrid(t *testing.T, v string, w, h int) {
	t.Helper()
	lines := strings.Split(v, "\n")
	if len(lines) != h {
		t.Fatalf("height=%d want %d:\n%s", len(lines), h, v)
	}
	for i, ln := range lines {
		if got := ansi.StringWidth(ln); got != w {
			t.Fatalf("line %d width=%d want %d: %q", i, got, w, ansi.Strip(ln))
		}
	}
}

func TestBoxTitlesAndSize(t *testing.T) {
	v := Box("hello\nworld", 30, 5, BoxOpts{Title: "Task", BottomTitle: "2 attached", BottomAlign: lipgloss.Right, BorderStyle: "rounded"})
	assertGrid(t, v, 30, 5)
	plain := ansi.Strip(v)
	lines := strings.Split(plain, "\n")
	if !strings.HasPrefix(lines[0], "╭─ Task ─") {
		t.Fatalf("top border/title: %q", lines[0])
	}
	if !strings.HasSuffix(lines[4], " 2 attached ─╯") {
		t.Fatalf("bottom title right-aligned: %q", lines[4])
	}
	if !strings.Contains(lines[1], "hello") {
		t.Fatalf("content: %q", lines[1])
	}
}

func TestSelectKeys(t *testing.T) {
	var opts []Option
	for i := 0; i < 12; i++ {
		opts = append(opts, Option{Name: fmt.Sprintf("item%d", i), Desc: "d"})
	}
	s := NewSelect(opts)
	s.HandleKey("j", nil)
	s.HandleKey("down", nil)
	if s.Index != 2 {
		t.Fatalf("j/down index=%d", s.Index)
	}
	s.HandleKey("shift+down", nil)
	if s.Index != 7 {
		t.Fatalf("fast step index=%d want 7", s.Index)
	}
	s.HandleKey("k", nil)
	if s.Index != 6 {
		t.Fatalf("k index=%d", s.Index)
	}
	s.Index = 0
	s.HandleKey("up", nil)
	if s.Index != 0 {
		t.Fatal("no wrap: should clamp at 0")
	}
	s.WrapSelection = true
	s.HandleKey("up", nil)
	if s.Index != 11 {
		t.Fatalf("wrap index=%d", s.Index)
	}
	if _, sel := s.HandleKey("enter", nil); !sel {
		t.Fatal("enter should select")
	}
	assertGrid(t, s.View(40, 5), 40, 5)
}

func TestSelectFilter(t *testing.T) {
	s := NewSelect([]Option{{Name: "/help"}, {Name: "/model"}, {Name: "/models"}, {Name: "/exit"}})
	s.Filterable = true
	for _, r := range "mod" {
		s.HandleKey(string(r), []rune{r})
	}
	if n := len(s.Visible()); n != 2 {
		t.Fatalf("filter visible=%d want 2", n)
	}
	s.HandleKey("backspace", nil)
	s.HandleKey("backspace", nil)
	s.HandleKey("backspace", nil)
	if n := len(s.Visible()); n != 4 {
		t.Fatalf("cleared filter visible=%d", n)
	}
}

func TestTabSelectKeys(t *testing.T) {
	ts := NewTabSelect([]Option{{Name: "A"}, {Name: "B"}, {Name: "C"}})
	if ch, _ := ts.HandleKey("]"); !ch || ts.Index != 1 {
		t.Fatalf("] index=%d", ts.Index)
	}
	ts.HandleKey("right")
	ts.HandleKey("right")
	if ts.Index != 2 {
		t.Fatal("should clamp at last tab")
	}
	ts.HandleKey("[")
	ts.HandleKey("left")
	if ts.Index != 0 {
		t.Fatalf("left index=%d", ts.Index)
	}
	v := ts.View(60, true)
	if lipgloss.Height(v) != 2 || !strings.Contains(ansi.Strip(v), "━") {
		t.Fatalf("tab view:\n%s", v)
	}
}

func TestScrollBoxSticky(t *testing.T) {
	sb := NewScrollBox(true)
	sb.SetSize(20, 5)
	for i := 0; i < 20; i++ {
		sb.Append(fmt.Sprintf("line %d", i))
	}
	if !sb.AtBottom() || !strings.Contains(sb.View(), "line 19") {
		t.Fatalf("sticky should follow tail:\n%s", sb.View())
	}
	sb.HandleKey("pgup") // pauses
	if sb.IsPinned() {
		t.Fatal("scrolling up should pause stickiness")
	}
	off := sb.Offset()
	sb.Append("line 20")
	if sb.Offset() != off {
		t.Fatal("paused box must not move on new content")
	}
	sb.HandleKey("end") // resumes
	sb.Append("line 21")
	if !sb.IsPinned() || !strings.Contains(sb.View(), "line 21") {
		t.Fatalf("end should resume following:\n%s", sb.View())
	}
	assertGrid(t, sb.View(), 20, 5)
}

func TestScrollBoxWrapsAndRerenders(t *testing.T) {
	sb := NewScrollBox(false)
	sb.SetSize(11, 4)
	sb.Append("aaaa bbbb cccc dddd")
	if sb.RowCount() < 2 {
		t.Fatalf("long line should wrap, rows=%d", sb.RowCount())
	}
	widths := []int{}
	sb.AppendRender(func(w int) string { widths = append(widths, w); return "x" })
	sb.SetSize(21, 4)
	if len(widths) != 2 || widths[1] != 20 {
		t.Fatalf("render fn should re-run on resize with content width: %v", widths)
	}
}

func TestRenderDiff(t *testing.T) {
	patch := "--- a/add.go\n+++ b/add.go\n@@ -3,3 +3,3 @@\n func Add(a, b int) int {\n-\treturn a - b\n+\treturn a + b\n }\n"
	if !IsUnifiedDiff(patch) {
		t.Fatal("should detect diff")
	}
	out := ansi.Strip(RenderDiff(patch, 60))
	if !strings.Contains(out, "add.go") {
		t.Fatalf("file header missing:\n%s", out)
	}
	if !strings.Contains(out, "   4      - \treturn a - b") && !strings.Contains(out, "   4      -") {
		t.Fatalf("removed line numbering:\n%s", out)
	}
	if !strings.Contains(out, "        4 +") {
		t.Fatalf("added line numbering:\n%s", out)
	}
	if IsUnifiedDiff("just text") {
		t.Fatal("false positive")
	}
}

func TestASCIIFont(t *testing.T) {
	v := ASCIIFont("GIF")
	if lipgloss.Height(v) != 5 || !strings.Contains(v, "█") {
		t.Fatalf("banner:\n%s", v)
	}
	if ASCIIFont("xyz") != "" {
		t.Fatal("unknown glyphs should return empty")
	}
}

func TestConsoleToggleCycleAndResize(t *testing.T) {
	ClearConsole()
	c := NewConsole()
	c.Toggle()
	if !c.Visible || !c.Focused {
		t.Fatal("first toggle: visible+focused")
	}
	c.HandleKey("+")
	if c.SizePercent != 35 {
		t.Fatalf("size=%d", c.SizePercent)
	}
	for i := 0; i < 10; i++ {
		c.HandleKey("-")
	}
	if c.SizePercent != 10 {
		t.Fatalf("min size=%d", c.SizePercent)
	}
	c.Toggle()
	if !c.Visible || c.Focused {
		t.Fatal("second toggle: visible blurred")
	}
	c.Toggle()
	if c.Visible {
		t.Fatal("third toggle: hidden")
	}
	Logf(LevelError, "boom")
	c.Toggle()
	v := c.View(50, 30)
	if !strings.Contains(ansi.Strip(v), "ERROR boom") {
		t.Fatalf("console view:\n%s", ansi.Strip(v))
	}
	assertGrid(t, v, 50, c.Height(30))
}

func TestOverlay(t *testing.T) {
	base := strings.Repeat("..........\n", 3) + ".........."
	got := ansi.Strip(Overlay(base, "AB\nCD", 3, 1))
	want := "..........\n...AB.....\n...CD.....\n.........."
	if got != want {
		t.Fatalf("overlay:\n%s\nwant\n%s", got, want)
	}
}

func TestRunScreenTabsFocusAndDiff(t *testing.T) {
	m := NewRunWithInfo(func() {}, "ollama", "qwen", "fix add")
	out, _ := m.Update(tea.WindowSizeMsg{Width: 90, Height: 30})
	m = out.(Model)
	ev := FormatEvent("tool", map[string]any{"tool": "edit_file", "args": "add.go",
		"result": "--- a/add.go\n+++ b/add.go\n@@ -1,1 +1,1 @@\n-x\n+y\n"})
	if ev.Diff == "" {
		t.Fatal("FormatEvent should carry the patch")
	}
	out, _ = m.Update(ev)
	m = out.(Model)
	assertGrid(t, m.View(), 90, 30)
	out, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("]")})
	m = out.(Model)
	if m.tabs.Index != tabChanges || !strings.Contains(ansi.Strip(m.View()), "add.go") {
		t.Fatalf("Changes tab should show the diff:\n%s", ansi.Strip(m.View()))
	}
	out, _ = m.Update(tea.KeyMsg{Type: tea.KeyTab})
	m = out.(Model)
	if m.focus != focusTabs {
		t.Fatal("tab should move focus to the tab strip")
	}
	out, _ = m.Update(tea.KeyMsg{Type: tea.KeyRight})
	m = out.(Model)
	if m.tabs.Index != tabSession {
		t.Fatalf("right on focused tabs index=%d", m.tabs.Index)
	}
	// console overlay toggles with backtick and keeps the grid intact
	out, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("`")})
	m = out.(Model)
	if !m.console.Visible {
		t.Fatal("` should open console")
	}
	assertGrid(t, m.View(), 90, 30)
}

func TestRunPgDownKey(t *testing.T) {
	m := NewRun(func() {})
	out, _ := m.Update(tea.WindowSizeMsg{Width: 80, Height: 20})
	m = out.(Model)
	for i := 0; i < 60; i++ {
		out, _ = m.Update(EventMsg{Kind: "llm", Text: fmt.Sprintf("event %d", i)})
		m = out.(Model)
	}
	out, _ = m.Update(tea.KeyMsg{Type: tea.KeyHome})
	m = out.(Model)
	out, _ = m.Update(tea.KeyMsg{Type: tea.KeyPgDown})
	m = out.(Model)
	if m.transcript.Offset() == 0 {
		t.Fatal("pgdown must scroll (bubbletea emits \"pgdown\", not \"pgdn\")")
	}
}

func TestComposePaletteFilterAndFocus(t *testing.T) {
	m := NewCompose(context.Background(), nil, nil, "")
	out, _ := m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	m = out.(ComposeModel)
	out, _ = m.Update(tea.KeyMsg{Type: tea.KeyCtrlP})
	m = out.(ComposeModel)
	if !m.pickMode {
		t.Fatal("ctrl+p should open palette")
	}
	for _, r := range "stat" {
		out, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		m = out.(ComposeModel)
	}
	assertGrid(t, m.View(), 100, 30)
	out, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = out.(ComposeModel)
	if m.pickMode || !strings.Contains(m.output.PlainText(), "/status") {
		t.Fatalf("palette should run /status: %q", m.output.PlainText())
	}
	out, _ = m.Update(tea.KeyMsg{Type: tea.KeyTab})
	m = out.(ComposeModel)
	if m.focus != focusOutput {
		t.Fatal("tab should focus output once it has content")
	}
	out, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = out.(ComposeModel)
	if m.focus != focusInput || m.Cancelled() {
		t.Fatal("esc on output returns focus to the task, not quit")
	}
	assertGrid(t, m.View(), 100, 30)
}
