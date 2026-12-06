package llm

import (
	"strings"
	"testing"
)

func TestProvidersRegistry(t *testing.T) {
	seen := map[string]bool{}
	for _, p := range Providers {
		if p.Name == "" || p.Label == "" || p.Region == "" {
			t.Errorf("provider missing name/label/region: %+v", p)
		}
		if seen[p.Name] {
			t.Errorf("duplicate provider name %q", p.Name)
		}
		seen[p.Name] = true
		if p.KeyNeeded && len(p.KeyEnvs) == 0 {
			t.Errorf("%s needs a key but declares no KeyEnvs", p.Name)
		}
		if p.Name != "custom" && p.BaseURL == "" && len(p.EndpointEnvs) == 0 {
			t.Errorf("%s has neither BaseURL nor EndpointEnvs", p.Name)
		}
	}
	for _, want := range []string{"openai", "anthropic", "google", "xai", "mistral", "deepseek", "qwen", "glm", "kimi", "sarvam", "ollama", "azure", "together", "fireworks", "perplexity", "github", "huggingface", "vllm"} {
		if !seen[want] {
			t.Errorf("registry missing provider %q", want)
		}
	}
}

func TestProviderAliases(t *testing.T) {
	cases := map[string]string{
		"gpt": "openai", "claude": "anthropic", "gemini": "google", "grok": "xai",
		"local": "ollama", "hf": "huggingface", "azure-openai": "azure",
		"llama.cpp": "llamacpp", "lm-studio": "lmstudio",
	}
	for in, want := range cases {
		p, ok := Lookup(in)
		if !ok || p.Name != want {
			t.Errorf("Lookup(%q) = %q, %v; want %q", in, p.Name, ok, want)
		}
	}
}

func TestXAIEndpoint(t *testing.T) {
	p, ok := Lookup("xai")
	if !ok {
		t.Fatal("xai not found")
	}
	if p.BaseURL != "https://api.x.ai/v1" {
		t.Fatalf("xai base = %q; the Grok API lives at https://api.x.ai/v1", p.BaseURL)
	}
}

func TestResolveClientBaseOverride(t *testing.T) {
	t.Setenv("GIF_LLM_BASE_URL", "http://gateway.test/v1")
	t.Setenv("GIF_LLM_API_KEY", "k")
	c, _, err := ResolveClient("openai", "m")
	if err != nil {
		t.Fatal(err)
	}
	if c.BaseURL != "http://gateway.test/v1" {
		t.Fatalf("base = %q", c.BaseURL)
	}
}

func TestResolveClientAzure(t *testing.T) {
	t.Setenv("GIF_LLM_BASE_URL", "")
	t.Setenv("GIF_LLM_API_KEY", "")
	t.Setenv("AZURE_OPENAI_ENDPOINT", "https://res.openai.azure.com/")
	t.Setenv("AZURE_OPENAI_API_KEY", "azure-secret")
	c, p, err := ResolveClient("azure", "my-deployment")
	if err != nil {
		t.Fatal(err)
	}
	if p.Name != "azure" {
		t.Fatalf("provider = %q", p.Name)
	}
	if want := "https://res.openai.azure.com/openai/v1"; c.BaseURL != want {
		t.Fatalf("base = %q, want %q", c.BaseURL, want)
	}
	if got := c.Headers["api-key"]; got != "azure-secret" {
		t.Fatalf("api-key header = %q", got)
	}
	if c.APIKey != "" {
		t.Fatalf("azure must not also send Authorization: Bearer (APIKey=%q)", c.APIKey)
	}
}

func TestResolveClientMissingKey(t *testing.T) {
	t.Setenv("GIF_LLM_BASE_URL", "")
	t.Setenv("GIF_LLM_API_KEY", "")
	t.Setenv("OPENAI_API_KEY", "")
	if _, _, err := ResolveClient("openai", "m"); err == nil {
		t.Fatal("expected an error when no key is set")
	} else if !strings.Contains(err.Error(), "OPENAI_API_KEY") {
		t.Fatalf("error should name the env var: %v", err)
	}
}

func TestResolveClientLocalNeedsNoKey(t *testing.T) {
	t.Setenv("GIF_LLM_BASE_URL", "")
	t.Setenv("GIF_LLM_API_KEY", "")
	t.Setenv("OLLAMA_HOST", "")
	c, _, err := ResolveClient("ollama", "qwen")
	if err != nil {
		t.Fatal(err)
	}
	if c.BaseURL != "http://localhost:11434/v1" {
		t.Fatalf("base = %q", c.BaseURL)
	}
}
