// LSP context for code_context (issue #8): when gopls is installed and the
// workspace is a Go module, workspace symbol search feeds extra candidates
// into the same ranked context pack. Everything degrades gracefully: no
// gopls, no go.mod, or GIF_LSP=off -> the lexical/hybrid ranking is unchanged.
package rag

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// lspSymbolQuery is a variable so tests can stub the LSP without a gopls binary.
var lspSymbolQuery = goplsSymbolQuery

var goplsLine = regexp.MustCompile(`^(\S+\.go):(\d+):(\d+)`)

// goplsSymbolQuery runs `gopls workspace_symbol <query>` in root. It returns
// (nil, nil) when gopls/Go module context is unavailable.
func goplsSymbolQuery(ctx context.Context, root, query string) ([]Symbol, error) {
	if strings.EqualFold(os.Getenv("GIF_LSP"), "off") {
		return nil, nil
	}
	if strings.TrimSpace(query) == "" {
		return nil, nil
	}
	if _, err := exec.LookPath("gopls"); err != nil {
		return nil, nil
	}
	if _, err := os.Stat(filepath.Join(root, "go.mod")); err != nil {
		return nil, nil
	}
	cctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	cmd := exec.CommandContext(cctx, "gopls", "workspace_symbol", query)
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		return nil, err // best effort: caller keeps lexical results
	}
	return parseGoplsSymbols(root, string(out)), nil
}

// parseGoplsSymbols reads gopls output lines such as
// "internal/llm/http.go:71:6-10: Complete" into workspace-relative symbols.
func parseGoplsSymbols(root, out string) []Symbol {
	var syms []Symbol
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		m := goplsLine.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		path := m[1]
		if abs, err := filepath.Abs(path); err == nil {
			if rel, err := filepath.Rel(root, abs); err == nil && !strings.HasPrefix(rel, "..") {
				path = rel
			}
		}
		lineNo, _ := strconv.Atoi(m[2])
		name := ""
		if i := strings.LastIndex(line, ": "); i >= 0 {
			name = strings.TrimSpace(line[i+2:])
			name = strings.TrimPrefix(name, "func ")
			name = strings.TrimPrefix(name, "type ")
		}
		syms = append(syms, Symbol{Name: name, Kind: "lsp", Path: filepath.ToSlash(path), Line: lineNo})
	}
	return syms
}
