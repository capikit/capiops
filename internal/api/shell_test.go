package api

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/capikit/capiops/internal/app"
	"github.com/capikit/capiops/internal/store"
	"github.com/coder/websocket"
)

type shellCase struct {
	t     *testing.T
	url   string
	owner *Client
}

// newShell has an ssh that is a shell of this computer.
func newShell(t *testing.T, ssh string) shellCase {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "ssh"), []byte("#!/bin/sh\n"+ssh+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))
	h := openHome(t, newProject(t), "")
	srv := httptest.NewServer(Serve(h, Network{Token: "the-owner", Central: true, Log: slog.New(slog.DiscardHandler)}))
	t.Cleanup(srv.Close)
	return shellCase{t, srv.URL, as(srv.URL, "the-owner")}
}

func (c shellCase) user(u User) string {
	c.t.Helper()
	var out Token
	if err := c.owner.Do(c.t.Context(), http.MethodPost, "/users", u, &out); err != nil {
		c.t.Fatal(err)
	}
	return out.Token
}

// open is a terminal, or the status of who was refused.
func (c shellCase) open(host, token, origin string) (*websocket.Conn, int) {
	c.t.Helper()
	head := http.Header{"Authorization": {"Bearer " + token}}
	if origin != "" {
		head.Set("Origin", origin)
	}
	conn, res, err := websocket.Dial(c.t.Context(), c.url+root+"/projects/p/hosts/"+host+"/terminal", &websocket.DialOptions{HTTPHeader: head})
	if err != nil {
		if res == nil {
			c.t.Fatal(err)
		}
		return nil, res.StatusCode
	}
	c.t.Cleanup(func() { _ = conn.CloseNow() })
	if err := conn.Write(c.t.Context(), websocket.MessageText, []byte(`{"rows": 31, "cols": 97}`)); err != nil {
		c.t.Fatal(err)
	}
	return conn, 0
}

// rest is all that the host writes, and how it ended.
func (c shellCase) rest(conn *websocket.Conn) (text string, end ShellEnd) {
	c.t.Helper()
	ctx, done := context.WithTimeout(c.t.Context(), 15*time.Second)
	defer done()
	for {
		kind, data, err := conn.Read(ctx)
		if err != nil {
			c.t.Fatalf("%v after %q", err, text)
		}
		if kind == websocket.MessageText {
			if err := json.Unmarshal(data, &end); err != nil {
				c.t.Fatal(err)
			}
			return text, end
		}
		text += string(data)
	}
}

func (c shellCase) write(conn *websocket.Conn, kind websocket.MessageType, text string) {
	c.t.Helper()
	if err := conn.Write(c.t.Context(), kind, []byte(text)); err != nil {
		c.t.Fatal(err)
	}
}

func TestShell(t *testing.T) {
	c := newShell(t, `echo "$TERM $CAPIOPS_X"; stty size; read a; stty size; echo "got $a"; exit 3`)
	t.Setenv("CAPIOPS_X", "never")
	conn, _ := c.open("a", "the-owner", "")
	c.write(conn, websocket.MessageText, `{"rows": 40, "cols": 120}`)
	c.write(conn, websocket.MessageBinary, "hello\n")
	text, end := c.rest(conn)
	for _, want := range []string{"xterm-256color", "40 120", "got hello"} {
		if !strings.Contains(text, want) {
			t.Errorf("no %q in %q", want, text)
		}
	}
	if strings.Contains(text, "never") || end.Type != "exit" || end.Code != 3.0 {
		t.Errorf("%q %+v", text, end)
	}
	var all []store.Change
	if err := c.owner.Do(t.Context(), http.MethodGet, "/audit", nil, &all); err != nil || all[0].Action != "terminal open" || all[0].Target != "a" {
		t.Errorf("%+v %v", all, err)
	}
	conn, _ = c.open("nope", "the-owner", "")
	if _, end := c.rest(conn); end.Type != "error" || !strings.Contains(end.Message, "unknown host") {
		t.Errorf("%+v", end)
	}
}

func TestShellIsRefused(t *testing.T) {
	c := newShell(t, `echo in; exec sleep 60`)
	in := func(r app.Role, on ...string) []store.Access {
		return []store.Access{{Project: "p", Role: string(r), On: on}}
	}
	var looks Token
	if err := c.owner.Do(t.Context(), http.MethodPost, "/api-keys", NewKey{Name: "looks", ReadOnly: true}, &looks); err != nil {
		t.Fatal(err)
	}
	for name, token := range map[string]string{
		"a viewer":      c.user(User{Name: "v", Access: in(app.Viewer)}),
		"an operator":   c.user(User{Name: "o", Access: in(app.Operator, "a")}),
		"read only key": looks.Token,
	} {
		if _, status := c.open("a", token, ""); status != http.StatusForbidden {
			t.Errorf("%s: %d", name, status)
		}
	}
	if _, status := c.open("a", "the-owner", "https://evil.example"); status != http.StatusForbidden {
		t.Error("the page of another site:", status)
	}
	if _, status := c.open("a", "wrong", ""); status != http.StatusUnauthorized {
		t.Error("a wrong key:", status)
	}

	// Who loses the access, while it is open, leaves.
	defer func(d time.Duration) { recheck = d }(recheck)
	recheck = 50 * time.Millisecond
	conn, _ := c.open("a", c.user(User{Name: "ana", Access: in(app.Admin)}), "")
	if _, data, err := conn.Read(t.Context()); err != nil || !strings.Contains(string(data), "in") {
		t.Fatal(string(data), err)
	}
	if err := c.owner.Do(t.Context(), http.MethodDelete, "/users/ana", nil, nil); err != nil {
		t.Fatal(err)
	}
	if _, end := c.rest(conn); end.Type != "error" {
		t.Errorf("%+v", end)
	}

	// The same for a host that is protected now, and then it does not open.
	conn, _ = c.open("a", "the-owner", "")
	if err := c.owner.Do(t.Context(), http.MethodPut, "/projects/p/settings/approval", Value{"a"}, nil); err != nil {
		t.Fatal(err)
	}
	if _, end := c.rest(conn); !strings.Contains(end.Message, "protected") {
		t.Errorf("%+v", end)
	}
	conn, _ = c.open("a", "the-owner", "")
	if text, end := c.rest(conn); text != "" || !strings.Contains(end.Message, "protected") {
		t.Errorf("%q %+v", text, end)
	}
}

func TestShellUnknownHost(t *testing.T) {
	c := newShell(t, `case "$*" in *StrictHostKeyChecking=yes*) echo "Host key verification failed." >&2;; esac; exit 255`)
	conn, _ := c.open("a", "the-owner", "")
	if _, end := c.rest(conn); end.Code != "unknown_host" {
		t.Errorf("%+v", end)
	}
}

func TestShellIsForgotten(t *testing.T) {
	defer func(d time.Duration) { shellIdle = d }(shellIdle)
	shellIdle = 100 * time.Millisecond
	c := newShell(t, `exec sleep 60`)
	conn, _ := c.open("a", "the-owner", "")
	if _, end := c.rest(conn); !strings.Contains(end.Message, "nothing was typed") {
		t.Errorf("%+v", end)
	}
}
