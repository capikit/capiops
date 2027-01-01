package api

import (
	"cmp"
	"context"
	"io"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/capikit/capiops/internal/app"
	"github.com/capikit/capiops/internal/store"
)

// New gives every route to the owner, without the door of Serve.
func New(h *app.Home) http.Handler { return newServer(h, slog.New(slog.DiscardHandler)).router }

// Local is a client of a handler in this same program: no port, no network.
func Local(h http.Handler) *Client {
	return &Client{Base: "http://capiops", HTTP: &http.Client{Transport: direct{h}}}
}

// direct calls the handler instead of a server. The answer goes through a
// pipe, so events arrive as they are written.
type direct struct{ handler http.Handler }

func (d direct) RoundTrip(r *http.Request) (*http.Response, error) {
	if r.Body == nil {
		r = r.Clone(r.Context())
		r.Body = http.NoBody
	}
	pr, pw := io.Pipe()
	w := &pipeWriter{header: http.Header{}, pipe: pw, ready: make(chan struct{})}
	go func() {
		d.handler.ServeHTTP(w, r)
		w.WriteHeader(http.StatusOK)
		_ = pw.Close()
	}()
	select {
	case <-w.ready:
	case <-r.Context().Done():
		_ = pr.Close()
		return nil, r.Context().Err()
	}
	size, err := strconv.ParseInt(w.sent.Get("Content-Length"), 10, 64)
	if err != nil {
		size = -1
	}
	return &http.Response{
		Status: http.StatusText(w.status), StatusCode: w.status, Proto: "HTTP/1.1", ProtoMajor: 1, ProtoMinor: 1,
		Header: w.sent, Body: pr, ContentLength: size, Request: r,
	}, nil
}

type pipeWriter struct {
	header, sent http.Header
	pipe         *io.PipeWriter
	ready        chan struct{}
	status       int
}

func (w *pipeWriter) Header() http.Header { return w.header }

func (w *pipeWriter) WriteHeader(status int) {
	if w.status == 0 {
		w.status, w.sent = status, w.header.Clone()
		close(w.ready)
	}
}

func (w *pipeWriter) Write(p []byte) (int, error) {
	w.WriteHeader(http.StatusOK)
	return w.pipe.Write(p)
}

func (w *pipeWriter) Flush() { w.WriteHeader(http.StatusOK) }

// byAgent says of itself that an AI agent asks, as the tools do.
func (c *Client) byAgent() *Client {
	agent := *c
	agent.HTTP = &http.Client{Transport: marked{c.HTTP.Transport}}
	return &agent
}

type marked struct{ next http.RoundTripper }

func (m marked) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	r.Header.Set(AgentHeader, "true")
	return cmp.Or(m.next, http.DefaultTransport).RoundTrip(r)
}

func (c *Client) save(ctx context.Context, in NewBackup, to io.Writer) error {
	b, err := c.Backup(ctx, in.Password, in.Project)
	if err != nil {
		return err
	}
	return b.SaveTo(to)
}

func (c *Client) seen(ctx context.Context, available bool) (all []app.Module, unseen, err error) {
	return app.SeenModules(ctx, c, c.project, available)
}

// see is Follow, for who only looks at the events.
func (c *Client) see(ctx context.Context, project, id string, on func(app.Event)) (*store.Run, error) {
	n, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return nil, err
	}
	return c.Follow(ctx, project, n, 0, func(e app.Event) error { on(e); return nil }, func(app.Began) error { return nil })
}
