package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestScrollBoxUpdateLast(t *testing.T) {
	sb := NewScrollBox(true)
	sb.SetSize(40, 5)
	sb.Append("first")
	sb.UpdateLast("second version")
	if sb.Len() != 1 {
		t.Fatalf("UpdateLast should not add an entry: len=%d", sb.Len())
	}
	if !strings.Contains(sb.PlainText(), "second version") || strings.Contains(sb.PlainText(), "first") {
		t.Fatalf("plain text = %q", sb.PlainText())
	}
	sb.UpdateLast("third version")
	if got := strings.Count(sb.PlainText(), "version"); got != 1 {
		t.Fatalf("stale rows after update: %q", sb.PlainText())
	}
}

func TestStreamingEventsUpdateOneEntry(t *testing.T) {
	m := NewRun(func() {})
	out, _ := m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	m = out.(Model)
	for _, frag := range []string{"Hel", "lo, ", "world"} {
		out, _ = m.Update(FormatEvent("llm_delta", map[string]any{"turn": 1, "text": frag}))
		m = out.(Model)
	}
	if rows := strings.Count(m.transcript.PlainText(), "Hello, world"); rows != 1 {
		t.Fatalf("streamed text should live in one entry, got:\n%s", m.transcript.PlainText())
	}
	// The authoritative final event replaces the streamed entry, not appends.
	out, _ = m.Update(FormatEvent("llm", map[string]any{"turn": 1, "text": "Hello, world!", "tool_calls": []string{}}))
	m = out.(Model)
	if n := strings.Count(m.transcript.PlainText(), "Hello, world!"); n != 1 {
		t.Fatalf("final text appears %d times:\n%s", n, m.transcript.PlainText())
	}
	if m.stream != "" {
		t.Fatalf("stream buffer should reset, got %q", m.stream)
	}
}
