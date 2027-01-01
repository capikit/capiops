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
	"strings"
	"time"

	"github.com/capikit/capiops/internal/app"
	"github.com/capikit/capiops/internal/store"
)

// Client is the app.API of another capiops, over its REST API. Base and HTTP say
// where it is.
type Client struct {
	Base  string
	HTTP  *http.Client
	Token string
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

// Do sends in and reads the answer into out. Both can be nil. What is of app.API
// has a method, in remote.go: this is for how to come in.
func (c *Client) Do(ctx context.Context, method, path string, in, out any) error {
	res, err := c.send(ctx, method, path, in)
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

// upload sends a form with a file at the end, as it is read.
func (c *Client) upload(ctx context.Context, path string, fields map[string]string, file io.Reader, out any) error {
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

// Follow connects again when the network fails, because the run goes on without
// who watches it.
func (c *Client) Follow(ctx context.Context, project string, id, after int64, on func(app.Event) error, began func(app.Began) error) (*store.Run, error) {
	last, in := after, c.In(project)
	for tries := 0; ; tries++ {
		before := last
		var stopped error // by who watches
		run, err := in.follow(ctx, fmt.Sprintf("/runs/%d/events?after=%d", id, last), func(e app.Event) error {
			last = e.ID
			stopped = on(e)
			return stopped
		}, func(b app.Began) error {
			stopped = began(b)
			return stopped
		})
		if last != before {
			tries = 0
		}
		if err == nil || stopped != nil || app.CodeOf(err) != "" || ctx.Err() != nil || tries >= 15 {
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

func (c *Client) follow(ctx context.Context, path string, on func(app.Event) error, began func(app.Began) error) (*store.Run, error) {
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
			if err := on(e); err != nil {
				return nil, err
			}
		case "began":
			var b app.Began
			if err := json.Unmarshal([]byte(data), &b); err != nil {
				return nil, err
			}
			if err := began(b); err != nil {
				return nil, err
			}
		case "end":
			var run store.Run
			return &run, json.Unmarshal([]byte(data), &run)
		case "error":
			var e app.Error
			return nil, errors.Join(json.Unmarshal([]byte(data), &e), &e)
		}
	}
}

func (c *Client) send(ctx context.Context, method, path string, in any) (*http.Response, error) {
	var body io.Reader
	if in != nil {
		b, err := json.Marshal(in)
		if err != nil {
			return nil, err
		}
		body = bytes.NewReader(b)
	}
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
	if app.IsByAgent(ctx) {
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
	e := new(app.Error)
	if err := json.NewDecoder(res.Body).Decode(e); err != nil || e.Message == "" {
		return nil, errors.New("the API answered " + res.Status)
	}
	return nil, e
}
