package api

import (
	"bytes"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/capikit/capiops/internal/app"
	"github.com/capikit/capiops/internal/store"
)

const goodPassword = "a good password"

// registered makes ana the owner.
func registered(t *testing.T, h *app.Home) {
	t.Helper()
	h.Central = true
	_, code, err := h.OwnerCode(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if err := h.Register(t.Context(), store.User{Name: "ana"}, code, goodPassword); err != nil {
		t.Fatal(err)
	}
}

type signCase struct {
	t   *testing.T
	h   *app.Home
	srv *httptest.Server
	log *bytes.Buffer
}

// newSignCase is a server as a real one, without any token.
func newSignCase(t *testing.T) *signCase {
	t.Helper()
	least := leastWrong
	leastWrong = 0
	c := &signCase{t: t, h: openHome(t, newProject(t), ""), log: &bytes.Buffer{}}
	c.srv = httptest.NewServer(Serve(c.h, Network{Version: "v9", Log: slog.New(slog.NewTextHandler(c.log, &slog.HandlerOptions{Level: slog.LevelDebug}))}))
	t.Cleanup(func() { c.srv.Close(); leastWrong = least })
	return c
}

func (c *signCase) page() *Client { own, _ := browser(c.t, c.srv.URL); return own }

func (c *signCase) code() string {
	c.t.Helper()
	_, code, err := c.h.OwnerCode(c.t.Context())
	if err != nil {
		c.t.Fatal(err)
	}
	return code
}

func (c *signCase) post(p *Client, path string, in any) error {
	return p.Do(c.t.Context(), http.MethodPost, path, in, nil)
}

func (c *signCase) in(name, password string) *Client {
	c.t.Helper()
	p := c.page()
	if err := c.post(p, "/auth/login", SignIn{Name: name, Password: password}); err != nil {
		c.t.Fatal(err)
	}
	return p
}

func (c *signCase) me(p *Client) (out app.Me, err error) {
	return out, p.Do(c.t.Context(), http.MethodGet, "/auth/me", nil, &out)
}

func (c *signCase) is(err error, want string) {
	c.t.Helper()
	if code(err) != want {
		c.t.Errorf("%v (%s), not %s", err, code(err), want)
	}
}

// Only who has the code of the terminal takes a new server, and only once.
func TestRegister(t *testing.T) {
	c := newSignCase(t)
	state := func() (s SetupState) {
		if err := c.page().Do(t.Context(), http.MethodGet, "/setup", nil, &s); err != nil {
			t.Error(err)
		}
		return s
	}
	if s := state(); !s.Needed || !s.Secure {
		t.Errorf("%+v", s)
	}
	good := Setup{Name: "Ana ", Password: goodPassword}
	try := func(code string) error { x := good; x.Code = code; return c.post(c.page(), "/setup", x) }
	c.is(try("AAAA-AAAA-AAAA-AAAA"), "wrong_code") // before there is any
	c.is(c.post(c.page(), "/auth/login", SignIn{Name: "ana", Password: goodPassword}), "needs_setup")
	c.is(c.post(c.page(), "/auth/invitation", Accept{Name: "ana", Code: "x", Password: goodPassword}), "needs_setup")

	before := c.code()
	code := c.code()
	c.is(try(before), "wrong_code")
	// A mistake in the form is not a wrong code, and says where it is.
	for field, x := range map[string]Setup{"name": {Code: code, Name: "Not a name", Password: goodPassword}, "email": {Code: code, Name: "ana", Email: "ana", Password: goodPassword}, "password": {Code: code, Name: "ana", Password: "short"}} {
		var e *app.Error
		if err := c.post(c.page(), "/setup", x); !errors.As(err, &e) || e.Code != "invalid" || e.Field != field {
			t.Errorf("%s: %+v", field, err)
		}
	}
	// Many at once make only one.
	var all sync.WaitGroup
	results := make([]error, 6)
	pages := make([]*Client, 6)
	for i := range results {
		pages[i] = c.page()
		all.Go(func() {
			results[i] = c.post(pages[i], "/setup", Setup{Code: strings.ToLower(strings.ReplaceAll(code, "-", " ")), Name: "ana", Password: goodPassword})
		})
	}
	all.Wait()
	made := 0
	for i, err := range results {
		if err == nil {
			made++
			if me, err := c.me(pages[i]); err != nil || me.Name != "ana" || !me.Owner {
				t.Errorf("%+v %v", me, err)
			}
		}
	}
	if made != 1 {
		t.Errorf("%d administrators: %v", made, results)
	}
	if s := state(); s.Needed {
		t.Error("it is still open")
	}
	c.is(try(code), "already_setup")
	users, err := c.h.Store.Users(t.Context())
	if err != nil || len(users) != 1 || !users[0].Owner {
		t.Errorf("%+v %v", users, err)
	}
	if strings.Contains(c.log.String(), code) || strings.Contains(c.log.String(), goodPassword) {
		t.Error("the log has the code or the password")
	}
}

// After some wrong codes, from anywhere, the good one is not good anymore.
func TestTooManyWrongCodes(t *testing.T) {
	c := newSignCase(t)
	code := c.code()
	for range 10 {
		c.is(c.post(c.page(), "/setup", Setup{Code: "AAAA-AAAA-AAAA-AAAA", Name: "ana", Password: goodPassword}), "wrong_code")
	}
	c.is(c.post(c.page(), "/setup", Setup{Code: code, Name: "ana", Password: goodPassword}), "wrong_code")
	if err := c.post(c.page(), "/setup", Setup{Code: c.code(), Name: "ana", Password: goodPassword}); err != nil {
		t.Error(err)
	}
}

// Another site, another address and a connection that anybody can read do not
// get to send a password, whatever a proxy header says.
func TestWhereAPasswordComesFrom(t *testing.T) {
	c := newSignCase(t)
	registered(t, c.h)
	h := c.srv.Config.Handler
	for name, x := range map[string]struct {
		from, host, origin, site string
		tls, noHeader            bool
		want                     string
	}{
		"this computer":                 {from: "127.0.0.1", host: "127.0.0.1:7070", origin: "http://127.0.0.1:7070"},
		"localhost, in a tunnel":        {from: "127.0.0.1", host: "localhost:7070", origin: "http://localhost:7070", site: "same-origin"},
		"https":                         {from: "192.0.2.7", host: "ops.example.com:7070", origin: "https://ops.example.com:7070", tls: true},
		"a proxy with https":            {from: "127.0.0.1", host: "ops.example.com", origin: "https://ops.example.com"},
		"a proxy that changes the host": {from: "127.0.0.1", host: "127.0.0.1:7070", origin: "https://ops.example.com", site: "same-origin"},
		"a proxy without https":         {from: "127.0.0.1", host: "ops.example.com", origin: "http://ops.example.com", want: "insecure"},
		"the network, without https":    {from: "192.0.2.7", host: "192.0.2.1:7070", origin: "http://192.0.2.1:7070", want: "insecure"},
		"the same, and it lies":         {from: "192.0.2.7", host: "192.0.2.1:7070", origin: "https://192.0.2.1:7070", want: "insecure"},
		"another site":                  {from: "192.0.2.7", host: "ops.example.com", origin: "https://bad.example.com", tls: true, want: "csrf"},
		"another site, by the browser":  {from: "192.0.2.7", host: "ops.example.com", origin: "https://ops.example.com", site: "cross-site", tls: true, want: "csrf"},
		"no origin":                     {from: "127.0.0.1", host: "127.0.0.1:7070", want: "csrf"},
		"no header":                     {from: "127.0.0.1", host: "127.0.0.1:7070", origin: "http://127.0.0.1:7070", noHeader: true, want: "csrf"},
	} {
		for _, path := range []string{"/auth/login", "/auth/invitation", "/setup"} {
			body := `{"name":"ana","password":"` + goodPassword + `"}`
			if path != "/auth/login" {
				body = `{"name":"ana","code":"AAAA","password":"` + goodPassword + `"}`
			}
			r := httptest.NewRequest(http.MethodPost, root+path, strings.NewReader(body))
			r.RemoteAddr, r.Host = x.from+":4000", x.host
			if !x.tls {
				r.TLS = nil
			} else {
				r = httptest.NewRequest(http.MethodPost, "https://"+x.host+root+path, strings.NewReader(body))
				r.RemoteAddr = x.from + ":4000"
			}
			r.Header.Set("X-Forwarded-Proto", "https")
			if !x.noHeader {
				r.Header.Set("X-Requested-With", "capiops")
			}
			if x.origin != "" {
				r.Header.Set("Origin", x.origin)
			}
			if x.site != "" {
				r.Header.Set("Sec-Fetch-Site", x.site)
			}
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			var e app.Error
			if w.Code != http.StatusOK {
				if err := json.Unmarshal(w.Body.Bytes(), &e); err != nil {
					t.Fatal(err)
				}
			}
			want := x.want
			if want == "" {
				want = map[string]string{"/auth/invitation": "wrong_code", "/setup": "already_setup"}[path]
			}
			if e.Code != want {
				t.Errorf("%s, %s: %q, not %q", name, path, e.Code, want)
			}
			if w.Code == http.StatusOK {
				for _, k := range w.Result().Cookies() {
					if !k.HttpOnly || k.SameSite != http.SameSiteLaxMode || k.Secure != strings.HasPrefix(x.origin, "https") {
						t.Errorf("%s: %+v", name, k)
					}
				}
			}
		}
	}
}

// A name that does not exist, one without a password and a wrong password are
// the same answer.
func TestSignInSaysNothing(t *testing.T) {
	c := newSignCase(t)
	registered(t, c.h)
	invitation, err := c.h.AddUser(t.Context(), store.User{Name: "maria", Access: can(app.Viewer)})
	if err != nil {
		t.Fatal(err)
	}
	said := map[string]bool{}
	for _, x := range []SignIn{{Name: "ana", Password: "wrong"}, {Name: "nobody", Password: goodPassword}, {Name: "maria", Password: goodPassword}, {Name: "maria"}, {},
		{Name: "ana", Password: strings.Repeat("x", 5000)}, {Name: strings.Repeat("x", 5000), Password: "x"}} {
		err := c.post(c.page(), "/auth/login", x)
		c.is(err, "wrong_sign_in")
		said[err.Error()] = true
	}
	for _, x := range []Accept{{Name: "maria", Code: "AAAA"}, {Name: "nobody", Code: invitation}, {Name: "ana", Code: invitation}, {Code: invitation}} {
		x.Password = goodPassword
		err := c.post(c.page(), "/auth/invitation", x)
		c.is(err, "wrong_code")
		said[err.Error()] = true
	}
	if len(said) != 2 {
		t.Errorf("%v", said)
	}
}

func TestInvitation(t *testing.T) {
	c, ctx := newSignCase(t), t.Context()
	registered(t, c.h)
	ana := c.in("ana", goodPassword)
	var first, second app.Invitation
	if err := ana.Do(ctx, http.MethodPost, "/users", User{Name: "maria", Access: can(app.Admin)}, &first); err != nil || time.Until(first.Expires) < 71*time.Hour {
		t.Fatal(first, err)
	}
	maria := c.page()
	accept := func(p *Client, code string) error {
		return c.post(p, "/auth/invitation", Accept{Name: "maria", Code: code, Password: goodPassword})
	}
	if err := accept(maria, first.Code); err != nil {
		t.Fatal(err)
	}
	if me, err := c.me(maria); err != nil || me.Name != "maria" || me.Owner {
		t.Errorf("%+v %v", me, err)
	}
	c.is(accept(c.page(), first.Code), "wrong_code") // only once

	// Another one ends all that she had.
	key, err := c.h.AddKey(ctx, app.Who{Name: "maria"}, "laptop", false)
	if err != nil {
		t.Fatal(err)
	}
	if err := ana.Do(ctx, http.MethodPost, "/users/maria/invitation", nil, &second); err != nil {
		t.Fatal(err)
	}
	for _, p := range []*Client{maria, as(c.srv.URL, key)} {
		_, err := c.me(p)
		c.is(err, "unauthorized")
	}
	c.is(c.post(c.page(), "/auth/login", SignIn{Name: "maria", Password: goodPassword}), "wrong_sign_in")
	if err := accept(maria, second.Code); err != nil {
		t.Fatal(err)
	}

	// A deleted user is out at once.
	if err := ana.Do(ctx, http.MethodDelete, "/users/maria", nil, nil); err != nil {
		t.Fatal(err)
	}
	_, err = c.me(maria)
	c.is(err, "unauthorized")
}

// Nobody takes the place of the owner, or of themself, by the network: not an
// admin, a key or an agent.
func TestNobodyTakesTheOwner(t *testing.T) {
	c, ctx := newSignCase(t), t.Context()
	registered(t, c.h)
	ana := c.in("ana", goodPassword)
	boss := as(c.srv.URL, newUser(t, ana, User{Name: "boss", Access: []store.Access{{Project: app.All, Role: "admin"}}}))
	own, err := c.h.AddKey(ctx, app.Who{Name: "ana", Owner: true}, "laptop", false)
	if err != nil {
		t.Fatal(err)
	}
	looks, err := c.h.AddKey(ctx, app.Who{Name: "ana", Owner: true}, "looks", true)
	if err != nil {
		t.Fatal(err)
	}
	for name, who := range map[string]*Client{"an admin": boss, "a key of the owner": as(c.srv.URL, own), "the owner": ana} {
		for _, x := range []struct {
			method, path string
			in           any
		}{
			{http.MethodDelete, "/users/ana", nil}, {http.MethodPost, "/users/ana/invitation", nil}, {http.MethodPut, "/users/ana", User{Access: can(app.Viewer)}},
		} {
			if err := who.Do(ctx, x.method, x.path, x.in, nil); code(err) != "forbidden" {
				t.Errorf("%s: %s %s: %v", name, x.method, x.path, err)
			}
		}
	}
	c.is(boss.Do(ctx, http.MethodPost, "/users/boss/invitation", nil, nil), "forbidden")
	c.is(boss.byAgent().Do(ctx, http.MethodPost, "/users", User{Name: "x", Access: can(app.Viewer)}, nil), "forbidden")
	c.is(as(c.srv.URL, looks).Do(ctx, http.MethodPost, "/users", User{Name: "x", Access: can(app.Viewer)}, nil), "read_only")
	change := NewPassword{Current: goodPassword, Password: "another password"}
	c.is(as(c.srv.URL, own).Do(ctx, http.MethodPut, "/auth/password", change, nil), "forbidden")
	c.is(as(c.srv.URL, looks).Do(ctx, http.MethodPut, "/auth/password", change, nil), "read_only")
	c.in("ana", goodPassword)
	// The keys of the owner are of the owner, with their name.
	if me, err := c.me(as(c.srv.URL, own)); err != nil || !me.Owner || me.Name != "ana" {
		t.Errorf("%+v %v", me, err)
	}
}

// A new password ends the other browsers of that person, and only theirs.
func TestChangePassword(t *testing.T) {
	c, ctx := newSignCase(t), t.Context()
	registered(t, c.h)
	here, there := c.in("ana", goodPassword), c.in("ana", goodPassword)
	const another = "another password"
	var e *app.Error
	if err := here.Do(ctx, http.MethodPut, "/auth/password", NewPassword{Current: "wrong", Password: another}, nil); !errors.As(err, &e) || e.Field != "current" {
		t.Error(err)
	}
	if err := here.Do(ctx, http.MethodPut, "/auth/password", NewPassword{Current: goodPassword, Password: another}, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := c.me(here); err != nil {
		t.Error(err)
	}
	_, err := c.me(there)
	c.is(err, "unauthorized")
	c.is(c.post(c.page(), "/auth/login", SignIn{Name: "ana", Password: goodPassword}), "wrong_sign_in")
	here = c.in("ana", another)

	// Who lost it asks for a code in the server, and uses it as an invitation.
	if err := c.post(c.page(), "/auth/invitation", Accept{Name: "ana", Code: c.code(), Password: goodPassword}); err != nil {
		t.Fatal(err)
	}
	_, err = c.me(here)
	c.is(err, "unauthorized")
	if me, err := c.me(c.in("ana", goodPassword)); err != nil || !me.Owner {
		t.Errorf("%+v %v", me, err)
	}
}

// Each sign-in has a new cookie, a page of another site changes nothing with it,
// and signing out ends the session itself.
func TestSessions(t *testing.T) {
	c, ctx := newSignCase(t), t.Context()
	registered(t, c.h)
	own, other := browser(t, c.srv.URL)
	jar := own.HTTP.Transport.(page).jar
	req, _ := http.NewRequest(http.MethodGet, c.srv.URL+root+"/projects", nil)
	planted := &http.Cookie{Name: cookieName(req), Value: "planted", Path: root}
	jar.SetCookies(req.URL, []*http.Cookie{planted})
	login := func() string {
		t.Helper()
		if err := c.post(own, "/auth/login", SignIn{Name: "ana", Password: goodPassword}); err != nil {
			t.Fatal(err)
		}
		k := jar.Cookies(req.URL)
		if len(k) != 1 { // the one of a known browser is only for signing in
			t.Fatal(k)
		}
		return k[0].Value
	}
	first := login()
	second := login()
	if first == "planted" || first == second {
		t.Error("the session was not a new one")
	}
	old, _ := browser(t, c.srv.URL)
	old.HTTP.Transport.(page).jar.SetCookies(req.URL, []*http.Cookie{{Name: planted.Name, Value: first, Path: root}})
	_, err := c.me(old)
	c.is(err, "unauthorized")
	c.is(other.Do(ctx, http.MethodPut, "/projects/p/settings/forks", Value{Value: "9"}, nil), "csrf")
	c.is(other.Do(ctx, http.MethodPost, "/auth/logout", nil, nil), "csrf")
	c.is(other.Do(ctx, http.MethodPut, "/auth/password", NewPassword{}, nil), "csrf")
	_, err = c.me(as(c.srv.URL, second)) // it is not a key
	c.is(err, "unauthorized")
	b, _ := os.ReadFile(filepath.Join(c.h.Dir, ".capiops", "home.db-wal"))
	if strings.Contains(string(b), second) || strings.Contains(string(b), goodPassword) {
		t.Error("the database has a session or a password")
	}
	if err := c.post(own, "/auth/logout", nil); err != nil {
		t.Fatal(err)
	}
	old.HTTP.Transport.(page).jar.SetCookies(req.URL, []*http.Cookie{{Name: planted.Name, Value: second, Path: root}})
	_, err = c.me(old)
	c.is(err, "unauthorized")
}

// Who tries many passwords waits. The person comes in from the browser that they
// used before.
func TestManyWrongPasswords(t *testing.T) {
	c := newSignCase(t)
	registered(t, c.h)
	mine := c.in("ana", goodPassword)
	last := ""
	for range 15 {
		last = code(c.post(c.page(), "/auth/login", SignIn{Name: "ana", Password: "wrong"}))
	}
	if last != "rate_limited" {
		t.Error(last)
	}
	c.is(c.post(c.page(), "/auth/login", SignIn{Name: "ana", Password: goodPassword}), "rate_limited")
	if err := c.post(mine, "/auth/login", SignIn{Name: "ana", Password: goodPassword}); err != nil {
		t.Error(err)
	}
	// And the audit has only some of them.
	all, err := c.h.Changes(t.Context(), app.Owner, store.WhichChanges{User: "ana"}, 100)
	if err != nil {
		t.Fatal(err)
	}
	failed := 0
	for _, x := range all {
		if x.Action == "sign in failed" {
			failed++
		}
	}
	if failed != 5 {
		t.Errorf("%d lines", failed)
	}
}

func TestPace(t *testing.T) {
	before := mostPaces
	mostPaces = 3
	t.Cleanup(func() { mostPaces = before })
	p := pace{most: 2, each: time.Hour}
	for _, who := range []string{"a", "a", "b", "c"} {
		if !p.take(who) {
			t.Error(who)
		}
	}
	// Others who come do not make the first one start again.
	for range 20 {
		p.take("x" + time.Now().String())
	}
	if p.take("a") || p.take("new") {
		t.Error("the limit was forgotten")
	}
	v6 := func(address string) string {
		return fromOf(&http.Request{RemoteAddr: "[" + address + "]:1"})
	}
	if v6("2001:db8::1") != v6("2001:db8::ffff:1") || v6("2001:db8::1") == v6("2001:db8:0:1::1") || fromOf(&http.Request{RemoteAddr: "192.0.2.1:3"}) != "192.0.2.1" {
		t.Error("addresses")
	}
}

// A name and an e-mail are the same person, also for how much they can try.
func TestSignInWithEmail(t *testing.T) {
	c := newSignCase(t)
	in := Setup{Name: "ana", FullName: "Ana Souza", Email: "Ana@Example.com", Password: goodPassword}
	in.Code = c.code()
	if err := c.post(c.page(), "/setup", in); err != nil {
		t.Fatal(err)
	}
	me, err := c.me(c.in(" ANA@example.com", goodPassword))
	if err != nil || me.Name != "ana" || me.FullName != "Ana Souza" || me.Email != "ana@example.com" {
		t.Fatalf("%+v %v", me, err)
	}
	c.is(c.post(c.page(), "/auth/login", SignIn{Name: "other@example.com", Password: goodPassword}), "wrong_sign_in")
	p := c.page()
	for i := range 30 {
		name := []string{"ana", "ana@example.com"}[i%2]
		if err = c.post(p, "/auth/login", SignIn{Name: name, Password: "not this one"}); code(err) == "rate_limited" {
			if i > 20 {
				t.Error("an e-mail gives more tries:", i)
			}
			return
		}
	}
	t.Error("they try for ever")
}
