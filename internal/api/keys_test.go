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
	srv := httptest.NewServer(Serve(h, Network{Token: "the-owner", Central: true, Log: slog.New(slog.DiscardHandler)}))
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
	var out Token
	if err := owner.Do(ctx, http.MethodPost, "/users", User{Name: "joao", Access: can(app.Viewer)}, &out); err != nil {
		t.Fatal(err)
	}
	joao := as(srv.URL, out.Token)
	more := key(joao, NewKey{Name: "does"})
	if have := keys(joao); len(have) != 2 || have[0].Name != "link" || !strings.HasPrefix(out.Token, have[0].Prefix) || have[0].Used == nil {
		t.Errorf("%+v", have)
	}
	mine := keys(owner)
	if len(mine) != 2 {
		t.Errorf("%+v", mine)
	}
	if err := joao.Do(ctx, http.MethodDelete, "/api-keys/1", nil, nil); code(err) != "not_found" {
		t.Errorf("deletes a key of the owner: %v", err)
	}
	if err := secret(more); code(err) != "forbidden" {
		t.Errorf("a key does more than its user: %v", err)
	}
	// Renewing leaves only the new one, and nobody has no name.
	if err := owner.Do(ctx, http.MethodPost, "/users/joao/token", nil, &out); err != nil {
		t.Fatal(err)
	}
	for _, c := range []*Client{joao, more} {
		if err := c.Do(ctx, http.MethodGet, "/auth/me", nil, nil); code(err) != "unauthorized" {
			t.Error(err)
		}
	}
	if err := owner.Do(ctx, http.MethodPost, "/users/nobody/token", nil, nil); code(err) != "not_found" {
		t.Error(err)
	}
	if err := owner.Do(ctx, http.MethodDelete, "/api-keys/2", nil, nil); err != nil {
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
		if strings.Contains(string(b), out.Token) || strings.Contains(string(b), tokenOf(looks)) {
			t.Errorf("%s has a key", f)
		}
	}
}

func TestSessions(t *testing.T) {
	srv, dir := network(t)
	ctx := t.Context()
	owner := as(srv.URL, "the-owner")
	var link Token
	if err := owner.Do(ctx, http.MethodPost, "/users", User{Name: "ana", Access: can(app.Admin)}, &link); err != nil {
		t.Fatal(err)
	}
	me := func(c *Client) (out app.Who, err error) {
		return out, c.Do(ctx, http.MethodGet, "/auth/me", nil, &out)
	}
	login := func(c *Client, token string) error {
		return c.Do(ctx, http.MethodPost, "/auth/login", SignIn{Token: token}, nil)
	}

	own, other := browser(t, srv.URL)
	if _, err := me(own); code(err) != "unauthorized" {
		t.Error(err)
	}
	if err := login(own, "wrong"); code(err) != "unauthorized" {
		t.Error(err)
	}
	if err := login(other, link.Token); code(err) != "csrf" {
		t.Errorf("another site signs somebody in: %v", err)
	}
	if err := login(own, link.Token); err != nil {
		t.Fatal(err)
	}
	if c, err := me(own); err != nil || c.Name != "ana" {
		t.Errorf("%+v %v", c, err)
	}
	// Another site can make the browser ask, with the cookie, but not change.
	if err := other.Do(ctx, http.MethodPut, "/projects/p/settings/forks", Value{Value: "9"}, nil); code(err) != "csrf" {
		t.Error(err)
	}
	if err := other.Do(ctx, http.MethodPost, "/auth/logout", nil, nil); code(err) != "csrf" {
		t.Error(err)
	}
	if err := own.Do(ctx, http.MethodPut, "/projects/p/settings/forks", Value{Value: "9"}, nil); err != nil {
		t.Error(err)
	}

	// The cookie is not the key, and a script cannot read it.
	req, _ := http.NewRequest(http.MethodPost, srv.URL+"/api/v1/auth/login", strings.NewReader(`{"token":"`+link.Token+`"}`))
	req.Header.Set("X-Requested-With", "capiops")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	c := res.Cookies()[0]
	if !c.HttpOnly || c.SameSite != http.SameSiteLaxMode || c.Path != "/api/v1" || c.Expires.IsZero() || strings.Contains(link.Token, c.Value) || !strings.HasPrefix(c.Name, "capiops_session_") {
		t.Errorf("%+v", c)
	}
	b, _ := os.ReadFile(filepath.Join(dir, ".capiops", "home.db-wal"))
	if strings.Contains(string(b), c.Value) {
		t.Error("the database has a session")
	}
	// It does not work as a key.
	if _, err := me(as(srv.URL, c.Value)); code(err) != "unauthorized" {
		t.Error(err)
	}

	// Signing out ends the session itself, not only the cookie.
	copied, _ := browser(t, srv.URL)
	kept := own.HTTP.Transport.(page).jar.Cookies(req.URL)
	if err := own.Do(ctx, http.MethodPost, "/auth/logout", nil, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := me(own); code(err) != "unauthorized" {
		t.Error(err)
	}
	copied.HTTP.Transport.(page).jar.SetCookies(req.URL, kept)
	if len(kept) != 1 {
		t.Error(kept)
	}
	if _, err := me(copied); code(err) != "unauthorized" {
		t.Errorf("a copy of the cookie still works: %v", err)
	}

	// Taking the key back closes the browser, and the token of serve is good
	// for a browser too.
	if err := login(own, link.Token); err != nil {
		t.Fatal(err)
	}
	if err := owner.Do(ctx, http.MethodDelete, "/users/ana", nil, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := me(own); code(err) != "unauthorized" {
		t.Error(err)
	}
	if err := login(own, "the-owner"); err != nil {
		t.Fatal(err)
	}
	if c, err := me(own); err != nil || c.Name != "" || !c.Owner {
		t.Errorf("%+v %v", c, err)
	}
}
