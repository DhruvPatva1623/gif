package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/KunjShah95/gif/internal/commands"
)

func TestApprovalDialogApproveAndDeny(t *testing.T) {
	for _, tc := range []struct {
		key  string
		want bool
	}{{"y", true}, {"n", false}, {"esc", false}} {
		m := NewRun(func() {})
		out, _ := m.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
		m = out.(Model)
		reply := make(chan bool, 1)
		out, _ = m.Update(ApprovalMsg{Tool: "run_command", Reason: "destructive pattern", Args: `{"command":"rm -rf build"}`, Reply: reply})
		m = out.(Model)
		view := m.View()
		if !strings.Contains(view, "Approve tool call?") || !strings.Contains(view, "run_command") {
			t.Fatalf("dialog not rendered:\n%s", view)
		}
		var msg tea.KeyMsg
		if tc.key == "esc" {
			msg = tea.KeyMsg{Type: tea.KeyEsc}
		} else {
			msg = tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(tc.key)}
		}
		out, _ = m.Update(msg)
		m = out.(Model)
		if got := <-reply; got != tc.want {
			t.Fatalf("%s: reply=%v want %v", tc.key, got, tc.want)
		}
		if m.approval != nil {
			t.Fatalf("%s: dialog should close", tc.key)
		}
	}
}

func TestPlanModeIsPassedToSubmit(t *testing.T) {
	var gotPlan bool
	submitted := 0
	m := NewRunWithInfo(func() {}, "ollama", "qwen", "")
	m.EnableSessionPrompt(&commands.State{Provider: "ollama", Model: "qwen", Plan: true}, nil, nil,
		func(_ string, _ []string, plan bool) { submitted++; gotPlan = plan }, nil)
	out, _ := m.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	m = out.(Model)
	m = typeText(m, "plan this")
	out, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = out.(Model)
	if cmd != nil {
		cmd()
	}
	if submitted != 1 || !gotPlan {
		t.Fatalf("submitted=%d plan=%v; /plan on should reach the submit callback", submitted, gotPlan)
	}
}
