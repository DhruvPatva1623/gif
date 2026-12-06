package main

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/KunjShah95/gif/internal/guard"
	"github.com/KunjShah95/gif/internal/llm"
	"github.com/KunjShah95/gif/internal/store"
)

// Permanent end-to-end harness test: scripted fake LLM fixes the buggy
// demo repo through policy-gated tools, checker (go test ./...) verifies.
func TestEvalDemoFixadd(t *testing.T) {
	ok, turns, status, err := evalOne("demo-fixadd", "../../evals/tasks/demo-fixadd", false, false)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatalf("demo-fixadd failed: status=%s turns=%d", status, turns)
	}
}

// A policy Ask decision must go through the interactive approver when one is
// wired (TUI), and a denial must never execute the tool.
func TestGatedUsesApprovalCallback(t *testing.T) {
	root := t.TempDir()
	st, err := store.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	runID, err := st.NewRun("approval test")
	if err != nil {
		t.Fatal(err)
	}
	pol := guard.Policy{Root: root}
	call := llm.ToolCall{Name: "run_command", Args: json.RawMessage(`{"command":"curl https://example.com"}`)}

	var asked bool
	executed := false
	exec := func(context.Context, llm.ToolCall) (string, error) {
		executed = true
		return "executed", nil
	}

	// Approve: callback is asked and the tool runs.
	fn := gated(runID, st, pol, root, false, func(tool, reason, args string) bool {
		asked = true
		if tool != "run_command" || reason == "" {
			t.Errorf("approver got tool=%q reason=%q", tool, reason)
		}
		return true
	}, exec)
	out, err := fn(context.Background(), call)
	if err != nil || !asked || !executed || out != "executed" {
		t.Fatalf("approve path: out=%q err=%v asked=%v executed=%v", out, err, asked, executed)
	}

	// Deny: callback is asked, the tool must not run.
	asked, executed = false, false
	fn = gated(runID, st, pol, root, false, func(string, string, string) bool {
		asked = true
		return false
	}, exec)
	out, err = fn(context.Background(), call)
	if err != nil || !asked || executed {
		t.Fatalf("deny path: out=%q err=%v asked=%v executed=%v", out, err, asked, executed)
	}
	if !strings.Contains(out, "denied") {
		t.Fatalf("denial should be reported to the model, got %q", out)
	}
}
