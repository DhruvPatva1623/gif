package tui

import (
	"context"
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"github.com/KunjShah95/gif/internal/commands"
)

func TestPrefsRememberAndApply(t *testing.T) {
	savePrefs(Prefs{})
	st := &commands.State{Provider: "ollama", Model: "qwen"}
	rememberSession(st, "fix a")
	rememberSession(st, "fix b")
	rememberSession(st, "fix a") // dedupe → moves to end
	p := LoadPrefs()
	if p.Provider != "ollama" || p.Model != "qwen" || strings.Join(p.History, "|") != "fix b|fix a" {
		t.Fatalf("prefs: %+v", p)
	}
	s := &commands.State{}
	ApplyPrefs(s)
	if s.Provider != "ollama" || s.Model != "qwen" {
		t.Fatalf("apply: %+v", s)
	}
	s = &commands.State{Provider: "openai"}
	ApplyPrefs(s)
	if s.Model != "" {
		t.Fatal("saved model must not leak onto an explicit different provider")
	}
}

func TestProgramHistoryRecall(t *testing.T) {
	savePrefs(Prefs{History: []string{"old task", "newest task"}})
	msgs := []tea.Msg{tea.WindowSizeMsg{Width: 100, Height: 30},
		key(tea.KeyUp), key(tea.KeyUp), key(tea.KeyDown), key(tea.KeyEnter)}
	fm := runProgram(t, NewCompose(context.Background(), nil, nil, ""), msgs...).(ComposeModel)
	if fm.Task() != "newest task" {
		t.Fatalf("history recall task=%q", fm.Task())
	}
	if h := LoadPrefs().History; h[len(h)-1] != "newest task" {
		t.Fatalf("submitted task should be last in history: %v", h)
	}
}

func TestModelPicker(t *testing.T) {
	m := NewComposeWithState(context.Background(), nil, nil, "", &commands.State{Provider: "ollama", Model: "b"})
	m.onModels(modelsMsg{provider: "ollama", models: []string{"a", "b", "c"}})
	if !m.pickMode || m.pickKind != "model" || m.picker.Index != 1 {
		t.Fatalf("picker: mode=%v kind=%s idx=%d", m.pickMode, m.pickKind, m.picker.Index)
	}
	out, _ := m.Update(key(tea.KeyDown))
	m = out.(ComposeModel)
	out, _ = m.Update(key(tea.KeyEnter))
	m = out.(ComposeModel)
	if m.State().Model != "c" || m.pickMode {
		t.Fatalf("model=%q", m.State().Model)
	}
	m.onModels(modelsMsg{provider: "ollama", err: fmt.Errorf("dial tcp: connection refused")})
	if !strings.Contains(m.output.PlainText(), "ollama serve") {
		t.Fatalf("error hint missing: %s", m.output.PlainText())
	}
}

func runWithEvents(w, h int) Model {
	m := NewRunWithInfo(func() {}, "ollama", "qwen3.5-coder:latest", "Fix the failing Add test")
	out, _ := m.Update(tea.WindowSizeMsg{Width: w, Height: h})
	m = out.(Model)
	for i := 1; i <= 6; i++ {
		m.onEvent(FormatEvent("llm", map[string]any{"turn": i, "text": fmt.Sprintf("step %d looking at add.go", i), "tool_calls": []string{"read_file"}}))
		m.onEvent(FormatEvent("tool", map[string]any{"turn": i, "tool": "read_file", "args": `{"path":"add.go"}`, "result": "package add\nfunc Add(a, b int) int { return a - b }"}))
	}
	m.onEvent(FormatEvent("tool", map[string]any{"turn": 6, "tool": "edit", "args": `{"path":"add.go"}`, "result": "--- a/add.go\n+++ b/add.go\n@@ -1,1 +1,1 @@\n-x\n+y\n"}))
	return m
}

