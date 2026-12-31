package store

import (
	"errors"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/capikit/capiops/internal/store/migrations"
	"github.com/uptrace/bun/migrate"
)

var soon = func() time.Time { return time.Now().Add(time.Hour) }

// owned is a home with ana as the owner.
func owned(t *testing.T, password string) *Home {
	t.Helper()
	s := homeAt(t, filepath.Join(t.TempDir(), "home.db"))
	own(t, s, "ana", password)
	return s
}

func own(t *testing.T, s *Home, name, password string) {
	t.Helper()
	if err := errors.Join(s.SetOwnerCode(t.Context(), "", []byte("setup"), soon()), s.AddOwner(t.Context(), name, password, []byte("setup"))); err != nil {
		t.Fatal(err)
	}
}

func addKey(t *testing.T, s *Home, user, name string) {
	t.Helper()
	if err := s.AddKey(t.Context(), Key{User: user, Name: name}, []byte(user+" "+name)); err != nil {
		t.Fatal(err)
	}
}

// whose is who a key is of: "" when it opens nothing, and nobody without a user.
func whose(t *testing.T, s *Home, hash string) string {
	t.Helper()
	_, u, err := s.KeyByHash(t.Context(), []byte(hash))
	switch {
	case errors.Is(err, ErrNotFound):
		return ""
	case err != nil:
		t.Fatal(err)
	case u == nil:
		return "nobody"
	}
	return u.Name
}

// A server from before there were passwords: the users, what they do and their
// keys stay, the browsers do not, and the owner registers.
func TestSignInFromBefore(t *testing.T) {
	path, before, ctx := filepath.Join(t.TempDir(), "home.db"), migrate.NewMigrations(), t.Context()
	for _, m := range migrations.Home.Sorted() {
		if m.Name < "20261231000040" {
			before.Add(m)
		}
	}
	old, err := open(path, before)
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{
		`INSERT INTO users (name, created) VALUES ('maria', 1)`,
		`INSERT INTO access ("user", project, role, places) VALUES ('maria', 'all', 'viewer', '[]')`,
		`INSERT INTO api_keys ("user", name, prefix, key_hash, read_only, created, agent) VALUES (NULL, 'link', 'x', x'01', FALSE, 1, FALSE), (NULL, 'laptop', 'x', x'02', FALSE, 1, FALSE), ('maria', 'link', 'x', x'03', FALSE, 1, FALSE), ('maria', 'phone', 'x', x'04', FALSE, 1, FALSE)`,
		`INSERT INTO sessions (hash, key_hash, expires) VALUES (x'aa', x'01', 99999999999999), (x'bb', x'03', 99999999999999)`,
	} {
		if _, err := old.db.ExecContext(ctx, q); err != nil {
			t.Fatal(err)
		}
	}
	if err := old.Close(); err != nil {
		t.Fatal(err)
	}
	s := homeAt(t, path)
	for _, hash := range []string{"\xaa", "\xbb"} {
		if _, err := s.SessionUser(ctx, []byte(hash)); !errors.Is(err, ErrNotFound) {
			t.Error(err)
		}
	}
	if u, err := s.Users(ctx); err != nil || len(u) != 1 || u[0].HasPassword || u[0].Owner || u[0].Invited != nil || len(u[0].Access) != 1 {
		t.Fatalf("%+v %v", u, err)
	}
	if name, err := s.Owner(ctx); err != nil || name != "" {
		t.Error(name, err)
	}
	own(t, s, "ana", "hash")
	for hash, want := range map[string]string{"\x01": "", "\x02": "ana", "\x03": "maria", "\x04": "maria"} {
		if got := whose(t, s, hash); got != want {
			t.Errorf("the key %x is of %q, not %q", hash, got, want)
		}
	}
	// Her invitation only ends the key of the link.
	if err := s.Invite(ctx, "maria", []byte("code"), soon()); err != nil {
		t.Fatal(err)
	}
	if whose(t, s, "\x03") != "" || whose(t, s, "\x04") != "maria" {
		t.Error("the terminals go on, and the link does not")
	}
}

// Only one becomes the owner, with one code.
func TestOneOwner(t *testing.T) {
	s, ctx := homeAt(t, filepath.Join(t.TempDir(), "home.db")), t.Context()
	if err := s.AddOwner(ctx, "ana", "x", []byte("none")); !errors.Is(err, ErrNotFound) {
		t.Error(err)
	}
	if err := s.SetOwnerCode(ctx, "", []byte("late"), time.Now().Add(-time.Second)); err != nil {
		t.Fatal(err)
	}
	if err := s.AddOwner(ctx, "ana", "x", []byte("late")); !errors.Is(err, ErrNotFound) {
		t.Errorf("a code that ended: %v", err)
	}
	if err := s.SetOwnerCode(ctx, "", []byte("one"), soon()); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	made := make(chan string, 8)
	for _, name := range []string{"a", "b", "c", "d", "e", "f"} {
		wg.Go(func() {
			if s.AddOwner(ctx, name, "x", []byte("one")) == nil {
				made <- name
			}
		})
	}
	wg.Wait()
	if len(made) != 1 {
		t.Fatalf("%d owners", len(made))
	}
	owner := <-made
	if err := s.SetOwnerCode(ctx, "", []byte("two"), soon()); !errors.Is(err, ErrOwner) {
		t.Error(err)
	}
	if err := s.AddOwner(ctx, "z", "x", []byte("two")); !errors.Is(err, ErrOwner) {
		t.Error(err)
	}
	for _, err := range []error{s.DeleteUser(ctx, owner), s.EditUser(ctx, User{Name: owner}), s.Invite(ctx, owner, []byte("x"), soon())} {
		if !errors.Is(err, ErrNotFound) {
			t.Errorf("the owner was changed: %v", err)
		}
	}
	if _, err := s.db.ExecContext(ctx, `INSERT INTO users (name, created, owner) VALUES ('other', 1, TRUE)`); err == nil {
		t.Error("the database takes a second owner")
	}
}

