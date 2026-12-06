package mcp

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/KunjShah95/gif/internal/guard"
	"github.com/KunjShah95/gif/internal/llm"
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

func TestHTTPTransportRoundtrip(t *testing.T) {
	srv := newTestServer(t)
	hs := httptest.NewServer(NewHTTPHandler(srv))
	defer hs.Close()

	c, err := DialHTTP(context.Background(), hs.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	listed, err := c.ListTools(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(listed) == 0 {
		t.Fatal("no tools listed over HTTP")
	}
	exec := c.ToolFunc()
	out, err := exec(context.Background(), llm.ToolCall{Name: "write_file", Args: json.RawMessage(`{"path":"h.txt","content":"over http"}`)})
	if err != nil || !strings.Contains(out, "wrote h.txt") {
		t.Fatalf("write over HTTP: out=%q err=%v", out, err)
	}
	// Policy is enforced inside the server for the HTTP transport too.
	out, err = exec(context.Background(), llm.ToolCall{Name: "write_file", Args: json.RawMessage(`{"path":"../escape.txt","content":"x"}`)})
	if err == nil || !strings.Contains(out, "policy") {
		t.Fatalf("escape should be policy-blocked: out=%q err=%v", out, err)
	}
}

func TestHTTPHandlerRejectsGET(t *testing.T) {
	hs := httptest.NewServer(NewHTTPHandler(newTestServer(t)))
	defer hs.Close()
	resp, err := http.Get(hs.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusMethodNotAllowed {
		t.Fatalf("GET status = %d", resp.StatusCode)
	}
}
