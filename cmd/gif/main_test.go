package main

import "testing"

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
