package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// OllamaClient talks to Ollama's native /api/chat endpoint. This matters:
// small local models often fail to emit OpenAI-style tool_calls through the
// /v1 compat layer, while Ollama's native chat template handles tool
// formatting reliably (verified live against local models, see doc 15).
type OllamaClient struct {
	BaseURL string // compat base (…/11434/v1) or native (…/11434) — both accepted
	Model   string
}

func (c *OllamaClient) nativeBase() string {
	_, native, err := ollamaBases(c.BaseURL)
	if err != nil {
		return strings.TrimRight(c.BaseURL, "/")
	}
	return native
}

type oaMsg struct {
	Role    string   `json:"role"`
	Content string   `json:"content"`
	Images  []string `json:"images,omitempty"`
}

func (c *OllamaClient) Complete(ctx context.Context, req Request) (Response, error) {
	if c.Model == "" {
		return Response{}, fmt.Errorf("ollama: no model configured (gif models -provider ollama)")
	}
	msgs := []oaMsg{{Role: "system", Content: req.System}}
	for _, m := range req.Messages {
		om := oaMsg{Role: m.Role, Content: m.Content}
		for _, im := range m.Images {
			om.Images = append(om.Images, im.DataB64)
		}
		msgs = append(msgs, om)
	}
	body := map[string]any{
		"model":    c.Model,
		"messages": msgs,
		"stream":   false,
		"options":  map[string]any{"temperature": 0},
	}
	if len(req.Tools) > 0 {
		var tools []any
		for _, t := range req.Tools {
			tools = append(tools, map[string]any{
				"type": "function",
				"function": map[string]any{
					"name":        t.Name,
					"description": t.Description,
					"parameters":  t.Parameters,
				},
			})
		}
		body["tools"] = tools
	}
	payload, _ := json.Marshal(body)
	hctx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()
	httpReq, err := http.NewRequestWithContext(hctx, "POST", c.nativeBase()+"/api/chat", bytes.NewReader(payload))
	if err != nil {
		return Response{}, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	resp, err := (&http.Client{}).Do(httpReq)
	if err != nil {
		return Response{}, fmt.Errorf("ollama chat %s: %w (is `ollama serve` running?)", c.nativeBase(), err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 {
		return Response{}, fmt.Errorf("ollama http %d: %s", resp.StatusCode, capStr(string(raw), 500))
	}
	var parsed struct {
		Message struct {
			Content   string `json:"content"`
			ToolCalls []struct {
				Function struct {
					Name      string          `json:"name"`
					Arguments json.RawMessage `json:"arguments"`
				} `json:"function"`
			} `json:"tool_calls"`
		} `json:"message"`
		PromptEvalCount int `json:"prompt_eval_count"`
		EvalCount       int `json:"eval_count"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return Response{}, fmt.Errorf("ollama decode: %w", err)
	}
	out := Response{
		Text: parsed.Message.Content,
		Usage: Usage{
			TokensIn:  parsed.PromptEvalCount,
			TokensOut: parsed.EvalCount,
		},
	}
	for _, tc := range parsed.Message.ToolCalls {
		args := tc.Function.Arguments
		if len(args) == 0 {
			args = json.RawMessage(`{}`)
		}
		out.ToolCalls = append(out.ToolCalls, ToolCall{Name: tc.Function.Name, Args: args})
	}
	return out, nil
}
