package api

import (
	"bytes"
	"context"
	"database/sql"
	"io"
	"log/slog"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/uptrace/bun/driver/sqliteshim"

	"github.com/capikit/capiops/internal/app"
	"github.com/capikit/capiops/internal/files"
	"github.com/capikit/capiops/internal/store"
)

type stillCase struct {
	h     *app.Home
	dir   string
	url   string
	owner *Client
}

func newStillCase(t *testing.T) stillCase {
	t.Helper()
	fakeSSH(t)
	before, wait := recheck, retry
	recheck, retry = 50*time.Millisecond, 0
	dir := newProject(t)
	h := openHome(t, dir, "")
	srv := httptest.NewServer(Serve(h, Network{Token: "the-owner", Central: true, Log: slog.New(slog.DiscardHandler)}))
	t.Cleanup(func() { srv.Close(); recheck, retry = before, wait })
	return stillCase{h, dir, srv.URL, as(srv.URL, "the-owner")}
}

func (c stillCase) user(t *testing.T, name string, access ...store.Access) string {
	t.Helper()
	return newUser(t, c.owner, User{Name: name, Access: access})
}

func (c stillCase) start(t *testing.T) string {
	t.Helper()
	var run Started
	if err := c.owner.In("p").Do(t.Context(), http.MethodPost, "/runs", app.RunRequest{Task: "lento"}, &run); err != nil {
		t.Fatal(err)
	}
	return strconv.FormatInt(run.ID, 10)
}

func (c stillCase) stop(t *testing.T, id string) {
	t.Helper()
	if err := c.owner.In("p").Do(t.Context(), http.MethodPost, "/runs/"+id+"/cancel", nil, nil); err != nil {
		t.Error(err)
	}
}

// Who follows an execution is looked at again while it goes on.
func TestFollowChecksAgain(t *testing.T) {
	for name, x := range map[string]struct {
		change func(c stillCase) error
		want   string
	}{
		"the user was invited again": {func(c stillCase) error {
			return c.owner.Do(t.Context(), http.MethodPost, "/users/maria/invitation", nil, nil)
		}, "unauthorized"},
		"the user was deleted": {func(c stillCase) error {
			return c.owner.Do(t.Context(), http.MethodDelete, "/users/maria", nil, nil)
		}, "unauthorized"},
		"the role was taken": {func(c stillCase) error {
			return c.h.EditUser(t.Context(), store.User{Name: "maria", Access: []store.Access{{Project: "other", Role: "viewer"}}})
		}, "not_found"},
		"the project is gone": {func(c stillCase) error { return os.Rename(c.dir, c.h.Dir+"/away") }, "not_found"},
		"nothing":             {func(stillCase) error { return nil }, ""},
	} {
		t.Run(name, func(t *testing.T) {
			c := newStillCase(t)
			if err := c.h.Create("other", ""); err != nil {
				t.Fatal(err)
			}
			maria := (&Client{Base: c.url, HTTP: http.DefaultClient, Token: c.user(t, "maria", can(app.Viewer)...)}).In("p")
			id := c.start(t)
			ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
			defer cancel()
			var once bool
			_, err := maria.Follow(ctx, "/runs/"+id+"/events", func(app.Event) {
				if !once {
					once = true
					if err := x.change(c); err != nil {
						t.Error(err)
					}
				}
			})
			if x.want == "" {
				if ctx.Err() == nil {
					t.Errorf("it ended for who can follow it: %v", err)
				}
			} else if code(err) != x.want {
				t.Errorf("%v, not %s", err, x.want)
			}
			if name == "the project is gone" {
				if err := os.Rename(c.h.Dir+"/away", c.dir); err != nil {
					t.Fatal(err)
				}
			}
			c.stop(t, id)
		})
	}
}

