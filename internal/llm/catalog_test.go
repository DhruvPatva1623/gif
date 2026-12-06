package llm

import "testing"

func TestCatalogLookup(t *testing.T) {
	m, ok := CatalogLookup("openai", "gpt-4o")
	if !ok || !m.ToolCall || !m.Vision || m.Context != 128000 {
		t.Fatalf("gpt-4o: %+v ok=%v", m, ok)
	}
	m, ok = CatalogLookup("deepseek", "deepseek-chat")
	if !ok || m.CostIn <= 0 || !m.ToolCall {
		t.Fatalf("deepseek-chat: %+v ok=%v", m, ok)
	}
	m, ok = CatalogLookup("qwen", "qwen3-coder-plus")
	if !ok || !m.ToolCall || m.Context != 262144 {
		t.Fatalf("qwen3-coder-plus via rule: %+v ok=%v", m, ok)
	}
	m, ok = CatalogLookup("ollama", "bge-m3:latest")
	if !ok || m.ToolCall {
		t.Fatalf("embedding model must not claim tool calling: %+v ok=%v", m, ok)
	}
	if _, ok := CatalogLookup("openai", "zzz-unknown-9"); ok {
		t.Fatal("unknown model should not match")
	}
	if s := (ModelInfo{Context: 1048576}).ContextStr(); s != "1M" {
		t.Fatalf("context str: %q", s)
	}
	if s := (ModelInfo{Context: 128000}).ContextStr(); s != "128k" {
		t.Fatalf("context str: %q", s)
	}
	if m, ok := CatalogLookup("ollama", "hf.co/LiquidAI/LFM3-1.7B-GGUF:Q4_K_M"); !ok || !m.ToolCall || m.Context != 262144 {
		t.Fatalf("liquid lfm lookup: %+v ok=%v", m, ok)
	}
}
