package tui

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/KunjShah95/gif/internal/audio"
)

func TestRunModelEventsAndDone(t *testing.T) {
	m := NewRun(func() {})
	out, _ := m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	m = out.(Model)
	out, _ = m.Update(EventMsg{Kind: "tool", Turn: 1, Text: "→ write_file x → wrote x", TokensIn: 10})
	m = out.(Model)
	view := m.View()
	if !strings.Contains(view, "write_file") || m.toolCount != 1 {
		t.Fatalf("view missing tool line:\n%s", view)
	}
	out, cmd := m.Update(DoneMsg{Status: "done", Turns: 2, Final: "all good"})
	m = out.(Model)
	if cmd != nil {
		t.Fatal("DoneMsg should keep the screen open for review")
	}
	if !strings.Contains(m.View(), "DONE") {
		t.Fatalf("final view:\n%s", m.View())
	}
	if _, cmd = m.Update(tea.KeyMsg{Type: tea.KeyEnter}); cmd == nil {
		t.Fatal("enter after done should quit")
	}
}

func TestComposeAttachAndSubmit(t *testing.T) {
	img := filepath.Join(t.TempDir(), "shot.png")
	if err := os.WriteFile(img, []byte("png"), 0o644); err != nil {
		t.Fatal(err)
	}
	m := NewCompose(context.Background(), &audio.Compat{}, &audio.Compat{}, "")
	out, _ := m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	m = out.(ComposeModel)
	m.input.SetValue(":attach " + img)
	out, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = out.(ComposeModel)
	if len(m.Images()) != 1 {
		t.Fatalf("expected 1 attachment, got %v status=%s", m.Images(), m.status)
	}
	m.input.SetValue("fix the bug")
	out, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = out.(ComposeModel)
	if cmd == nil || m.Task() != "fix the bug" {
		t.Fatalf("task=%q cmd=%v", m.Task(), cmd)
	}
}

func TestComposeFullHeightLayout(t *testing.T) {
	m := NewCompose(context.Background(), nil, nil, "")
	out, _ := m.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	m = out.(ComposeModel)
	v := m.View()
	if got := lipgloss.Height(v); got != 40 {
		t.Fatalf("view height=%d want 40:\n%s", got, v)
	}
	if !strings.Contains(v, "What do you want to build or fix?") {
		t.Fatal("empty-state hint missing")
	}
	if strings.Contains(v, "ShowLineNumbers") {
		t.Fatal("unreachable")
	}
}

func TestComposeSlashCommands(t *testing.T) {
	m := NewCompose(context.Background(), nil, nil, "")
	out, _ := m.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	m = out.(ComposeModel)
	m.input.SetValue("/model llama3.1")
	out, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = out.(ComposeModel)
	if m.State().Model != "llama3.1" {
		t.Fatalf("model not set via slash: %+v", m.State())
	}
	if !strings.Contains(m.output.PlainText(), "model set") {
		t.Fatalf("outputs missing confirmation: %q", m.output.PlainText())
	}
	// /provider with no arg opens the picker; Enter selects highlighted.
	m.input.SetValue("/provider")
	out, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = out.(ComposeModel)
	if !m.pickMode {
		t.Fatal("/provider should open picker")
	}
	out, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown}) // openai -> openrouter
	m = out.(ComposeModel)
	out, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = out.(ComposeModel)
	if m.State().Provider != "openrouter" {
		t.Fatalf("picker selection provider=%q want openrouter", m.State().Provider)
	}
}

func TestRunSidebarWide(t *testing.T) {
	m := NewRunWithInfo(func() {}, "ollama", "qwen3.5-coder:latest", "fix the bug")
	out, _ := m.Update(tea.WindowSizeMsg{Width: 140, Height: 40})
	m = out.(Model)
	v := m.View()
	if !strings.Contains(v, "Session") || !strings.Contains(v, "checkpoints") || !strings.Contains(v, "ollama") {
		t.Fatalf("sidebar missing in wide view:\n%s", v)
	}
	if got := lipgloss.Height(v); got != 40 {
		t.Fatalf("run view height=%d want 40", got)
	}
}

func TestComposePasteImagePathAttaches(t *testing.T) {
	img := filepath.Join(t.TempDir(), "drop.jpg")
	_ = os.WriteFile(img, []byte("jpg"), 0o644)
	m := NewCompose(context.Background(), nil, nil, "")
	if !m.tryAttach(img) {
		t.Fatal("tryAttach should accept existing .jpg path")
	}
	if m.tryAttach(img + ".missing.png") {
		t.Fatal("tryAttach should reject nonexistent file")
	}
}
