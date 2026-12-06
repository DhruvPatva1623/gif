package llm

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func testMux() *httptest.Server {
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/models", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"data": []map[string]any{{"id": "should-not-be-used-via-tags"}}})
	})
	mux.HandleFunc("/models", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"data": []map[string]any{{"id": "m-a"}, {"id": "m-b"}}})
	})
	mux.HandleFunc("/api/tags", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"models": []map[string]any{{"name": "qwen2.5:0.5b"}, {"name": "ornith-1.5:9b"}}})
	})
	return httptest.NewServer(mux)
}

func TestListModelsGeneric(t *testing.T) {
	srv := testMux()
	defer srv.Close()
	t.Setenv("GIF_LLM_BASE_URL", srv.URL)
	models, err := ListModels(context.Background(), "custom")
	if err != nil || len(models) != 2 || models[0] != "m-a" {
		t.Fatalf("models=%v err=%v", models, err)
	}
}

func TestListModelsForOllamaUsesTags(t *testing.T) {
	srv := testMux()
	defer srv.Close()
	t.Setenv("GIF_LLM_BASE_URL", srv.URL+"/v1")
	models, err := ListModelsFor(context.Background(), "ollama")
	if err != nil || len(models) != 2 || !strings.Contains(models[1], "ornith") {
		t.Fatalf("ollama models=%v err=%v", models, err)
	}
}

func TestOllamaBases(t *testing.T) {
	cases := map[string]string{
		"localhost:11434":         "http://localhost:11434/v1",
		"http://myhost:11434":     "http://myhost:11434/v1",
		"http://myhost:11434/v1":  "http://myhost:11434/v1",
		"http://myhost:11434/v1/": "http://myhost:11434/v1",
		"":                        "http://localhost:11434/v1",
	}
	for in, want := range cases {
		compat, native, err := ollamaBases(in)
		if err != nil || compat != want {
			t.Errorf("ollamaBases(%q)=%q native=%q err=%v want compat %q", in, compat, native, err, want)
		}
	}
}
