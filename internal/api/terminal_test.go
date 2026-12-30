package api

import (
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/capikit/capiops/internal/app"
	"github.com/capikit/capiops/internal/store"
)

func TestTerminal(t *testing.T) {
	ctx := t.Context()
	h := openHome(t, newProject(t), "")
	srv := httptest.NewServer(Serve(h, Network{Token: "the-owner", Central: true, Log: slog.New(slog.DiscardHandler)}))
	defer srv.Close()
	owner, nobody := as(srv.URL, "the-owner"), &Client{Base: srv.URL, HTTP: http.DefaultClient}
	var out Token
	if err := owner.Do(ctx, http.MethodPost, "/users", User{Name: "maria", Access: can(app.Viewer)}, &out); err != nil {
		t.Fatal(err)
	}
	maria := as(srv.URL, out.Token)
	if err := maria.Do(ctx, http.MethodPost, "/api-keys", NewKey{Name: "looks", ReadOnly: true}, &out); err != nil {
		t.Fatal(err)
	}
	looks := as(srv.URL, out.Token)
	is := func(err error, code string) {
		t.Helper()
		var e *Error
		if !errors.As(err, &e) || e.Code != code {
			t.Errorf("not %s: %v", code, err)
		}
	}
	start := func() (s TerminalStart) {
		t.Helper()
		if err := nobody.Do(ctx, http.MethodPost, "/cli-auth", TerminalName{Name: "My \x1b[31mLaptop\n"}, &s); err != nil {
			t.Fatal(err)
		}
		return s
	}
	poll := func(code, secret string) (st TerminalState, err error) {
		return st, nobody.Do(ctx, http.MethodPost, "/cli-auth/poll", TerminalPoll{Code: code, Secret: secret}, &st)
	}
	s := start()
	if st, err := poll(s.Code, s.Secret); err != nil || st.Status != Pending || st.Token != "" {
		t.Error(st, err)
	}
	// Only who has the secret takes it, and only who came in answers.
	_, err := poll(s.Code, "x")
	is(err, "not_found")
	is(nobody.Do(ctx, http.MethodGet, "/cli-auth/"+s.Code, nil, nil), "unauthorized")
	is(nobody.Do(ctx, http.MethodPost, "/cli-auth/"+s.Code, TerminalAnswer{Approve: true}, nil), "unauthorized")
	is(looks.Do(ctx, http.MethodPost, "/cli-auth/"+s.Code, TerminalAnswer{Approve: true}, nil), "read_only")
	is(maria.Do(ctx, http.MethodGet, "/cli-auth/AAAA-AAAA", nil, nil), "not_found")
	var r TerminalRequest
	if err := maria.Do(ctx, http.MethodGet, "/cli-auth/"+strings.ToLower(s.Code), nil, &r); err != nil || r.Name != "My [31mLaptop" || r.Address != "127.0.0.1" || r.Code != s.Code {
		t.Errorf("%+v %v", r, err)
	}
	var st TerminalState
	if err := maria.Do(ctx, http.MethodPost, "/cli-auth/"+s.Code, TerminalAnswer{Approve: true}, &st); err != nil || st.Status != Approved || st.Token != "" {
		t.Errorf("the page has to not see the key: %+v %v", st, err)
	}
	is(maria.Do(ctx, http.MethodPost, "/cli-auth/"+s.Code, TerminalAnswer{Approve: true}, nil), "not_found")
	if st, err = poll(s.Code, s.Secret); err != nil || st.Status != Approved {
		t.Fatal(st, err)
	}
	var me app.Who
	if err := as(srv.URL, st.Token).Do(ctx, http.MethodGet, "/auth/me", nil, &me); err != nil || me.Name != "maria" || me.Owner {
		t.Errorf("%+v %v", me, err)
	}
	_, err = poll(s.Code, s.Secret) // only once
	is(err, "not_found")

	s = start()
	if err := owner.Do(ctx, http.MethodPost, "/cli-auth/"+s.Code, TerminalAnswer{}, nil); err != nil {
		t.Error(err)
	}
	if st, err := poll(s.Code, s.Secret); err != nil || st.Status != Denied || st.Token != "" {
		t.Error(st, err)
	}
	// The same computer again has another key, and the first one goes on.
	s = start()
	if err := maria.Do(ctx, http.MethodPost, "/cli-auth/"+s.Code, TerminalAnswer{Approve: true}, nil); err != nil {
		t.Error(err)
	}
	var keys []store.Key
	if err := maria.Do(ctx, http.MethodGet, "/api-keys", nil, &keys); err != nil || len(keys) != 4 || keys[2].Name != "terminal_my_31mlaptop" || keys[3].Name != "terminal_my_31mlaptop_2" {
		t.Errorf("%+v %v", keys, err)
	}
	for range terminalEach - 1 {
		start()
	}
	is(nobody.Do(ctx, http.MethodPost, "/cli-auth", TerminalName{}, nil), "rate_limited")

	closed := httptest.NewServer(Serve(h, Network{Token: "the-owner", Log: slog.New(slog.DiscardHandler)}))
	defer closed.Close()
	is((&Client{Base: closed.URL, HTTP: http.DefaultClient}).Do(ctx, http.MethodPost, "/cli-auth", TerminalName{}, nil), "not_central")
}

