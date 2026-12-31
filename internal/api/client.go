package api

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/capikit/capiops/internal/app"
	"github.com/capikit/capiops/internal/store"
)

// Client uses the API. Base and HTTP say where it is.
type Client struct {
	Base  string
	HTTP  *http.Client
	Token string // for one on the network
	Agent bool   // an AI agent asks, for who has the token
	// Writing is told, before anything that is not only to read, in which
	// project it is.
	Writing func(project string)
	in      string
	project string
}

// In is a client for the routes of one project, that start after its name.
func (c *Client) In(project string) *Client {
	in := *c
	in.in, in.project = "/projects/"+url.PathEscape(project), project
	return &in
}

func (c *Client) byAgent() *Client {
	if c == nil {
		return nil
	}
	agent := *c
	agent.Agent = true
	return &agent
}

// Local is a client of a handler in this same program: no port, no network.
func Local(h http.Handler) *Client {
	return &Client{Base: "http://capiops", HTTP: &http.Client{Transport: direct{h}}}
}

// Do sends in and reads the answer into out. Both can be nil.
func (c *Client) Do(ctx context.Context, method, path string, in, out any) error {
	var body io.Reader
	if in != nil {
		b, err := json.Marshal(in)
		if err != nil {
			return err
		}
		body = bytes.NewReader(b)
	}
	res, err := c.send(ctx, method, path, body)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if out == nil {
		_, err = io.Copy(io.Discard, res.Body)
		return err
	}
	return json.NewDecoder(res.Body).Decode(out)
}

// Save sends in and writes the file that comes back.
func (c *Client) Save(ctx context.Context, path string, in any, to io.Writer) error {
	b, err := json.Marshal(in)
	if err != nil {
		return err
	}
	res, err := c.send(ctx, http.MethodPost, path, bytes.NewReader(b))
	if err != nil {
		return err
	}
	defer res.Body.Close()
	n, err := io.Copy(to, res.Body)
	if err == nil && strconv.FormatInt(n, 10) != res.Header.Get("Content-Length") {
		err = errors.New("the file did not come whole")
	}
	return err
}

// Upload sends a form with a file at the end, as it is read.
func (c *Client) Upload(ctx context.Context, path string, fields map[string]string, file io.Reader, out any) error {
	pr, pw := io.Pipe()
	defer pr.Close()
	form := multipart.NewWriter(pw)
	go func() {
		err := func() error {
			for name, value := range fields {
				if err := form.WriteField(name, value); err != nil {
					return err
				}
			}
			part, err := form.CreateFormFile("file", "backup")
			if err != nil {
				return err
			}
			if _, err := io.Copy(part, file); err != nil {
				return err
			}
			return form.Close()
		}()
		_ = pw.CloseWithError(err)
	}()
	res, err := c.sendAs(ctx, http.MethodPost, path, form.FormDataContentType(), pr)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	return json.NewDecoder(res.Body).Decode(out)
}

var errCut = errors.New("the API stopped answering in the middle of the execution")

// Follow calls on for each event of a run, until it ends. On a network it
// connects again, because the run goes on without who watches it.
func (c *Client) Follow(ctx context.Context, path string, on func(app.Event)) (*store.Run, error) {
	return c.Watch(ctx, path, on, func(app.Began) {})
}

// Watch is Follow that also tells the step that each host is at.
func (c *Client) Watch(ctx context.Context, path string, on func(app.Event), began func(app.Began)) (*store.Run, error) {
	var last int64
	for tries := 0; ; tries++ {
		before := last
		run, err := c.follow(ctx, fmt.Sprintf("%s?after=%d", path, last), func(e app.Event) {
			last = e.ID
			on(e)
		}, began)
		if last != before {
			tries = 0
		}
		var said *Error
		if err == nil || c.Token == "" || errors.As(err, &said) || ctx.Err() != nil || tries >= 15 {
			return run, err
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(retry):
		}
	}
}

var retry = 2 * time.Second

func (c *Client) follow(ctx context.Context, path string, on func(app.Event), began func(app.Began)) (*store.Run, error) {
	res, err := c.send(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	r := bufio.NewReader(res.Body)
	kind := ""
	for {
		line, err := r.ReadString('\n')
		if err != nil {
			return nil, errCut
		}
		if k, ok := strings.CutPrefix(line, "event: "); ok {
			kind = strings.TrimSpace(k)
			continue
		}
		data, ok := strings.CutPrefix(line, "data: ")
		if !ok {
			continue
		}
		switch kind {
		case "step":
			var e app.Event
			if err := json.Unmarshal([]byte(data), &e); err != nil {
				return nil, err
			}
			on(e)
		case "began":
			var b app.Began
			if err := json.Unmarshal([]byte(data), &b); err != nil {
				return nil, err
			}
			began(b)
		case "end":
			var run store.Run
			return &run, json.Unmarshal([]byte(data), &run)
		case "error":
			var e Error
			return nil, errors.Join(json.Unmarshal([]byte(data), &e), &e)
		}
	}
}

func (c *Client) send(ctx context.Context, method, path string, body io.Reader) (*http.Response, error) {
	return c.sendAs(ctx, method, path, "application/json", body)
}

func (c *Client) sendAs(ctx context.Context, method, path, kind string, body io.Reader) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, method, c.Base+"/api/v1"+c.in+path, body)
	if err != nil {
		return nil, err
	}
	if c.Writing != nil && !reads(req) {
		c.Writing(c.project)
	}
	req.Header.Set("Content-Type", kind)
	if c.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}
	if c.Agent {
		req.Header.Set(AgentHeader, "true")
	}
	res, err := c.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	if res.StatusCode < 300 {
		return res, nil
	}
	defer res.Body.Close()
	e := &Error{Status: res.StatusCode}
	if err := json.NewDecoder(res.Body).Decode(e); err != nil || e.Message == "" {
		return nil, errors.New("the API answered " + res.Status)
	}
	return nil, e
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
	return &http.Response{
		Status: http.StatusText(w.status), StatusCode: w.status, Proto: "HTTP/1.1", ProtoMajor: 1, ProtoMinor: 1,
		Header: w.sent, Body: pr, ContentLength: -1, Request: r,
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
