package helper

import (
	"context"
	"io"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/sourcegraph/jsonrpc2"

	"github.com/capikit/capiops/internal/proto"
)

// The step says nothing for longer than the silence. It is stopped only when the
// controller, which said that it is there, says it no more.
func TestSilence(t *testing.T) {
	before := silence
	silence = 600 * time.Millisecond
	t.Cleanup(func() { silence = before })
	for name, x := range map[string]struct {
		says   int
		ends   bool
		module bool // a program that stayed on the host, and not a script
	}{"it goes on saying": {1000, true, false}, "it stopped saying": {1, false, false}, "an older one, that never says": {0, true, false},
		"a module, and it goes on saying": {1000, true, true}, "a module, and it stopped saying": {1, false, true}} {
		t.Run(name, func(t *testing.T) {
			mark := filepath.Join(t.TempDir(), "ended")
			step, kept := proto.Step{ID: 1, Name: "quiet", Module: "run", Run: &proto.Run{Script: "sleep 2; touch " + mark}}, t.TempDir()
			if x.module {
				sum, _ := put(t, kept, "#!/bin/sh\nsleep 2; touch "+mark+"\necho '{\"jsonrpc\":\"2.0\",\"id\":1,\"result\":{\"changed\":true}}'\n")
				step = proto.Step{ID: 1, Name: "quiet", Module: "module.quiet", Exec: &proto.Exec{Programs: map[string]string{runtime.GOARCH: sum}, Env: map[string]string{"x": "1"}}}
			}
			fromC, toH := io.Pipe()
			fromH, toC := io.Pipe()
			over := make(chan struct{})
			go func() { Serve(fromC, toC, t.TempDir(), kept); close(over) }()
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			quiet := jsonrpc2.SetLogger(log.New(io.Discard, "", 0))
			answer := jsonrpc2.HandlerWithError(func(context.Context, *jsonrpc2.Conn, *jsonrpc2.Request) (any, error) { return struct{}{}, nil })
			rpc := jsonrpc2.NewConn(ctx, jsonrpc2.NewPlainObjectStream(stream{fromH, toH}), answer, quiet)
			plan := proto.Plan{Steps: []proto.Step{step}}
			go func() { _ = rpc.Call(ctx, proto.MethodRun, plan, &struct{}{}) }()
			go func() {
				for range x.says {
					if rpc.Notify(ctx, proto.MethodAlive, struct{}{}) != nil {
						return
					}
					time.Sleep(100 * time.Millisecond)
				}
			}()
			select {
			case <-over:
				if x.ends {
					t.Error("it gave up")
				}
			case <-time.After(3 * time.Second):
				if !x.ends {
					t.Error("it is still there")
				}
			}
			if _, err := os.Stat(mark); (err == nil) != x.ends {
				t.Errorf("the step: %v", err)
			}
		})
	}
}
