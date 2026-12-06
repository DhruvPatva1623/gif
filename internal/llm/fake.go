package llm

import (
	"context"
	"fmt"
)

// Fake is a deterministic, scripted LLMClient for offline tests and demos.
// It replays Responses in order; the last one repeats. No API key, no cost.
type Fake struct {
	Script []Response
	calls  int
}

func (f *Fake) Complete(_ context.Context, req Request) (Response, error) {
	if len(f.Script) == 0 {
		return Response{}, fmt.Errorf("fake: empty script")
	}
	i := f.calls
	if i >= len(f.Script) {
		i = len(f.Script) - 1
	}
	f.calls++
	r := f.Script[i]
	if r.Usage.TokensIn == 0 {
		r.Usage.TokensIn = len(req.System) / 4
	}
	return r, nil
}

// Calls reports how many Complete invocations happened (test assertions).
func (f *Fake) Calls() int { return f.calls }
