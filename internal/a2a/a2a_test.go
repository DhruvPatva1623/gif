package a2a

import (
	"context"
	"net/http/httptest"
	"testing"
)

func TestCardAndDelegateRoundtrip(t *testing.T) {
	card := Card{ProtocolVersion: "0.1", Name: "gif-test", URL: "http://example.invalid", Skills: []Skill{{Name: "coding"}}}
	srv := httptest.NewServer(NewHandler(card, func(_ context.Context, id, task string) (Result, error) {
		return Result{TaskID: id, Status: "completed", Summary: "did: " + task}, nil
	}))
	defer srv.Close()

	got, err := FetchCard(context.Background(), srv.URL)
	if err != nil || got.Name != "gif-test" || len(got.Skills) != 1 {
		t.Fatalf("card=%+v err=%v", got, err)
	}
	res, err := Delegate(context.Background(), srv.URL, "t-1", "fix the bug")
	if err != nil || res.Status != "completed" || res.TaskID != "t-1" {
		t.Fatalf("delegate=%+v err=%v", res, err)
	}
}

func TestDelegateStream(t *testing.T) {
	card := Card{ProtocolVersion: "0.1", Name: "gif-test", URL: "http://example.invalid", Skills: []Skill{{Name: "coding"}}}
	srv := httptest.NewServer(NewHandler(card, func(_ context.Context, id, task string) (Result, error) {
		return Result{TaskID: id, Status: "completed", Summary: "streamed: " + task}, nil
	}))
	defer srv.Close()

	var events []string
	res, err := DelegateStream(context.Background(), srv.URL, "t-2", "do it", func(ev StreamEvent) error {
		events = append(events, ev.Event)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.TaskID != "t-2" || res.Status != "completed" || res.Summary != "streamed: do it" {
		t.Fatalf("result = %+v", res)
	}
	if len(events) < 2 || events[0] != "task" || events[len(events)-1] != "result" {
		t.Fatalf("events = %v", events)
	}
}

func TestDelegateStreamErrorBecomesResult(t *testing.T) {
	card := Card{ProtocolVersion: "0.1", Name: "gif-test", URL: "http://example.invalid"}
	srv := httptest.NewServer(NewHandler(card, func(_ context.Context, id, _ string) (Result, error) {
		return Result{}, context.DeadlineExceeded
	}))
	defer srv.Close()
	res, err := DelegateStream(context.Background(), srv.URL, "t-3", "x", nil)
	if err != nil {
		t.Fatal(err)
	}
	if res.Status != "failed" || res.Summary == "" {
		t.Fatalf("result = %+v", res)
	}
}
