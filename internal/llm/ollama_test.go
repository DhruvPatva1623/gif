package llm

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestOllamaNativeToolCall(t *testing.T) {
	var sawTools bool
	mux := http.NewServeMux()
	mux.HandleFunc("/api/chat", func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		sawTools = strings.Contains(string(body), `"write_file"`)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"message": map[string]any{
				"role":    "assistant",
				"content": "",
				"tool_calls": []any{map[string]any{
					"function": map[string]any{
						"name":      "write_file",
						"arguments": map[string]any{"path": "add.go", "content": "package add"},
					},
				}},
			},
			"prompt_eval_count": 42, "eval_count": 7,
		})
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	c := &OllamaClient{BaseURL: srv.URL + "/v1", Model: "qwen2.5:0.5b"}
	resp, err := c.Complete(context.Background(), Request{
		System:   "sys",
		Messages: []Message{{Role: "user", Content: "fix it", Images: []Image{{MediaType: "image/png", DataB64: "QUJD"}}}},
		Tools:    []ToolSchema{{Name: "write_file", Description: "w", Parameters: json.RawMessage(`{"type":"object"}`)}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !sawTools {
		t.Fatal("request did not include tools")
	}
	if len(resp.ToolCalls) != 1 || resp.ToolCalls[0].Name != "write_file" {
		t.Fatalf("tool calls: %+v", resp.ToolCalls)
	}
	if !strings.Contains(string(resp.ToolCalls[0].Args), "add.go") {
		t.Fatalf("args: %s", resp.ToolCalls[0].Args)
	}
	if resp.Usage.TokensIn != 42 || resp.Usage.TokensOut != 7 {
		t.Fatalf("usage: %+v", resp.Usage)
	}
}
