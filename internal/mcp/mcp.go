// Package mcp implements a minimal, dependency-free MCP (Model Context
// Protocol) client and server over stdio (newline-delimited JSON-RPC 2.0):
// initialize, tools/list, tools/call, ping. The server exposes the same
// coding tools as the native registry, itself behind the policy guard.
package mcp

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os/exec"
	"strings"
	"sync"

	"github.com/KunjShah95/gif/internal/guard"
	"github.com/KunjShah95/gif/internal/llm"
	"github.com/KunjShah95/gif/internal/tools"
)

type rpcReq struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type rpcResp struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

// ---- Server ----

type Server struct {
	Reg    tools.Registry
	Policy guard.Policy
}

func (s *Server) handle(ctx context.Context, req rpcReq) rpcResp {
	resp := rpcResp{JSONRPC: "2.0", ID: req.ID}
	switch req.Method {
	case "initialize":
		resp.Result = json.RawMessage(`{"protocolVersion":"2024-11-05","capabilities":{"tools":{}},"serverInfo":{"name":"gif-tools","version":"0.1.0"}}`)
	case "ping":
		resp.Result = json.RawMessage(`{}`)
	case "tools/list":
		b, _ := json.Marshal(map[string]any{"tools": tools.Schemas()})
		resp.Result = b
	case "tools/call":
		var p struct {
			Name      string          `json:"name"`
			Arguments json.RawMessage `json:"arguments"`
		}
		if err := json.Unmarshal(req.Params, &p); err != nil {
			resp.Error = &struct {
				Code    int    `json:"code"`
				Message string `json:"message"`
			}{-32602, err.Error()}
			break
		}
		// Policy gate inside the server too (defence in depth): destructive
		// Ask decisions deny here — interactive approval lives client-side.
		dec, reason := s.Policy.Check(p.Name, p.Arguments)
		if dec != guard.Allow {
			b, _ := json.Marshal(map[string]any{
				"content": []map[string]any{{"type": "text", "text": fmt.Sprintf("policy %s: %s", dec, reason)}},
				"isError": true,
			})
			resp.Result = b
			break
		}
		out, err := s.Reg.Call(ctx, llm.ToolCall{Name: p.Name, Args: p.Arguments})
		isErr := err != nil
		if isErr {
			out = out + "\n" + err.Error()
		}
		b, _ := json.Marshal(map[string]any{
			"content": []map[string]any{{"type": "text", "text": out}},
			"isError": isErr,
		})
		resp.Result = b
	default:
		resp.Error = &struct {
			Code    int    `json:"code"`
			Message string `json:"message"`
		}{-32601, "method not found: " + req.Method}
	}
	return resp
}

// Serve runs the stdio loop until stdin closes. Logs must go to stderr —
// stdout is the protocol channel.
func (s *Server) Serve(ctx context.Context, in io.Reader, out io.Writer) error {
	sc := bufio.NewScanner(in)
	sc.Buffer(make([]byte, 1024*1024), 4*1024*1024)
	enc := json.NewEncoder(out)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		var req rpcReq
		if err := json.Unmarshal([]byte(line), &req); err != nil {
			continue
		}
		if err := enc.Encode(s.handle(ctx, req)); err != nil {
			return err
		}
	}
	return nil
}

// ---- Client (subprocess) ----

type Client struct {
	cmd   *exec.Cmd
	enc   *json.Encoder
	lines chan []byte
	next  int
	mu    sync.Mutex
}

func Dial(ctx context.Context, exe string, args ...string) (*Client, error) {
	cmd := exec.CommandContext(ctx, exe, args...)
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	cmd.Stderr = nil
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	c := &Client{cmd: cmd, enc: json.NewEncoder(stdin), lines: make(chan []byte, 64), next: 1}
	go func() {
		sc := bufio.NewScanner(stdout)
		sc.Buffer(make([]byte, 1024*1024), 8*1024*1024)
		for sc.Scan() {
			b := append([]byte(nil), sc.Bytes()...)
			c.lines <- b
		}
		close(c.lines)
	}()
	if _, err := c.call("initialize", map[string]any{}); err != nil {
		_ = cmd.Process.Kill()
		return nil, fmt.Errorf("mcp initialize: %w", err)
	}
	return c, nil
}

func (c *Client) call(method string, params any) (json.RawMessage, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	id := c.next
	c.next++
	p, _ := json.Marshal(params)
	req := rpcReq{JSONRPC: "2.0", ID: json.RawMessage(fmt.Sprint(id)), Method: method, Params: p}
	if err := c.enc.Encode(req); err != nil {
		return nil, err
	}
	for line := range c.lines {
		var r rpcResp
		if json.Unmarshal(line, &r) != nil {
			continue
		}
		var got int
		_ = json.Unmarshal(r.ID, &got)
		if got != id {
			continue
		}
		if r.Error != nil {
			return nil, fmt.Errorf("mcp %s error %d: %s", method, r.Error.Code, r.Error.Message)
		}
		return r.Result, nil
	}
	return nil, fmt.Errorf("mcp: server closed connection during %s", method)
}

func (c *Client) ListTools(ctx context.Context) ([]llm.ToolSchema, error) {
	raw, err := c.call("tools/list", map[string]any{})
	if err != nil {
		return nil, err
	}
	var parsed struct {
		Tools []llm.ToolSchema `json:"tools"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return nil, err
	}
	return parsed.Tools, nil
}

// ToolFunc adapts the MCP client to the agent loop's tool interface.
func (c *Client) ToolFunc() func(ctx context.Context, call llm.ToolCall) (string, error) {
	return func(ctx context.Context, call llm.ToolCall) (string, error) {
		var args json.RawMessage = call.Args
		if len(args) == 0 {
			args = json.RawMessage(`{}`)
		}
		raw, err := c.call("tools/call", map[string]any{"name": call.Name, "arguments": args})
		if err != nil {
			return "", err
		}
		var parsed struct {
			Content []struct {
				Text string `json:"text"`
			} `json:"content"`
			IsError bool `json:"isError"`
		}
		if err := json.Unmarshal(raw, &parsed); err != nil {
			return "", err
		}
		var sb strings.Builder
		for _, item := range parsed.Content {
			sb.WriteString(item.Text)
			sb.WriteString("\n")
		}
		out := strings.TrimRight(sb.String(), "\n")
		if parsed.IsError {
			return out, fmt.Errorf("%s", out)
		}
		return out, nil
	}
}

func (c *Client) Close() error {
	if c.cmd == nil || c.cmd.Process == nil {
		return nil
	}
	_ = c.cmd.Process.Kill()
	return c.cmd.Wait()
}