// A session is only opened with the password that is there now.
func TestSessionAndPassword(t *testing.T) {
	s, ctx := owned(t, "one"), t.Context()
	open := func(hash, password string) error { return s.AddUserSession(ctx, []byte(hash), "ana", password, soon()) }
	if err := errors.Join(open("here", "one"), open("there", "one")); err != nil {
		t.Fatal(err)
	}
	if err := s.ChangePassword(ctx, "ana", "not it", "two", []byte("here")); !errors.Is(err, ErrNotFound) {
		t.Error(err)
	}
	if err := s.ChangePassword(ctx, "ana", "one", "two", []byte("here")); err != nil {
		t.Fatal(err)
	}
	if err := open("late", "one"); !errors.Is(err, ErrNotFound) {
		t.Errorf("a password that changed meanwhile: %v", err)
	}
	if _, err := s.SessionUser(ctx, []byte("here")); err != nil {
		t.Error(err)
	}
	if _, err := s.SessionUser(ctx, []byte("there")); !errors.Is(err, ErrNotFound) {
		t.Error(err)
	}
	if _, err := s.SessionKey(ctx, []byte("here")); !errors.Is(err, ErrNotFound) {
		t.Error("a session of a user is not of a key")
	}
}

// A backup brings the users to a server that has its own owner, and nobody gets
// more than they had there.
func TestAdoptOwners(t *testing.T) {
	const theirs, ours = "hash of there", "hash of here"
	from := func(owner string) *Home {
		s := homeAt(t, filepath.Join(t.TempDir(), "home.db"))
		if owner != "" {
			own(t, s, owner, theirs)
		}
		addKey(t, s, "", "script") // of before the owner had a name
		addKey(t, s, "", firstKey)
		for _, name := range []string{"ana", "maria"} {
			if name == owner {
				continue
			}
			if _, err := s.AddUser(t.Context(), User{Name: name, Access: []Access{{Project: "shop", Role: "viewer"}}}, []byte("code "+name), soon()); err != nil {
				t.Fatal(err)
			}
			addKey(t, s, name, "laptop")
		}
		if err := s.ForgetWaysIn(t.Context()); err != nil {
			t.Fatal(err)
		}
		return s
	}
	password := func(s *Home, name string) (User, string) {
		u, hash, err := s.UserPassword(t.Context(), name)
		if err != nil {
			t.Fatal(name, err)
		}
		return *u, hash
	}

	// Another owner is an admin here. ana of there, who was only a viewer, does not
	// become the ana of here.
	s := owned(t, ours)
	if err := s.Adopt(t.Context(), from("rui")); err != nil {
		t.Fatal(err)
	}
	if u, hash := password(s, "ana"); !u.Owner || hash != ours || len(u.Access) != 0 {
		t.Errorf("%+v %s", u, hash)
	}
	if u, hash := password(s, "rui"); u.Owner || hash != theirs || len(u.Access) != 1 || u.Access[0].Role != "admin" || u.Access[0].Project != "all" {
		t.Errorf("%+v %s", u, hash)
	}
	for hash, want := range map[string]string{"ana laptop": "", "maria laptop": "maria", " script": "ana", " " + firstKey: ""} {
		if got := whose(t, s, hash); got != want {
			t.Errorf("the key %q is of %q, not %q", hash, got, want)
		}
	}

	// The same person keeps the password of here.
	s = owned(t, ours)
	if err := s.Adopt(t.Context(), from("ana")); err != nil {
		t.Fatal(err)
	}
	if u, hash := password(s, "ana"); !u.Owner || hash != ours {
		t.Errorf("%+v %s", u, hash)
	}

	// Without an owner here, the one of there is. Without any, somebody registers.
	for _, owner := range []string{"ana", ""} {
		s = homeAt(t, filepath.Join(t.TempDir(), "home.db"))
		if err := s.SetOwnerCode(t.Context(), "", []byte("setup"), soon()); err != nil {
			t.Fatal(err)
		}
		if err := s.Adopt(t.Context(), from(owner)); err != nil {
			t.Fatal(err)
		}
		if got, err := s.Owner(t.Context()); err != nil || got != owner {
			t.Errorf("%q, not %q: %v", got, owner, err)
		}
		if err := s.AddOwner(t.Context(), "new", "x", []byte("setup")); (err == nil) != (owner == "") {
			t.Errorf("with the owner %q: %v", owner, err)
		}
	}
}
