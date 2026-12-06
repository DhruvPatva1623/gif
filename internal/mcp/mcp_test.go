package mcp

import (
	"context"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/KunjShah95/gif/internal/guard"
	"github.com/KunjShah95/gif/internal/tools"
)

func TestHandleToolsListAndCall(t *testing.T) {
	root := t.TempDir()
	abs, _ := filepath.Abs(root)
	s := &Server{Reg: tools.Registry{Root: abs}, Policy: guard.Policy{Root: abs}}

	init := s.handle(context.Background(), rpcReq{JSONRPC: "2.0", ID: json.RawMessage("1"), Method: "initialize"})
	if !strings.Contains(string(init.Result), "gif-tools") {
		t.Fatalf("initialize result: %s", init.Result)
	}
	list := s.handle(context.Background(), rpcReq{JSONRPC: "2.0", ID: json.RawMessage("2"), Method: "tools/list"})
	if !strings.Contains(string(list.Result), "write_file") {
		t.Fatalf("tools/list missing write_file: %s", list.Result)
	}
	params, _ := json.Marshal(map[string]any{
		"name":      "write_file",
		"arguments": map[string]any{"path": "hello.txt", "content": "via mcp"},
	})
	res := s.handle(context.Background(), rpcReq{JSONRPC: "2.0", ID: json.RawMessage("3"), Method: "tools/call", Params: params})
	if !strings.Contains(string(res.Result), "wrote hello.txt") {
		t.Fatalf("tools/call result: %s", res.Result)
	}
	// Policy inside server: escaping path must be an error result, not a write.
	params, _ = json.Marshal(map[string]any{
		"name":      "write_file",
		"arguments": map[string]any{"path": "../evil.txt", "content": "x"},
	})
	res = s.handle(context.Background(), rpcReq{JSONRPC: "2.0", ID: json.RawMessage("4"), Method: "tools/call", Params: params})
	if !strings.Contains(string(res.Result), "policy") {
		t.Fatalf("escape should be policy-blocked, got: %s", res.Result)
	}
}
