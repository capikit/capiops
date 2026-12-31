package lsp

import (
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/capikit/capiops/internal/project"
	"github.com/sourcegraph/jsonrpc2"
)

// The way an editor talks: open, get the problems, type, ask and leave.
func TestServe(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "tasks"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "hosts.yaml"), []byte("hosts: {web1: {vars: {porta: 80}}}"), 0o644); err != nil {
		t.Fatal(err)
	}
	inR, inW := io.Pipe()
	outR, outW := io.Pipe()
	ended := make(chan error, 1)
	go func() { ended <- Serve(t.Context(), inR, outW, "teste") }()
	problems := make(chan diagnosticsParams, 10)
	c := jsonrpc2.NewConn(t.Context(), jsonrpc2.NewBufferedStream(stream{outR, inW}, jsonrpc2.VSCodeObjectCodec{}),
		jsonrpc2.HandlerWithError(func(_ context.Context, _ *jsonrpc2.Conn, r *jsonrpc2.Request) (any, error) {
			var p diagnosticsParams
			err := json.Unmarshal(*r.Params, &p)
			problems <- p
			return nil, err
		}))
	next := func() diagnosticsParams {
		select {
		case p := <-problems:
			return p
		case <-time.After(5 * time.Second):
			t.Fatal("no diagnostics")
			return diagnosticsParams{}
		}
	}
	ask := func(method string, params, into any) {
		t.Helper()
		if err := c.Call(t.Context(), method, params, into); err != nil {
			t.Fatal(method, err)
		}
	}
	var hello struct {
		ServerInfo   struct{ Version string }
		Capabilities struct {
			CompletionProvider struct{ TriggerCharacters []string }
		}
	}
	ask("initialize", struct{}{}, &hello)
	if hello.ServerInfo.Version != "teste" || !slices.Contains(hello.Capabilities.CompletionProvider.TriggerCharacters, ".") {
		t.Errorf("%+v", hello)
	}
	uri := uriOf(filepath.Join(dir, "tasks", "t.yaml"))
	if err := c.Notify(t.Context(), "textDocument/didOpen", openParams{document{URI: uri, Version: 1, Text: "- hosts: web1\n  name: t\n  steps:\n    - nada: 1\n"}}); err != nil {
		t.Fatal(err)
	}
	if p := next(); len(p.Diagnostics) != 1 || p.Diagnostics[0].Range.Start != (position{3, 4}) || p.Version != 1 {
		t.Errorf("%+v", p)
	}
	// 😀 is two units for the editor and four bytes here.
	text := "- name: t\n  steps:\n  - run: echo 😀 ${po}\n"
	change := map[string]any{"textDocument": document{URI: uri, Version: 2}, "contentChanges": []any{map[string]string{"text": text}}}
	if err := c.Notify(t.Context(), "textDocument/didChange", change); err != nil {
		t.Fatal(err)
	}
	var items []completionItem
	ask("textDocument/completion", positionParams{document{URI: uri}, position{2, 21}}, &items)
	found := false
	for _, i := range items {
		if i.Label == "${{ porta }}" {
			found = i.TextEdit.Range == span{position{2, 17}, position{2, 22}}
		}
	}
	if !found {
		t.Errorf("%+v", items)
	}
	if p := next(); len(p.Diagnostics) != 0 || p.Version != 2 {
		t.Errorf("%+v", p)
	}
	// The prefix of a module is in what the suggestion replaces.
	change = map[string]any{"textDocument": document{URI: uri, Version: 3}, "contentChanges": []any{map[string]string{"text": "- name: t\n  steps:\n  - name: x\n    core.co\n"}}}
	if err := c.Notify(t.Context(), "textDocument/didChange", change); err != nil {
		t.Fatal(err)
	}
	items = nil
	ask("textDocument/completion", positionParams{document{URI: uri}, position{3, 11}}, &items)
	if len(items) != len(project.BuiltIn()) {
		t.Errorf("only the built-in ones: %+v", items)
	}
	for _, i := range items {
		if !strings.HasPrefix(i.Label, "core.") || !strings.HasPrefix(i.TextEdit.NewText, i.Label+":") || i.Detail != "built in" || i.TextEdit.Range != (span{position{3, 4}, position{3, 11}}) {
			t.Errorf("%+v", i)
		}
	}
	next()
	ask("shutdown", nil, &struct{}{})
	if err := c.Notify(t.Context(), "exit", nil); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-ended:
		if err != nil {
			t.Error(err)
		}
	case <-time.After(5 * time.Second):
		t.Error("it did not leave")
	}
}
