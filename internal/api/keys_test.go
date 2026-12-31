package api

import (
	"log/slog"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/capikit/capiops/internal/app"
	"github.com/capikit/capiops/internal/store"
)

func network(t *testing.T) (*httptest.Server, string) {
	t.Helper()
	dir := newProject(t)
	h := openHome(t, dir, "")
	srv := httptest.NewServer(Serve(withOwner(t, h), Network{Log: slog.New(slog.DiscardHandler)}))
	t.Cleanup(func() { srv.Close() })
	return srv, h.Dir
}

// page is a browser: it keeps cookies and, as the interface does, sends the
// header. Without it, it is a page of another site.
type page struct {
	jar    http.CookieJar
	header string
}

func (p page) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	if p.header != "" {
		r.Header.Set("X-Requested-With", p.header)
		r.Header.Set("Origin", r.URL.Scheme+"://"+r.URL.Host)
	}
	for _, c := range p.jar.Cookies(r.URL) {
		r.AddCookie(c)
	}
	res, err := http.DefaultTransport.RoundTrip(r)
	if err == nil {
		p.jar.SetCookies(r.URL, res.Cookies())
	}
	return res, err
}

func browser(t *testing.T, url string) (own, other *Client) {
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	return &Client{Base: url, HTTP: &http.Client{Transport: page{jar, "capiops"}}}, &Client{Base: url, HTTP: &http.Client{Transport: page{jar, ""}}}
}

func TestKeys(t *testing.T) {
	srv, dir := network(t)
	ctx := t.Context()
	owner := as(srv.URL, "the-owner")
	key := func(c *Client, k NewKey) *Client {
		t.Helper()
		var out Token
		if err := c.Do(ctx, http.MethodPost, "/api-keys", k, &out); err != nil {
			t.Fatal(err)
		}
		if !strings.HasPrefix(out.Token, "cops_") {
			t.Error(out.Token)
		}
		return as(srv.URL, out.Token)
	}
	keys := func(c *Client) (out []store.Key) {
		t.Helper()
		if err := c.Do(ctx, http.MethodGet, "/api-keys", nil, &out); err != nil {
			t.Fatal(err)
		}
		return out
	}

	looks, does := key(owner, NewKey{Name: "looks", ReadOnly: true}), key(owner, NewKey{Name: "does"})
	secret := func(c *Client) error {
		return c.Do(ctx, http.MethodPut, "/projects/p/settings/forks", Value{Value: "9"}, nil)
	}
	var me app.Who
	if err := looks.Do(ctx, http.MethodGet, "/auth/me", nil, &me); err != nil || !me.ReadOnly || !me.Owner {
		t.Errorf("%+v %v", me, err)
	}
	if err := secret(does); err != nil {
		t.Error(err)
	}
	// A key that only looks changes nothing, in any route, nor makes another key.
	for _, e := range endpoints {
		if e.Method == http.MethodGet || e.Access == public {
			continue
		}
		path := strings.NewReplacer("{project}", "p", "{id}", "1", "{name}", "x", "*", "x").Replace(e.Path)
		if err := looks.Do(ctx, e.Method, path, struct{}{}, nil); code(err) != "read_only" {
			t.Errorf("%s: %v", e.route(), err)
		}
	}
	for name, k := range map[string]NewKey{"taken": {Name: "does"}, "bad": {Name: "A b"}, "empty": {}} {
		if err := owner.Do(ctx, http.MethodPost, "/api-keys", k, nil); code(err) != "invalid" && code(err) != "exists" {
			t.Errorf("%s: %v", name, err)
		}
	}

	// Each one has theirs, and does not reach the ones of others.
	first := newUser(t, owner, User{Name: "joao", Access: can(app.Viewer)})
	joao := as(srv.URL, first)
	more := key(joao, NewKey{Name: "does"})
	if have := keys(joao); len(have) != 2 || have[0].Name != "laptop" || !strings.HasPrefix(first, have[0].Prefix) || have[0].Used == nil {
		t.Errorf("%+v", have)
	}
	mine := keys(owner)
	if len(mine) != 3 { // with the one that opened this test
		t.Errorf("%+v", mine)
	}
	if err := joao.Do(ctx, http.MethodDelete, "/api-keys/1", nil, nil); code(err) != "not_found" {
		t.Errorf("deletes a key of the owner: %v", err)
	}
	if err := secret(more); code(err) != "forbidden" {
		t.Errorf("a key does more than its user: %v", err)
	}
	// Another invitation ends all of them, and there is none for nobody.
	if err := owner.Do(ctx, http.MethodPost, "/users/joao/invitation", nil, nil); err != nil {
		t.Fatal(err)
	}
	for _, c := range []*Client{joao, more} {
		if err := c.Do(ctx, http.MethodGet, "/auth/me", nil, nil); code(err) != "unauthorized" {
			t.Error(err)
		}
	}
	if err := owner.Do(ctx, http.MethodPost, "/users/nobody/invitation", nil, nil); code(err) != "not_found" {
		t.Error(err)
	}
	if err := owner.Do(ctx, http.MethodDelete, "/api-keys/3", nil, nil); err != nil {
		t.Error(err)
	}
	if err := does.Do(ctx, http.MethodGet, "/auth/me", nil, nil); code(err) != "unauthorized" {
		t.Error(err)
	}
	if err := looks.Do(ctx, http.MethodGet, "/auth/me", nil, nil); err != nil {
		t.Error(err)
	}
	for _, f := range []string{"home.db", "home.db-wal"} {
		b, _ := os.ReadFile(filepath.Join(dir, ".capiops", f))
		if strings.Contains(string(b), first) || strings.Contains(string(b), tokenOf(looks)) {
			t.Errorf("%s has a key", f)
		}
	}
}
