package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseFullProfile(t *testing.T) {
	text := `# repo profile
provider: deepseek
model: deepseek-chat
base_url: "https://gateway.local/v1"   # local gateway
max_turns: 30
context_tokens: 120000
checker: go test ./...
approve: true
system_append: keep changes small
future_key: ignored
`
	cfg, err := Parse(text)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Provider != "deepseek" || cfg.Model != "deepseek-chat" {
		t.Fatalf("provider/model = %q/%q", cfg.Provider, cfg.Model)
	}
	if cfg.BaseURL != "https://gateway.local/v1" {
		t.Fatalf("base_url = %q (inline comment not stripped?)", cfg.BaseURL)
	}
	if cfg.MaxTurns != 30 || cfg.ContextTokens != 120000 {
		t.Fatalf("numbers = %d/%d", cfg.MaxTurns, cfg.ContextTokens)
	}
	if !cfg.Approve || cfg.Checker != "go test ./..." || cfg.SystemAppend != "keep changes small" {
		t.Fatalf("unexpected config: %+v", cfg)
	}
}

func TestParseQuotedAndComments(t *testing.T) {
	cfg, err := Parse("model: 'qwen3.5-coder:latest'\n# full-line comment\nprovider: ollama\n")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Model != "qwen3.5-coder:latest" {
		t.Fatalf("model = %q", cfg.Model)
	}
	if cfg.Provider != "ollama" {
		t.Fatalf("provider = %q", cfg.Provider)
	}
}

func TestParseInvalidNumber(t *testing.T) {
	if _, err := Parse("max_turns: lots\n"); err == nil {
		t.Fatal("expected an error for a non-numeric max_turns")
	}
}

func TestLoadMissingFileIsZero(t *testing.T) {
	cfg, err := Load(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if cfg != (Config{}) {
		t.Fatalf("missing gif.yaml should give zero config, got %+v", cfg)
	}
}

func TestLoadFromWorkspace(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, FileName), []byte("provider: ollama\nmodel: qwen\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Provider != "ollama" || cfg.Model != "qwen" {
		t.Fatalf("cfg = %+v", cfg)
	}
}
