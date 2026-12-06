package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/KunjShah95/gif/internal/commands"
)

func typeText(m Model, s string) Model {
	for _, msg := range typeRunes(s) {
		out, _ := m.Update(msg)
		m = out.(Model)
	}
	return m
}

func TestSessionPromptPersistsAndSubmitsTwice(t *testing.T) {
	var submitted []string
	m := NewRunWithInfo(func() {}, "ollama", "qwen3.5-coder:latest", "")
	m.EnableSessionPrompt(&commands.State{Provider: "ollama", Model: "qwen3.5-coder:latest"}, nil, nil,
		func(task string, _ []string, _ bool) { submitted = append(submitted, task) }, nil)
	out, _ := m.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	m = out.(Model)
	if !strings.Contains(m.View(), "Task") {
		t.Fatal("prompt box missing initially")
	}
	m = typeText(m, "fix it")
	out, cmd := m.Update(key(tea.KeyEnter))
	m = out.(Model)
	if cmd != nil {
		cmd() // tea.Cmd runs the submit
	}
	if len(submitted) != 1 || submitted[0] != "fix it" {
		t.Fatalf("submitted=%v", submitted)
	}
	if !m.running {
		t.Fatal("model should be running after submit")
	}
	if !strings.Contains(m.View(), "Task") {
		t.Fatal("prompt box must NOT disappear while running")
	}
	// Finish the run: focus returns to the prompt, box still there.
	out, _ = m.Update(DoneMsg{Status: "done", Turns: 2, Final: "fixed"})
	m = out.(Model)
	if m.running || m.focus != focusPrompt {
		t.Fatalf("after done: running=%v focus=%d", m.running, m.focus)
	}
	if !strings.Contains(m.View(), "Task") {
		t.Fatal("prompt box must persist after done")
	}
	m = typeText(m, "second task")
	out, cmd = m.Update(key(tea.KeyEnter))
	m = out.(Model)
	if cmd != nil {
		cmd()
	}
	if len(submitted) != 2 || submitted[1] != "second task" {
		t.Fatalf("second submit: %v", submitted)
	}
}

func TestProgramSessionPromptPersistent(t *testing.T) {
	// Real BubbleTea program: type -> submit -> done -> type again -> submit.
	// The prompt box must survive across runs (OpenCode-style session).
	var submitted []string
	m := NewRunWithInfo(func() {}, "ollama", "qwen", "")
	m.EnableSessionPrompt(&commands.State{Provider: "ollama", Model: "qwen"}, nil, nil,
		func(task string, _ []string, _ bool) { submitted = append(submitted, task) }, nil)
	msgs := append([]tea.Msg{tea.WindowSizeMsg{Width: 120, Height: 40}}, typeRunes("fix it")...)
	msgs = append(msgs, key(tea.KeyEnter))
	msgs = append(msgs, DoneMsg{Status: "done", Turns: 1, Final: "ok"})
	msgs = append(msgs, typeRunes("again")...)
	msgs = append(msgs, key(tea.KeyEnter))
	msgs = append(msgs, key(tea.KeyEsc)) // blur prompt -> content
	msgs = append(msgs, typeRunes("q")...)
	fm := runProgram(t, m, msgs...).(Model)
	if len(submitted) != 2 || submitted[0] != "fix it" || submitted[1] != "again" {
		t.Fatalf("submitted=%v", submitted)
	}
	if !strings.Contains(fm.View(), "Task") {
		t.Fatal("prompt box must still be visible at exit")
	}
}

func TestSessionPromptSlashStatus(t *testing.T) {
	called := false
	m := NewRunWithInfo(func() {}, "ollama", "qwen", "")
	m.EnableSessionPrompt(&commands.State{Provider: "ollama", Model: "qwen"}, nil, nil,
		func(string, []string, bool) { called = true }, nil)
	out, _ := m.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	m = out.(Model)
	m = typeText(m, "/status")
	out, cmd := m.Update(key(tea.KeyEnter))
	m = out.(Model)
	if cmd != nil {
		cmd()
	}
	if called {
		t.Fatal("slash command must not start an agent run")
	}
	if !strings.Contains(m.transcript.PlainText(), "provider=ollama") {
		t.Fatalf("status output missing:\n%s", m.transcript.PlainText())
	}
}
