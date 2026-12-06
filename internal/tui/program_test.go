package tui

import (
	"context"
	"io"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

// runProgram drives a real tea.Program (Init included, like the binary)
// with scripted input messages and returns the final model.
func runProgram(t *testing.T, m tea.Model, msgs ...tea.Msg) tea.Model {
	t.Helper()
	pr, pw := io.Pipe() // blocking input, like an idle terminal
	defer pw.Close()
	p := tea.NewProgram(m, tea.WithInput(pr), tea.WithOutput(io.Discard), tea.WithoutSignalHandler())
	done := make(chan tea.Model, 1)
	go func() {
		fm, err := p.Run()
		if err != nil {
			t.Error(err)
		}
		done <- fm
	}()
	time.Sleep(50 * time.Millisecond)
	for _, msg := range msgs {
		p.Send(msg)
		time.Sleep(5 * time.Millisecond)
	}
	select {
	case fm := <-done:
		return fm
	case <-time.After(3 * time.Second):
		p.Kill()
		t.Fatal("program did not exit")
		return nil
	}
}

func typeRunes(s string) []tea.Msg {
	var out []tea.Msg
	for _, r := range s {
		out = append(out, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	}
	return out
}

func TestProgramComposeTypeAndEnter(t *testing.T) {
	msgs := append([]tea.Msg{tea.WindowSizeMsg{Width: 100, Height: 30}}, typeRunes("fix the bug")...)
	msgs = append(msgs, tea.KeyMsg{Type: tea.KeyEnter})
	fm := runProgram(t, NewCompose(context.Background(), nil, nil, ""), msgs...).(ComposeModel)
	if fm.Cancelled() || fm.Task() != "fix the bug" {
		t.Fatalf("typed task not submitted: task=%q status=%q", fm.Task(), fm.status)
	}
}

func key(t tea.KeyType) tea.Msg { return tea.KeyMsg{Type: t} }

func TestProgramComposeFlows(t *testing.T) {
	var msgs []tea.Msg
	msgs = append(msgs, tea.WindowSizeMsg{Width: 120, Height: 36})
	// slash command typed by hand
	msgs = append(msgs, typeRunes("/model qwen")...)
	msgs = append(msgs, key(tea.KeyEnter))
	// console opened, then typing goes straight back to the task box
	msgs = append(msgs, typeRunes("`")...)
	msgs = append(msgs, typeRunes("fix")...)
	// multi-line: ctrl+j inserts newline
	msgs = append(msgs, key(tea.KeyCtrlJ))
	msgs = append(msgs, typeRunes("tests")...)
	// palette opened and closed with esc must not quit
	msgs = append(msgs, key(tea.KeyCtrlP), key(tea.KeyEsc))
	// tab to output and back, then submit
	msgs = append(msgs, key(tea.KeyTab), key(tea.KeyEsc), key(tea.KeyEnter))
	fm := runProgram(t, NewCompose(context.Background(), nil, nil, ""), msgs...).(ComposeModel)
	if fm.Cancelled() {
		t.Fatalf("should not cancel; status=%q", fm.status)
	}
	if fm.State().Model != "qwen" {
		t.Fatalf("model=%q", fm.State().Model)
	}
	if fm.Task() != "fix\ntests" {
		t.Fatalf("task=%q", fm.Task())
	}
}

func TestProgramComposeProviderPicker(t *testing.T) {
	msgs := []tea.Msg{tea.WindowSizeMsg{Width: 100, Height: 30}}
	msgs = append(msgs, typeRunes("/provider")...)
	msgs = append(msgs, key(tea.KeyEnter), key(tea.KeyDown), key(tea.KeyEnter))
	msgs = append(msgs, typeRunes("go")...)
	msgs = append(msgs, key(tea.KeyEnter))
	fm := runProgram(t, NewCompose(context.Background(), nil, nil, ""), msgs...).(ComposeModel)
	if fm.State().Provider != "openrouter" || fm.Task() != "go" {
		t.Fatalf("provider=%q task=%q", fm.State().Provider, fm.Task())
	}
}

func TestProgramComposeQuitKeys(t *testing.T) {
	for _, k := range []tea.KeyType{tea.KeyEsc, tea.KeyCtrlC} {
		fm := runProgram(t, NewCompose(context.Background(), nil, nil, ""), tea.WindowSizeMsg{Width: 80, Height: 24}, key(k)).(ComposeModel)
		if !fm.Cancelled() {
			t.Fatalf("%v should cancel", k)
		}
	}
	msgs := append([]tea.Msg{tea.WindowSizeMsg{Width: 80, Height: 24}}, typeRunes("/exit")...)
	msgs = append(msgs, key(tea.KeyEnter))
	if fm := runProgram(t, NewCompose(context.Background(), nil, nil, ""), msgs...).(ComposeModel); !fm.Cancelled() {
		t.Fatal("/exit should quit")
	}
}

func TestProgramComposeInitialTaskEditable(t *testing.T) {
	msgs := []tea.Msg{tea.WindowSizeMsg{Width: 80, Height: 24}}
	msgs = append(msgs, typeRunes(" now")...)
	msgs = append(msgs, key(tea.KeyEnter))
	fm := runProgram(t, NewCompose(context.Background(), nil, nil, "fix it"), msgs...).(ComposeModel)
	if fm.Task() != "fix it now" {
		t.Fatalf("task=%q", fm.Task())
	}
}

func TestProgramRunScreen(t *testing.T) {
	cancelled := false
	m := NewRunWithInfo(func() { cancelled = true }, "fake", "scripted", "fix")
	msgs := []tea.Msg{
		tea.WindowSizeMsg{Width: 120, Height: 30},
		FormatEvent("tool", map[string]any{"turn": 1, "tool": "write_file", "args": `{"path":"add.go","content":"package add"}`, "result": "wrote add.go (11 bytes)"}),
		typeRunes("]")[0], key(tea.KeyTab), key(tea.KeyRight), key(tea.KeyTab),
		key(tea.KeyPgUp), key(tea.KeyEnd), typeRunes("`")[0], typeRunes("`")[0],
		DoneMsg{Status: "done", Turns: 1, Final: "**fixed**"},
		key(tea.KeyEnter),
	}
	fm := runProgram(t, m, msgs...).(Model)
	if cancelled {
		t.Fatal("finished run must not be cancelled on exit")
	}
	if fm.status != "done" || fm.changes.Len() == 0 {
		t.Fatalf("status=%q changes=%d", fm.status, fm.changes.Len())
	}
	// q during a live run cancels it
	cancelled = false
	runProgram(t, NewRunWithInfo(func() { cancelled = true }, "", "", ""), tea.WindowSizeMsg{Width: 80, Height: 24}, typeRunes("q")[0])
	if !cancelled {
		t.Fatal("q during run should cancel the agent")
	}
}

func TestFormatEventToolNoticesNotCode(t *testing.T) {
	for _, res := range []string{"tool error (read_file): no such file", "loop detected: you repeated", "tool read_file temporarily blocked: x"} {
		ev := FormatEvent("tool", map[string]any{"tool": "read_file", "args": `{"path":"a.go"}`, "result": res})
		if ev.Code != "" {
			t.Fatalf("notice rendered as code: %q", res)
		}
	}
	ev := FormatEvent("tool", map[string]any{"tool": "write_file", "args": `{"path":"a.go","content":"x"}`, "result": "tool error (write_file): denied"})
	if ev.Code != "" {
		t.Fatal("failed write rendered as file content")
	}
	ev = FormatEvent("tool", map[string]any{"tool": "read_file", "args": `{"file":"a.go"}`, "result": "package a"})
	if ev.Path != "a.go" {
		t.Fatal("file alias not honoured")
	}
}

func TestProgramSlashAutocomplete(t *testing.T) {
	// "/st" + enter → runs /status via the suggestion list
	msgs := append([]tea.Msg{tea.WindowSizeMsg{Width: 100, Height: 30}}, typeRunes("/st")...)
	msgs = append(msgs, key(tea.KeyEnter))
	// "/mod" + tab completes to "/model " (first match), then argument + enter
	msgs = append(msgs, typeRunes("/mod")...)
	msgs = append(msgs, key(tea.KeyTab))
	msgs = append(msgs, typeRunes("llama3")...)
	msgs = append(msgs, key(tea.KeyEnter))
	// "/ex" + down/up wraps and still lands on /exit → quits
	msgs = append(msgs, typeRunes("/ex")...)
	msgs = append(msgs, key(tea.KeyDown), key(tea.KeyEnter))
	fm := runProgram(t, NewCompose(context.Background(), nil, nil, ""), msgs...).(ComposeModel)
	if !strings.Contains(fm.output.PlainText(), "SESSION") {
		t.Fatalf("/st should run /status: %q", fm.output.PlainText())
	}
	if fm.State().Model != "llama3" {
		t.Fatalf("tab-complete /model → model=%q", fm.State().Model)
	}
	if !fm.Cancelled() {
		t.Fatal("/ex enter should run /exit")
	}
}
