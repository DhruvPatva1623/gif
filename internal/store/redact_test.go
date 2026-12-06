package store

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTranscriptsAreRedacted(t *testing.T) {
	ws := t.TempDir()
	st, err := Open(ws)
	if err != nil {
		t.Fatal(err)
	}
	runID, _ := st.NewRun("task")
	_ = st.Event(runID, "tool", map[string]any{
		"args":   `{"path":"a.txt","content":"api_key=supersecret99 sk-abcdefgh12345678"}`,
		"nested": map[string]any{"auth": "Bearer abcdefghij123456"},
	})
	data, _ := os.ReadFile(filepath.Join(st.RunDir(runID), "events.jsonl"))
	s := string(data)
	for _, secret := range []string{"supersecret99", "sk-abcdefgh", "abcdefghij123456"} {
		if strings.Contains(s, secret) {
			t.Fatalf("secret %q leaked into transcript:\n%s", secret, s)
		}
	}
	if !strings.Contains(s, "***redacted***") {
		t.Fatalf("expected redaction marker:\n%s", s)
	}
}
