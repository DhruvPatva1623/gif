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

// HTTPClient is an OpenAI-compatible chat-completions client. It works with
// OpenAI, DeepSeek, Qwen (compatible-mode), GLM and most other providers via
// BaseURL — the provider-agnostic seam in doc 04. No streaming in v1.
type HTTPClient struct {
	BaseURL string // e.g. https://api.openai.com/v1  (no trailing slash needed)
	APIKey  string
	Model   string
	Headers map[string]string // extra headers (e.g. OpenRouter X-Title)
	Client  *http.Client
}

type oaToolCall struct {
	Function struct {
		Name      string `json:"name"`
		Arguments string `json:"arguments"`
	} `json:"function"`
}

func (c *HTTPClient) Complete(ctx context.Context, req Request) (Response, error) {
	if c.Model == "" {
		return Response{}, fmt.Errorf("llm: no model configured (set GIF_LLM_MODEL)")
	}
	// Messages with images use OpenAI content-parts format:
	// [{type:text,...},{type:image_url,image_url:{url:data:...}}]
	messages := []map[string]any{{"role": "system", "content": req.System}}
	for _, m := range req.Messages {
		if len(m.Images) == 0 {
			messages = append(messages, map[string]any{"role": m.Role, "content": m.Content})
			continue
		}
		parts := []any{map[string]any{"type": "text", "text": m.Content}}
		for _, im := range m.Images {
			parts = append(parts, map[string]any{
				"type":      "image_url",
				"image_url": map[string]any{"url": im.DataURI()},
			})
		}
		messages = append(messages, map[string]any{"role": m.Role, "content": parts})
	}
	var tools []map[string]any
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
	body := map[string]any{
		"model": c.Model, "messages": messages, "temperature": 0,
	}
	if len(tools) > 0 {
		body["tools"] = tools
	}
	payload, _ := json.Marshal(body)
	url := strings.TrimRight(c.BaseURL, "/") + "/chat/completions"
	hctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()
	httpReq, err := http.NewRequestWithContext(hctx, "POST", url, bytes.NewReader(payload))
	if err != nil {
		return Response{}, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	if c.APIKey != "" {
		httpReq.Header.Set("Authorization", "Bearer "+c.APIKey)
	}
	for k, v := range c.Headers {
		httpReq.Header.Set(k, v)
	}
	hc := c.Client
	if hc == nil {
		hc = &http.Client{}
	}
	resp, err := hc.Do(httpReq)
	if err != nil {
		return Response{}, fmt.Errorf("llm request: %w", err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 {
		return Response{}, fmt.Errorf("llm http %d: %s", resp.StatusCode, capStr(string(raw), 500))
	}
	var parsed struct {
		Choices []struct {
			Message struct {
				Content   string       `json:"content"`
				ToolCalls []oaToolCall `json:"tool_calls"`
			} `json:"message"`
		} `json:"choices"`
		Usage struct {
			PromptTokens     int `json:"prompt_tokens"`
			CompletionTokens int `json:"completion_tokens"`
		} `json:"usage"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return Response{}, fmt.Errorf("llm decode: %w", err)
	}
	if len(parsed.Choices) == 0 {
		return Response{}, fmt.Errorf("llm: empty choices")
	}
	m := parsed.Choices[0].Message
	out := Response{
		Text: m.Content,
		Usage: Usage{
			TokensIn:  parsed.Usage.PromptTokens,
			TokensOut: parsed.Usage.CompletionTokens,
		},
	}
	for _, tc := range m.ToolCalls {
		out.ToolCalls = append(out.ToolCalls, ToolCall{
			Name: tc.Function.Name, Args: json.RawMessage(tc.Function.Arguments),
		})
	}
	return out, nil
}

func capStr(s string, n int) string {
	if len(s) > n {
		return s[:n] + "..."
	}
	return s
}
