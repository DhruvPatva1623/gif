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
