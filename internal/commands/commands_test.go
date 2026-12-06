package commands

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	name, args, ok := Parse("  /Model llama3.1 ")
	if !ok || name != "model" || args != "llama3.1" {
		t.Fatalf("got %q %q %v", name, args, ok)
	}
	if _, _, ok := Parse("hello"); ok {
		t.Fatal("plain text must not parse as command")
	}
}

func TestExecuteModelProviderStatus(t *testing.T) {
	st := &State{Provider: "openai"}
	res, err := Execute(context.Background(), st, Callbacks{}, "/provider deepseek")
	if err != nil || st.Provider != "deepseek" || !strings.Contains(res.Output, "deepseek") {
		t.Fatalf("provider: %+v err=%v state=%+v", res, err, st)
	}
	res, _ = Execute(context.Background(), st, Callbacks{}, "/model deepseek-chat")
	if st.Model != "deepseek-chat" {
		t.Fatalf("model not set: %+v", res)
	}
	res, _ = Execute(context.Background(), st, Callbacks{}, "/status")
	if !strings.Contains(res.Output, "deepseek-chat") {
		t.Fatalf("status: %s", res.Output)
	}
	res, _ = Execute(context.Background(), st, Callbacks{}, "/bogus")
	if !strings.Contains(res.Output, "unknown command") {
		t.Fatalf("unknown: %s", res.Output)
	}
	res, _ = Execute(context.Background(), st, Callbacks{}, "/exit")
	if !res.Quit {
		t.Fatal("/exit must quit")
	}
}

func TestAttachAndRun(t *testing.T) {
	dir := t.TempDir()
	img := filepath.Join(dir, "shot.png")
	_ = os.WriteFile(img, []byte("x"), 0o644)
	st := &State{}
	res, _ := Execute(context.Background(), st, Callbacks{}, "/attach "+img)
	if len(st.Images) != 1 || !strings.Contains(res.Output, "attached") {
		t.Fatalf("attach: %+v state=%+v", res, st)
	}
	res, _ = Execute(context.Background(), st, Callbacks{}, "/run fix the bug")
	if res.Action != "run" || st.Task != "fix the bug" {
		t.Fatalf("run: %+v state=%+v", res, st)
	}
}
