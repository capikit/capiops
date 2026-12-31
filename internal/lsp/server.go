// Package lsp is the language server of the project files: it brings the
// package lang to any editor that speaks the Language Server Protocol.
package lsp

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/capikit/capiops/internal/files"
	"github.com/capikit/capiops/internal/lang"
	"github.com/capikit/capiops/internal/project"
	"github.com/capikit/capiops/internal/secret"
	"github.com/capikit/capiops/internal/store"
	"github.com/sourcegraph/jsonrpc2"
)

// quiet is how long the text has to stay still before it is checked.
const quiet = 150 * time.Millisecond

type server struct {
	version string
	root    string // the directory open in the editor
	conn    *jsonrpc2.Conn

	mu       sync.Mutex
	docs     map[string]document
	timers   map[string]*time.Timer
	projects map[string]*store.Store // by folder
	checking sync.Mutex
}

type stream struct {
	io.Reader
	io.WriteCloser
}

// Serve talks to one editor until it says exit or goes away.
func Serve(ctx context.Context, in io.Reader, out io.WriteCloser, version string) error {
	s := &server{version: version, docs: map[string]document{}, timers: map[string]*time.Timer{}, projects: map[string]*store.Store{}}
	ready := make(chan struct{})
	h := jsonrpc2.HandlerWithError(func(ctx context.Context, _ *jsonrpc2.Conn, r *jsonrpc2.Request) (any, error) {
		<-ready
		return s.handle(ctx, r)
	})
	s.conn = jsonrpc2.NewConn(ctx, jsonrpc2.NewBufferedStream(stream{in, out}, jsonrpc2.VSCodeObjectCodec{}), h,
		jsonrpc2.SetLogger(log.New(io.Discard, "", 0)))
	close(ready)
	select {
	case <-s.conn.DisconnectNotify():
	case <-ctx.Done():
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	var err error
	for _, t := range s.timers {
		t.Stop()
	}
	for _, a := range s.projects {
		err = errors.Join(err, a.Close())
	}
	return err
}

func (s *server) handle(ctx context.Context, r *jsonrpc2.Request) (any, error) {
	read := func(into any) error {
		if r.Params == nil {
			return &jsonrpc2.Error{Code: jsonrpc2.CodeInvalidParams, Message: "no parameters"}
		}
		return json.Unmarshal(*r.Params, into)
	}
	switch r.Method {
	case "initialize":
		var p struct {
			Root    string                 `json:"rootUri"`
			Folders []struct{ URI string } `json:"workspaceFolders"`
		}
		if r.Params != nil && json.Unmarshal(*r.Params, &p) == nil {
			if p.Root == "" && len(p.Folders) > 0 {
				p.Root = p.Folders[0].URI
			}
			if u, err := url.Parse(p.Root); err == nil && u.Scheme == "file" {
				s.mu.Lock()
				s.root = u.Path
				s.mu.Unlock()
			}
		}
		return map[string]any{
			"serverInfo": map[string]string{"name": "capiops", "version": s.version},
			"capabilities": map[string]any{
				"positionEncoding":   "utf-16",
				"textDocumentSync":   map[string]any{"openClose": true, "change": 1, "save": true},
				"completionProvider": map[string]any{"triggerCharacters": []string{"$", "{", ".", " ", "-", "/", "|"}},
				"hoverProvider":      true,
				"definitionProvider": true,
			},
		}, nil
	case "initialized", "$/cancelRequest", "$/setTrace", "workspace/didChangeConfiguration", "workspace/didChangeWatchedFiles":
		return nil, nil
	case "shutdown":
		return nil, nil
	case "exit":
		go s.conn.Close()
		return nil, nil
	case "textDocument/didOpen":
		var p openParams
		if err := read(&p); err != nil {
			return nil, err
		}
		s.keep(ctx, p.Document, 0)
		return nil, nil
	case "textDocument/didChange":
		var p changeParams
		if err := read(&p); err != nil || len(p.Changes) == 0 {
			return nil, err
		}
		p.Document.Text = p.Changes[len(p.Changes)-1].Text
		s.keep(ctx, p.Document, quiet)
		return nil, nil
	case "textDocument/didSave":
		// What was saved can fix, or break, the other open files.
		s.mu.Lock()
		defer s.mu.Unlock()
		for uri := range s.docs {
			s.later(ctx, uri, 0)
		}
		return nil, nil
	case "textDocument/didClose":
		var p openParams
		if err := read(&p); err != nil {
			return nil, err
		}
		s.mu.Lock()
		delete(s.docs, p.Document.URI)
		s.mu.Unlock()
		return nil, s.conn.Notify(ctx, "textDocument/publishDiagnostics", diagnosticsParams{URI: p.Document.URI, Diagnostics: []diagnostic{}})
	case "textDocument/completion", "textDocument/hover", "textDocument/definition":
		var p positionParams
		if err := read(&p); err != nil {
			return nil, err
		}
		f := s.file(ctx, p.Document.URI)
		if f == nil || p.Position.Line < 0 || p.Position.Line >= len(f.Lines) {
			return nil, nil
		}
		row, col := p.Position.Line, lang.BytesOf(f.Lines[p.Position.Line], p.Position.Character)
		switch r.Method {
		case "textDocument/completion":
			return complete(f, row, col), nil
		case "textDocument/hover":
			text, from, to := f.Hover(row, col)
			if text == "" {
				return nil, nil
			}
			return hover{Contents: markup{Kind: "markdown", Value: text}, Range: between(f.Lines[row], row, from, to)}, nil
		}
		file, line, ok := f.Definition(row, col)
		if !ok {
			return nil, nil
		}
		return location{URI: uriOf(file), Range: span{Start: position{Line: line}, End: position{Line: line}}}, nil
	}
	if strings.HasPrefix(r.Method, "$/") {
		return nil, nil
	}
	return nil, &jsonrpc2.Error{Code: jsonrpc2.CodeMethodNotFound, Message: "unknown " + r.Method}
}

func (s *server) keep(ctx context.Context, d document, wait time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.docs[d.URI] = d
	s.later(ctx, d.URI, wait)
}

// later checks a document when it is quiet. Who calls holds mu.
func (s *server) later(ctx context.Context, uri string, wait time.Duration) {
	if t := s.timers[uri]; t != nil {
		t.Stop()
	}
	s.timers[uri] = time.AfterFunc(wait, func() { s.check(ctx, uri) })
}

func (s *server) check(ctx context.Context, uri string) {
	s.checking.Lock() // one at a time, so an old answer never comes after a new one
	defer s.checking.Unlock()
	s.mu.Lock()
	d, open := s.docs[uri]
	s.mu.Unlock()
	f := s.file(ctx, uri)
	if !open || f == nil {
		return
	}
	out := []diagnostic{}
	for _, p := range project.Problems(f.Dir, f.Name, d.Text, f.Secrets) {
		row := min(p.Line, len(f.Lines)) - 1
		line := f.Lines[row]
		from := len(line) - len(strings.TrimLeft(line, " "))
		severity := 1
		if p.Warning {
			severity = 2
		}
		out = append(out, diagnostic{
			Range:    between(line, row, from, len(strings.TrimRight(line, " \r"))),
			Severity: severity, Source: "capiops", Message: p.Message, Code: p.Rule,
		})
	}
	_ = s.conn.Notify(ctx, "textDocument/publishDiagnostics", diagnosticsParams{URI: uri, Version: d.Version, Diagnostics: out})
}

// file is an open document that belongs to a project, or nil.
func (s *server) file(ctx context.Context, uri string) *lang.File {
	s.mu.Lock()
	d, ok := s.docs[uri]
	root := s.root
	s.mu.Unlock()
	u, err := url.Parse(uri)
	if !ok || err != nil || u.Scheme != "file" {
		return nil
	}
	dir, err := project.Find(filepath.Dir(u.Path))
	if err != nil && root != "" { // a task from a directory of the settings
		if dir, err = project.Find(root); err == nil && outside(dir, u.Path) {
			return lang.Open(dir, u.Path, d.Text, s.secrets(ctx, dir))
		}
	}
	if err != nil {
		return nil
	}
	name, err := filepath.Rel(dir, u.Path)
	if err != nil {
		return nil
	}
	name = filepath.ToSlash(name)
	// A copy that `cops task edit` opened stands for the real file.
	if rest, ok := strings.CutPrefix(name, files.Private+"/"+files.EditPrefix); ok {
		_, name, _ = strings.Cut(rest, "/")
		if outside(dir, "/"+name) {
			name = "/" + name
		}
	}
	return lang.Open(dir, name, d.Text, s.secrets(ctx, dir))
}

// outside says whether a file is of the project by its settings.
func outside(dir, name string) bool {
	return project.IsTask(dir, name) || project.IsHosts(dir, name) || project.IsModule(dir, name)
}

// secrets are read again each time: the vault can change in a terminal.
func (s *server) secrets(ctx context.Context, dir string) []secret.About {
	s.mu.Lock()
	defer s.mu.Unlock()
	db := s.projects[dir]
	if db == nil {
		path := filepath.Join(dir, files.Private, files.Database)
		if _, err := os.Stat(path); err != nil {
			return nil // nothing was saved yet
		}
		var err error
		if db, err = store.Open(path); err != nil {
			return nil
		}
		s.projects[dir] = db
	}
	all, _ := db.Secrets(ctx)
	out := make([]secret.About, 0, len(all))
	for _, one := range all {
		out = append(out, one.About())
	}
	return out
}

func complete(f *lang.File, row, col int) []completionItem {
	kinds := map[lang.Kind]int{lang.Option: 10, lang.Module: 9, lang.Value: 12, lang.Variable: 6, lang.Host: 18, lang.FileName: 17}
	out := []completionItem{}
	for _, i := range f.Complete(row, col) {
		out = append(out, completionItem{
			Label: i.Label, FilterText: i.Filter, Kind: kinds[i.Kind], Detail: i.Source, Documentation: i.Detail, InsertTextFormat: 2,
			TextEdit: textEdit{Range: between(f.Lines[row], row, col-i.Replace, col+i.After), NewText: i.Insert},
		})
	}
	return out
}

func between(line string, row, from, to int) span {
	return span{Start: position{Line: row, Character: lang.UnitsOf(line, from)}, End: position{Line: row, Character: lang.UnitsOf(line, to)}}
}

func uriOf(path string) string { return (&url.URL{Scheme: "file", Path: path}).String() }
