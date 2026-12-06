package agent

import (
	"context"
	"fmt"
	"testing"

	"github.com/KunjShah95/gif/internal/llm"
)

func TestParseSteps(t *testing.T) {
	if got := ParseSteps(`here: ["read add.go", "fix it"]`, "task"); len(got) != 2 || got[1] != "fix it" {
		t.Fatalf("json steps: %v", got)
	}
	if got := ParseSteps("- read file\n2. write fix\n", "task"); len(got) != 2 {
		t.Fatalf("list steps: %v", got)
	}
	if got := ParseSteps("no steps here", "my task"); len(got) != 1 || got[0] != "my task" {
		t.Fatalf("fallback: %v", got)
	}
}

func TestRunPlanExecutesStepsAndStopsOnFailure(t *testing.T) {
	planner := &llm.Fake{Script: []llm.Response{{Text: `["step one", "step two", "step three"]`}}}
	var ran []string
	exec := func(_ context.Context, brief string, idx int) (Result, error) {
		ran = append(ran, brief)
		if idx == 1 {
			return Result{Status: StatusPartial, Turns: 3, Note: "tests still fail"}, nil
		}
		return Result{Status: StatusDone, Turns: 2, Final: fmt.Sprintf("did %d", idx)}, nil
	}
	out, err := RunPlan(context.Background(), planner, "big task", exec, nil)
	if err != nil {
		t.Fatal(err)
	}
	if out.Status != StatusPartial || out.CompletedAt != 1 || len(ran) != 2 {
		t.Fatalf("out=%+v ran=%v", out, ran)
	}
	if len(out.Steps) != 3 {
		t.Fatalf("steps=%v", out.Steps)
	}
}
