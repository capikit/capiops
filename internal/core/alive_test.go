package core

import (
	"context"
	"io"
	"log"
	"testing"
	"time"

	"github.com/sourcegraph/jsonrpc2"

	"github.com/capikit/capiops/internal/proto"
)

func TestSayAlive(t *testing.T) {
	fromC, toH := io.Pipe()
	fromH, toC := io.Pipe()
	heard := make(chan string, 1)
	quiet := jsonrpc2.SetLogger(log.New(io.Discard, "", 0))
	note := jsonrpc2.HandlerWithError(func(_ context.Context, _ *jsonrpc2.Conn, r *jsonrpc2.Request) (any, error) {
		heard <- r.Method
		return nil, nil
	})
	host := jsonrpc2.NewConn(t.Context(), jsonrpc2.NewPlainObjectStream(stream{fromC, toC}), note, quiet)
	defer host.Close()
	rpc := jsonrpc2.NewConn(t.Context(), jsonrpc2.NewPlainObjectStream(stream{fromH, toH}), note, quiet)
	defer rpc.Close()
	done, over := make(chan struct{}), make(chan struct{})
	go func() { sayAlive(t.Context(), rpc, done); close(over) }()
	select {
	case m := <-heard:
		if m != proto.MethodAlive {
			t.Error(m)
		}
	case <-time.After(5 * time.Second):
		t.Error("it says nothing")
	}
	close(done)
	select {
	case <-over:
	case <-time.After(5 * time.Second):
		t.Error("it goes on after the end")
	}
	if proto.Gone < 4*proto.Alive {
		t.Error("one that is lost would be enough to stop a host")
	}
}