func TestFollowEndsWithTheSession(t *testing.T) {
	c := newStillCase(t)
	registered(t, c.h)
	id := c.start(t)
	send := func(method, path, body string, cookies []*http.Cookie) *http.Response {
		t.Helper()
		r, err := http.NewRequestWithContext(t.Context(), method, c.url+root+path, strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		r.Header.Set("X-Requested-With", "capiops")
		r.Header.Set("Origin", c.url)
		for _, k := range cookies {
			r.AddCookie(k)
		}
		res, err := http.DefaultClient.Do(r)
		if err != nil || res.StatusCode != http.StatusOK {
			t.Fatal(res, err)
		}
		t.Cleanup(func() { _ = res.Body.Close() })
		return res
	}
	in := send(http.MethodPost, "/auth/login", `{"name":"ana","password":"`+goodPassword+`"}`, nil).Cookies()
	stream := send(http.MethodGet, "/projects/p/runs/"+id+"/events", "", in)
	send(http.MethodPost, "/auth/logout", "", in)
	ended := make(chan struct{})
	go func() { _, _ = io.Copy(io.Discard, stream.Body); close(ended) }()
	select {
	case <-ended:
	case <-time.After(5 * time.Second):
		t.Error("it goes on after the session ended")
	}
	c.stop(t, id)
}

// onFirst is an answer that does something when it begins to come.
type onFirst struct {
	*httptest.ResponseRecorder
	do func()
}

func (w *onFirst) Write(b []byte) (int, error) {
	if w.do != nil {
		w.do()
		w.do = nil
	}
	return w.ResponseRecorder.Write(b)
}

func TestBackupChecksAgain(t *testing.T) {
	c := newStillCase(t)
	recheck = 0
	random := make([]byte, 300<<10)
	for i := range random {
		random[i] = byte(rand.Uint32())
	}
	if err := os.WriteFile(filepath.Join(c.dir, "big"), random, 0o600); err != nil {
		t.Fatal(err)
	}
	everywhere := store.Access{Project: app.All, Role: "admin"}
	for name, whole := range map[string]bool{"stays": true, "goes": false} {
		w := &onFirst{ResponseRecorder: httptest.NewRecorder()}
		r := httptest.NewRequestWithContext(t.Context(), http.MethodPost, root+"/backup", strings.NewReader(`{"password":"a long password"}`))
		r.Header.Set("Authorization", "Bearer "+c.user(t, name, everywhere))
		if !whole {
			w.do = func() {
				if err := c.h.DeleteUser(t.Context(), name); err != nil {
					t.Error(err)
				}
			}
		}
		Serve(c.h, Network{Central: true, Log: slog.New(slog.DiscardHandler)}).ServeHTTP(w, r)
		if size := w.Header().Get("Content-Length"); w.Code != http.StatusOK || (strconv.Itoa(w.Body.Len()) == size) != whole {
			t.Errorf("%s: %d, %d of %s", name, w.Code, w.Body.Len(), size)
		}
	}

	var saved bytes.Buffer
	if err := c.owner.Save(t.Context(), "/backup", NewBackup{Password: "a long password"}, &saved); err != nil {
		t.Fatal(err)
	}
	ana := as(c.url, c.user(t, "ana", everywhere))
	pr, pw := io.Pipe()
	go func() {
		half := saved.Len() / 2
		_, _ = pw.Write(saved.Bytes()[:half])
		if err := c.h.DeleteUser(context.Background(), "ana"); err != nil {
			t.Error(err)
		}
		_, _ = pw.Write(saved.Bytes()[half:])
		_ = pw.Close()
	}()
	if err := ana.Upload(t.Context(), "/restore", map[string]string{"password": "a long password"}, pr, new(app.Restored)); err == nil {
		t.Error("the rest of the file was taken")
	}
}

// Wrong keys wait after some of them. Good ones, and who has none, never do.
func TestWrongKeysWait(t *testing.T) {
	mostWrong = 3
	t.Cleanup(func() { mostWrong = 60 })
	c, ctx := newStillCase(t), t.Context()
	ask := func(token, path string) string {
		return code(as(c.url, token).Do(ctx, http.MethodGet, path, nil, nil))
	}
	for i, want := range []string{"unauthorized", "unauthorized", "unauthorized", "rate_limited"} {
		if got := ask("wrong", "/projects"); got != want {
			t.Errorf("%d: %q, not %s", i, got, want)
		}
	}
	if got := ask("wrong", "/health"); got != "rate_limited" {
		t.Errorf("health: %q", got)
	}
	v := visitor{t: t, base: c.url}
	if status, _, _ := v.send(http.MethodPost, mcpPath, "application/json", `{}`, "Authorization", "Bearer wrong"); status != http.StatusTooManyRequests {
		t.Errorf("mcp: %d", status)
	}
	if got := ask("the-owner", "/projects"); got != "" {
		t.Errorf("a good key: %q", got)
	}
	nobody := &Client{Base: c.url, HTTP: http.DefaultClient}
	if err := nobody.Do(ctx, http.MethodGet, "/health", nil, nil); err != nil {
		t.Error(err)
	}
	if err := nobody.Do(ctx, http.MethodGet, "/projects", nil, nil); code(err) != "unauthorized" {
		t.Error(err)
	}
}

func full(t *testing.T, path, on string) (free func()) {
	t.Helper()
	db, err := sql.Open(sqliteshim.ShimName, "file:"+path+"?_pragma=busy_timeout(10000)")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if _, err := db.Exec("CREATE TRIGGER full BEFORE " + on + " BEGIN SELECT RAISE(ABORT, 'disk is full'); END"); err != nil {
		t.Fatal(err)
	}
	return func() {
		if _, err := db.Exec("DROP TRIGGER full"); err != nil {
			t.Fatal(err)
		}
	}
}

// An execution of this program stops also when nothing can be saved.
func TestStopWithFullDisk(t *testing.T) {
	c := newStillCase(t)
	id := c.start(t)
	time.Sleep(500 * time.Millisecond)
	free := full(t, filepath.Join(c.dir, files.Private, files.Database), "UPDATE ON runs")
	c.stop(t, id)
	time.Sleep(time.Second)
	free()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	run, err := c.owner.In("p").Follow(ctx, "/runs/"+id+"/events", func(app.Event) {})
	if err != nil || run.State == store.Running {
		t.Errorf("%+v %v", run, err)
	}
}

// An access that is taken back ends at once, and the answer says when that could
// not be saved.
func TestTakeBackWithFullDisk(t *testing.T) {
	c, ctx := newStillCase(t), t.Context()
	maria, joao, ana := c.user(t, "maria", can(app.Admin)...), c.user(t, "joao", can(app.Viewer)...), c.user(t, "ana", can(app.Viewer)...)
	var key Token
	if err := as(c.url, maria).Do(ctx, http.MethodPost, "/api-keys", NewKey{Name: "ci"}, &key); err != nil {
		t.Fatal(err)
	}
	keys, err := c.h.Store.Keys(ctx, "maria")
	if err != nil {
		t.Fatal(err)
	}
	var id int64
	for _, k := range keys {
		if k.Name == "ci" {
			id = k.ID
		}
	}
	works := func(token string) bool {
		return as(c.url, token).Do(ctx, http.MethodGet, "/auth/me", nil, nil) == nil
	}
	free := full(t, filepath.Join(c.h.Dir, files.Private, files.HomeDatabase), "INSERT ON audit")
	take := map[string]func() error{
		"a key": func() error {
			return as(c.url, maria).Do(ctx, http.MethodDelete, "/api-keys/"+strconv.FormatInt(id, 10), nil, nil)
		},
		"a user":     func() error { return c.owner.Do(ctx, http.MethodDelete, "/users/joao", nil, nil) },
		"a password": func() error { return c.owner.Do(ctx, http.MethodPost, "/users/ana/invitation", nil, nil) },
	}
	for name, do := range take {
		if err := do(); code(err) != CodeUnsaved || !strings.Contains(err.Error(), "after a restart") {
			t.Errorf("%s: %v", name, err)
		}
	}
	if err := c.owner.Do(ctx, http.MethodPost, "/users/later/invitation", nil, nil); err == nil {
		t.Error("an invitation for nobody")
	}
	for _, token := range []string{key.Token, joao, ana} {
		if works(token) {
			t.Error("it still works")
		}
	}
	if !works(maria) || !works("the-owner") {
		t.Error("others lost their access")
	}
	free()
	for name, do := range take {
		if err := do(); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	for _, name := range []string{"joao", "later"} {
		if !works(c.user(t, name, can(app.Viewer)...)) {
			t.Errorf("a new user called %s does not come in", name)
		}
	}
}

// What somebody asked for does not run after their access was taken back, also
// while that is not saved.
func TestApprovalAfterTakeBack(t *testing.T) {
	g, ctx := newGuarded(t), t.Context()
	id := g.ask(g.joao, app.RunRequest{Task: "site"})
	free := full(t, filepath.Join(g.h.Dir, files.Private, files.HomeDatabase), "INSERT ON audit")
	take := func() error { return g.owner.Do(ctx, http.MethodDelete, "/users/joao", nil, nil) }
	if err := take(); code(err) != CodeUnsaved {
		t.Fatal(err)
	}
	if _, err := g.approve(g.maria, id); code(err) != "forbidden" || !strings.Contains(err.Error(), "taken back") {
		t.Errorf("it was approved: %v", err)
	}
	if x := g.approval(id); x.State != store.Waiting {
		t.Errorf("%+v", x)
	}
	free()
	if err := take(); err != nil {
		t.Fatal(err)
	}
	g.refused(id, "not a user anymore")
	if g.times("site") != 0 {
		t.Error("it ran")
	}
}

// An execution that somebody approved stops as any other one.
func TestStopApproved(t *testing.T) {
	g := newGuarded(t)
	g.write("tasks/slow.yaml", "- {name: slow, hosts: web1, steps: [{run: sleep 20}]}")
	run, err := g.approve(g.maria, g.ask(g.joao, app.RunRequest{Task: "slow"}))
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(500 * time.Millisecond)
	free := full(t, filepath.Join(g.a.Dir, files.Private, files.Database), "UPDATE ON runs")
	if err := g.do(g.joao, http.MethodPost, "/runs/"+itoa(run)+"/cancel", nil, nil); err != nil {
		t.Error(err)
	}
	time.Sleep(500 * time.Millisecond)
	free()
	if x := g.end(run); x.State == store.Running {
		t.Errorf("%+v", x)
	}
}
