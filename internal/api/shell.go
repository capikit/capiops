package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os/exec"
	"sync"
	"time"

	"github.com/capikit/capiops/internal/app"
	"github.com/coder/websocket"
	"github.com/creack/pty"
)

var (
	// shellIdle closes a terminal where nobody types, so that a forgotten tab does
	// not keep a host open.
	shellIdle = 30 * time.Minute
	// pingEvery is less than the time that a proxy waits for a quiet connection.
	pingEvery = 30 * time.Second
)

// Window is the size of a terminal.
type Window struct {
	Rows uint16 `json:"rows"`
	Cols uint16 `json:"cols"`
}

func (w Window) size() *pty.Winsize {
	if w.Rows == 0 || w.Cols == 0 {
		w = Window{Rows: 24, Cols: 80}
	}
	return &pty.Winsize{Rows: w.Rows, Cols: w.Cols}
}

// ShellEnd is the last message of a terminal: how it ended, or why it did not open.
type ShellEnd struct {
	Type    string `json:"type"` // exit or error
	Code    any    `json:"code"` // the number of ssh, or the code of the error
	Message string `json:"message,omitempty"`
}

func (s *server) shell() {
	s.handle("GET "+inProject+"/hosts/{host}/terminal", func(w http.ResponseWriter, r *http.Request) {
		a := at(r)
		// It is a GET, and even so it is not reading.
		if caller(r).In(a.Name).ReadOnly {
			s.fail(w, r, errReadOnly)
			return
		}
		// Accept refuses the page of another site: the browser sends the cookie with
		// any WebSocket, and only the Origin says who opened it.
		conn, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		defer conn.CloseNow()
		end := s.join(r, conn, a, param(r, "host"))
		text, _ := json.Marshal(end)
		ctx, done := context.WithTimeout(context.WithoutCancel(r.Context()), 5*time.Second)
		defer done()
		_ = conn.Write(ctx, websocket.MessageText, text)
		_ = conn.Close(websocket.StatusNormalClosure, "")
	})
}

// join puts a host and a WebSocket together until one of them ends.
func (s *server) join(r *http.Request, conn *websocket.Conn, a *app.App, host string) ShellEnd {
	failed := func(err error) ShellEnd {
		e := errorOf(err)
		return ShellEnd{Type: "error", Code: e.Code, Message: e.Message}
	}
	ctx, stop := context.WithCancelCause(r.Context())
	defer stop(nil)
	var size Window
	first, done := context.WithTimeout(ctx, 10*time.Second)
	kind, text, err := conn.Read(first)
	done()
	if err != nil || kind != websocket.MessageText || json.Unmarshal(text, &size) != nil {
		return failed(app.Invalid(errors.New("the first message is the size of the terminal")))
	}
	cmd, way, err := a.Shell(ctx, host)
	if err != nil {
		return failed(err)
	}
	defer way.Close()
	tty, err := pty.StartWithSize(cmd, size.size())
	if errors.Is(err, exec.ErrNotFound) {
		err = app.Invalid(errors.New("the computer of capiops does not have the ssh program"))
	}
	if err != nil {
		return failed(err)
	}
	defer tty.Close()
	way.Started(cmd.Process)

	forgotten := shellIdle
	idle := time.AfterFunc(forgotten, func() { stop(errors.New("closed, because nothing was typed for a long time")) })
	defer idle.Stop()
	// The WebSocket closes with the context that it is given, and the reason still
	// has to go through it. Only one that takes nothing anymore is cut.
	wire := r.Context()
	defer context.AfterFunc(ctx, func() { time.AfterFunc(10*time.Second, func() { _ = conn.CloseNow() }) })()
	go func() { // what is typed
		for {
			kind, data, err := conn.Read(wire)
			if err != nil {
				stop(err)
				return
			}
			idle.Reset(forgotten)
			if kind == websocket.MessageBinary {
				if _, err := tty.Write(data); err != nil {
					return // it ended, and the reading of the host says how
				}
			} else if json.Unmarshal(data, &size) == nil {
				_ = pty.Setsize(tty, size.size())
			}
		}
	}()
	var looking sync.WaitGroup
	defer looking.Wait()
	defer stop(nil)
	looking.Go(func() { // whether they still can
		still := s.still(r, app.Admin, a)
		look, ping := time.NewTicker(recheck), time.NewTicker(pingEvery)
		defer look.Stop()
		defer ping.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-look.C:
				err := still()
				if err == nil {
					_, err = a.MayOpen(ctx, host)
				}
				if err != nil {
					stop(err)
					return
				}
			case <-ping.C:
				wait, done := context.WithTimeout(wire, pingEvery)
				err := conn.Ping(wait)
				done()
				// One that is only slow to answer is still there.
				if err != nil && !errors.Is(err, context.DeadlineExceeded) {
					stop(err)
					return
				}
			}
		}
	})

	var last []byte // for the reason, when ssh itself gives up
	some := make([]byte, 32<<10)
	for {
		n, err := tty.Read(some)
		if n > 0 {
			last = append(last, some[:n]...)
			last = last[max(0, len(last)-1024):]
			if err := conn.Write(wire, websocket.MessageBinary, some[:n]); err != nil {
				stop(err)
				break
			}
		}
		if err != nil { // the other side of the terminal is closed
			break
		}
	}
	tty.Close() // a host that is still there is told that the person left
	err = cmd.Wait()
	if why := context.Cause(ctx); why != nil {
		return failed(app.Invalid(why))
	}
	code := cmd.ProcessState.ExitCode()
	if code == 255 && bytes.Contains(last, []byte("Host key verification failed")) {
		return ShellEnd{Type: "error", Code: "unknown_host", Message: "nobody confirmed the identity of " + host + " yet, or it is not the same anymore: check it in the page of the host"}
	}
	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) {
		return failed(err)
	}
	return ShellEnd{Type: "exit", Code: code}
}