// In the computer of a person there is only them: a key that exists there, from
// a backup for example, opens nothing.
func TestOnlyMine(t *testing.T) {
	ctx, h := t.Context(), openHome(t, newProject(t), "")
	token, err := h.AddKey(ctx, app.Owner, "old", false)
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(Serve(h, Network{Token: "the-owner", Log: slog.New(slog.DiscardHandler)}))
	defer srv.Close()
	var me Me
	if err := as(srv.URL, "the-owner").Do(ctx, http.MethodGet, "/auth/me", nil, &me); err != nil || !me.Owner || me.Central {
		t.Errorf("%+v %v", me, err)
	}
	var e *Error
	if err := as(srv.URL, token).Do(ctx, http.MethodGet, "/auth/me", nil, nil); !errors.As(err, &e) || e.Code != "unauthorized" {
		t.Error(err)
	}
	for _, path := range []string{"/users", "/api-keys", "/users/maria/token", "/cli-auth/AAAA-AAAA"} {
		if err := as(srv.URL, "the-owner").Do(ctx, http.MethodPost, path, struct{}{}, nil); !errors.As(err, &e) || e.Code != "not_central" {
			t.Error(path, err)
		}
	}
}

func TestLink(t *testing.T) {
	ctx, h := t.Context(), openHome(t, newProject(t), "")
	srv := httptest.NewServer(Serve(h, Network{Token: "the-owner", Central: true, Log: slog.New(slog.DiscardHandler)}))
	defer srv.Close()
	var user, link Token
	if err := as(srv.URL, "the-owner").Do(ctx, http.MethodPost, "/users", User{Name: "maria", Access: can(app.Viewer)}, &user); err != nil {
		t.Fatal(err)
	}
	if err := as(srv.URL, user.Token).Do(ctx, http.MethodPost, "/auth/link", nil, &link); err != nil {
		t.Fatal(err)
	}
	if err := as(srv.URL, link.Token).Do(ctx, http.MethodGet, "/auth/me", nil, nil); err == nil {
		t.Error("a link is only for the page")
	}
	enter := func() (int, []*http.Cookie) {
		r, _ := http.NewRequest(http.MethodPost, srv.URL+root+"/auth/login", strings.NewReader(`{"token":"`+link.Token+`"}`))
		r.Header.Set("X-Requested-With", "capiops")
		res, err := http.DefaultClient.Do(r)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		return res.StatusCode, res.Cookies()
	}
	code, cookies := enter()
	if code != http.StatusOK || len(cookies) != 1 {
		t.Fatal(code, cookies)
	}
	if again, _ := enter(); again != http.StatusUnauthorized {
		t.Error("it opened twice", again)
	}
	// It is of who asked for it, and ends with their key.
	see := func() (int, string) {
		r, _ := http.NewRequest(http.MethodGet, srv.URL+root+"/auth/me", nil)
		r.AddCookie(cookies[0])
		res, err := http.DefaultClient.Do(r)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		b, _ := io.ReadAll(res.Body)
		return res.StatusCode, string(b)
	}
	if code, text := see(); code != http.StatusOK || !strings.Contains(text, `"name":"maria"`) {
		t.Error(code, text)
	}
	if err := as(srv.URL, "the-owner").Do(ctx, http.MethodDelete, "/users/maria", nil, nil); err != nil {
		t.Fatal(err)
	}
	if code, _ := see(); code != http.StatusUnauthorized {
		t.Error(code)
	}
}

// A network that falls in the middle of a run does not lose or repeat steps.
func TestFollowAgain(t *testing.T) {
	retry = 0
	asked := []string{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked = append(asked, r.URL.RawQuery)
		if len(asked) == 1 {
			_, _ = w.Write([]byte("event: step\ndata: {\"id\":7}\n\n"))
			return
		}
		_, _ = w.Write([]byte("event: step\ndata: {\"id\":8}\n\nevent: end\ndata: {\"id\":3}\n\n"))
	}))
	defer srv.Close()
	var seen []int64
	run, err := (&Client{Base: srv.URL, HTTP: http.DefaultClient, Token: "x"}).Follow(t.Context(), "/runs/3/events", func(e app.Event) { seen = append(seen, e.ID) })
	if err != nil || run.ID != 3 || len(seen) != 2 || strings.Join(asked, " ") != "after=0 after=7" {
		t.Error(run, err, seen, asked)
	}
}
