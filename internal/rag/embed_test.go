package rag

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fakeEmbedder maps keyword groups to dimensions so semantic similarity is
// deterministic and testable without a model server.
type fakeEmbedder struct{ calls int }

func (f *fakeEmbedder) Model() string { return "fake-embed" }

func (f *fakeEmbedder) Embed(_ context.Context, texts []string) ([][]float32, error) {
	f.calls++
	groups := [][]string{
		{"math", "add", "sum", "total", "calculate", "number", "cube", "square"},
		{"greet", "hello", "string", "text", "farewell"},
		{"file", "read", "write", "path"},
	}
	out := make([][]float32, 0, len(texts))
	for _, text := range texts {
		low := strings.ToLower(text)
		v := make([]float32, len(groups))
		for i, words := range groups {
			for _, w := range words {
				if strings.Contains(low, w) {
					v[i]++
				}
			}
		}
		out = append(out, v)
	}
	return out, nil
}

func TestBuildWithEmbedderHybridQuery(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{
		"math.go":  "package demo\n\nfunc Add(a, b int) int { return a + b }\n",
		"greet.go": "package demo\n\nfunc Greet(s string) string { return \"hello \" + s }\n",
		"notes.md": "unrelated zzz\n",
	}
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	emb := &fakeEmbedder{}
	ix, err := BuildWithEmbedder(dir, emb)
	if err != nil {
		t.Fatal(err)
	}
	if ix.EmbedError != "" {
		t.Fatalf("embed error: %s", ix.EmbedError)
	}
	if len(ix.Embeddings) != len(files) {
		t.Fatalf("embeddings for %d files, want %d", len(ix.Embeddings), len(files))
	}
	// These words appear in no file: only the embedding can rank math.go.
	pack := ix.Query("calculate the total number", 4000)
	if !strings.Contains(pack, "math.go") {
		t.Fatalf("hybrid query missed the semantically-matching file:\n%s", pack)
	}
	if !strings.Contains(pack, "hybrid") {
		t.Fatalf("expected the hybrid ranking header:\n%s", pack)
	}
}

func TestLexicalUnchangedWithoutEmbedder(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.go"), []byte("package a\nfunc Sum() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	ix, err := BuildWithEmbedder(dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(ix.Embeddings) != 0 {
		t.Fatalf("no embedder should mean no embeddings, got %d", len(ix.Embeddings))
	}
	if pack := ix.Query("Sum", 2000); !strings.Contains(pack, "a.go") {
		t.Fatalf("lexical query broke:\n%s", pack)
	}
}

func TestOllamaEmbedderNative(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/embed" {
			t.Errorf("path = %s", r.URL.Path)
		}
		var req struct {
			Model string   `json:"model"`
			Input []string `json:"input"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		if req.Model != "bge-m3" || len(req.Input) != 2 {
			t.Errorf("request = %+v", req)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"embeddings": [][]float32{{1, 0}, {0, 1}}})
	}))
	defer srv.Close()
	e := &OllamaEmbedder{BaseURL: srv.URL, ModelID: "bge-m3"}
	got, err := e.Embed(context.Background(), []string{"a", "b"})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0][0] != 1 || got[1][1] != 1 {
		t.Fatalf("vectors = %v", got)
	}
}

func TestOllamaEmbedderFallsBackToV1(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/embed":
			http.NotFound(w, r)
		case "/v1/embeddings":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": []map[string]any{{"embedding": []float32{0.5, 0.5}}},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	e := &OllamaEmbedder{BaseURL: srv.URL + "/v1", ModelID: "bge-m3"}
	got, err := e.Embed(context.Background(), []string{"a"})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0][0] != 0.5 {
		t.Fatalf("vectors = %v", got)
	}
}

func TestEmbedderFromEnv(t *testing.T) {
	t.Setenv("GIF_EMBED_MODEL", "")
	if EmbedderFromEnv() != nil {
		t.Fatal("no model should mean no embedder")
	}
	t.Setenv("GIF_EMBED_MODEL", "bge-m3")
	t.Setenv("GIF_EMBED_BASE_URL", "")
	t.Setenv("OLLAMA_HOST", "127.0.0.1:11434")
	e := EmbedderFromEnv()
	if e == nil || e.Model() != "bge-m3" {
		t.Fatalf("embedder = %+v", e)
	}
	oe, ok := e.(*OllamaEmbedder)
	if !ok || oe.BaseURL != "http://127.0.0.1:11434" {
		t.Fatalf("base = %+v", e)
	}
}

func TestCosineAndNormalize(t *testing.T) {
	a := normalize([]float32{3, 4})
	if a[0] != 0.6 || a[1] != 0.8 {
		t.Fatalf("normalize = %v", a)
	}
	if got := cosine([]float32{1, 0}, []float32{1, 0}); got != 1 {
		t.Fatalf("cosine identical = %v", got)
	}
	if got := cosine([]float32{1, 0}, []float32{0, 1}); got != 0 {
		t.Fatalf("cosine orthogonal = %v", got)
	}
	if got := cosine([]float32{1}, []float32{1, 0}); got != 0 {
		t.Fatalf("cosine mismatched dims = %v", got)
	}
}
