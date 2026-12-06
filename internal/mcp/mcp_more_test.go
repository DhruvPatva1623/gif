package mcp

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/KunjShah95/gif/internal/guard"
	"github.com/KunjShah95/gif/internal/tools"
)

func newTestServer(t *testing.T) *Server {
	t.Helper()
	root := t.TempDir()
	abs, _ := filepath.Abs(root)
	return &Server{Reg: tools.Registry{Root: abs}, Policy: guard.Policy{Root: abs}}
}

func TestServerPingAndUnknownMethod(t *testing.T) {
	s := newTestServer(t)
	ping := s.handle(context.Background(), rpcReq{JSONRPC: "2.0", ID: json.RawMessage("1"), Method: "ping"})
	if string(ping.Result) != "{}" || ping.Error != nil {
		t.Fatalf("ping = %+v", ping)
	}
	bad := s.handle(context.Background(), rpcReq{JSONRPC: "2.0", ID: json.RawMessage("2"), Method: "nope"})
	if bad.Error == nil || bad.Error.Code != -32601 {
		t.Fatalf("unknown method = %+v", bad)
	}
}

func TestServerBadToolParams(t *testing.T) {
	s := newTestServer(t)
	res := s.handle(context.Background(), rpcReq{JSONRPC: "2.0", ID: json.RawMessage("1"), Method: "tools/call", Params: json.RawMessage(`"not-an-object"`)})
	if res.Error == nil || res.Error.Code != -32602 {
		t.Fatalf("bad params = %+v", res)
	}
}

func TestServeLoop(t *testing.T) {
	s := newTestServer(t)
	in := strings.NewReader(
		`{"jsonrpc":"2.0","id":1,"method":"initialize"}` + "\n" +
			"\n" + // blank lines are ignored
			`{"jsonrpc":"2.0","id":2,"method":"ping"}` + "\n" +
			`not json` + "\n",
	)
	var out bytes.Buffer
	if err := s.Serve(context.Background(), in, &out); err != nil {
		t.Fatal(err)
	}
	sc := bufio.NewScanner(&out)
	var methods []string
	for sc.Scan() {
		var r rpcResp
		if err := json.Unmarshal(sc.Bytes(), &r); err != nil {
			t.Fatalf("bad response line %q: %v", sc.Text(), err)
		}
		methods = append(methods, string(r.ID))
	}
	if len(methods) != 2 || methods[0] != "1" || methods[1] != "2" {
		t.Fatalf("responses = %v", methods)
	}
}
