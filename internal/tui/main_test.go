package tui

import (
	"os"
	"path/filepath"
	"testing"
)

// TestMain points preference storage at a temp dir so tests never touch
// the user's real config.
func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "gif-tui-test")
	if err != nil {
		panic(err)
	}
	prefsPath = func() string { return filepath.Join(dir, "tui.json") }
	code := m.Run()
	_ = os.RemoveAll(dir)
	os.Exit(code)
}