func TestRunSearch(t *testing.T) {
	m := runWithEvents(100, 30)
	press := func(msgs ...tea.Msg) {
		for _, msg := range msgs {
			out, _ := m.Update(msg)
			m = out.(Model)
		}
	}
	press(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("/")})
	if !m.searching {
		t.Fatal("/ should start search")
	}
	for _, r := range "step 2" {
		press(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	}
	press(key(tea.KeyEnter))
	if m.searching || len(m.matches) != 1 {
		t.Fatalf("matches=%v searching=%v", m.matches, m.searching)
	}
	if !strings.Contains(ansi.Strip(m.View()), "match 1/1") {
		t.Fatal("match indicator missing")
	}
	press(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("q")}) // q still quits after search closes
	press(key(tea.KeyEsc))
}

func TestRunMouse(t *testing.T) {
	m := runWithEvents(100, 20)
	before := m.transcript.Offset()
	out, _ := m.Update(tea.MouseMsg{Button: tea.MouseButtonWheelUp, Action: tea.MouseActionPress})
	m = out.(Model)
	if m.transcript.Offset() >= before {
		t.Fatal("wheel up should scroll up")
	}
	// click the second tab (each tab is TabWidth cells after a 1-cell arrow)
	out, _ = m.Update(tea.MouseMsg{Button: tea.MouseButtonLeft, Action: tea.MouseActionPress, X: 1 + m.tabs.TabWidth + 2, Y: 1})
	m = out.(Model)
	if m.tabs.Index != tabChanges {
		t.Fatalf("click tab index=%d", m.tabs.Index)
	}
}

func TestRunCopyGate(t *testing.T) {
	m := runWithEvents(100, 30)
	_, cmd, _ := m.extraKey("y")
	if cmd == nil || m.toast != "" { // toast is set on the returned copy
		t.Fatal("y during run should toast")
	}
	m.onDone(DoneMsg{Status: "done", Final: "answer"})
	m2, cmd, ok := m.extraKey("y")
	if !ok || cmd == nil || m2.final != "answer" {
		t.Fatal("y after done should copy the final answer")
	}
}

// Every screen state must render at any size without panicking, and fill
// the grid exactly once the terminal is reasonably sized.
func TestViewsAtManySizes(t *testing.T) {
	sizes := [][2]int{{1, 1}, {10, 4}, {20, 6}, {40, 12}, {60, 16}, {80, 24}, {109, 30}, {110, 30}, {150, 40}, {240, 70}}
	for _, sz := range sizes {
		w, h := sz[0], sz[1]
		exact := w >= 40 && h >= 12
		check := func(name, v string) {
			t.Helper()
			if !exact {
				return
			}
			lines := strings.Split(v, "\n")
			if len(lines) != h {
				t.Fatalf("%s %dx%d: height %d", name, w, h, len(lines))
			}
			for i, ln := range lines {
				if ansi.StringWidth(ln) != w {
					t.Fatalf("%s %dx%d: line %d width %d: %q", name, w, h, i, ansi.StringWidth(ln), ansi.Strip(ln))
				}
			}
		}
		// compose states
		c := NewComposeWithState(context.Background(), nil, nil, "", &commands.State{Provider: "ollama", Model: "qwen3.5-coder:latest"})
		o, _ := c.Update(tea.WindowSizeMsg{Width: w, Height: h})
		c = o.(ComposeModel)
		check("compose/welcome", c.View())
		c.input.SetValue("/help")
		o, _ = c.Update(key(tea.KeyEnter))
		c = o.(ComposeModel)
		check("compose/output", c.View())
		c.input.SetValue("/p")
		check("compose/suggest", c.View())
		c.input.SetValue("")
		c.showToast("provider · ollama", false)
		check("compose/toast", c.View())
		c.enterPick("commands", "Commands", commandOptions())
		check("compose/palette", c.View())
		c.pickMode = false
		c.console.Toggle()
		check("compose/console", c.View())

		// run states
		r := runWithEvents(w, h)
		check("run/transcript", r.View())
		for i := 0; i < 3; i++ {
			r.tabs.Index = i
			check(fmt.Sprintf("run/tab%d", i), r.View())
		}
		r.tabs.Index = 0
		r.searching, r.query = true, "add"
		check("run/search", r.View())
		r.searching = false
		r.onDone(DoneMsg{Status: "partial", Turns: 6, Final: "# Title\n" + strings.Repeat("long words ", 40), Note: "budget hit"})
		r.showToast("final answer copied", false)
		check("run/done", r.View())
		r.console.Toggle()
		check("run/console", r.View())
	}
}
