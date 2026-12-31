package store

import (
	"database/sql"
	"errors"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/capikit/capiops/internal/core"
)

func at(t *testing.T, path string) *Store {
	t.Helper()
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}

func homeAt(t *testing.T, path string) *Home {
	t.Helper()
	s, err := OpenHome(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}

func TestSchema(t *testing.T) {
	schema(t, homeAt(t, filepath.Join(t.TempDir(), "x.db")).file, (*vaultRow)(nil), (*userRow)(nil), (*accessRow)(nil), (*keyRow)(nil), (*sessionRow)(nil), (*agentRow)(nil), (*grantRow)(nil))
	schema(t, at(t, filepath.Join(t.TempDir(), "x.db")).file, (*projectKeyRow)(nil), (*secretRow)(nil), (*runRow)(nil), (*eventRow)(nil), (*factsRow)(nil), (*debtRow)(nil), (*scheduleRow)(nil))
}

// Every row has the columns of its table, and the other way around.
func schema(t *testing.T, s file, models ...any) {
	t.Helper()
	seen := map[string]bool{"bun_migrations": true, "bun_migration_locks": true, "sqlite_sequence": true}
	for _, m := range models {
		tb := s.db.NewCreateTable().Model(m).GetTableName()
		seen[tb] = true
		var have []string
		if err := s.db.NewRaw("SELECT name FROM pragma_table_info(?)", tb).Scan(t.Context(), &have); err != nil {
			t.Fatal(err)
		}
		// Only what has no such column fails here.
		if err := s.db.NewSelect().Model(m).Limit(1).Scan(t.Context(), new([]map[string]any)); err != nil && !errors.Is(err, sql.ErrNoRows) {
			t.Errorf("%s: %v", tb, err)
		}
		text := s.db.NewSelect().Model(m).String()
		for _, column := range have {
			if !strings.Contains(text, `"`+column+`"`) {
				t.Errorf("%s.%s is not in the row", tb, column)
			}
		}
	}
	var tables []string
	if err := s.db.NewRaw("SELECT name FROM sqlite_master WHERE type = 'table'").Scan(t.Context(), &tables); err != nil {
		t.Fatal(err)
	}
	for _, name := range tables {
		if !seen[name] {
			t.Errorf("the table %s has no row here", name)
		}
	}
}

// Several commands can create the database at the same time, as in a script.
func TestOpenTogether(t *testing.T) {
	path := filepath.Join(t.TempDir(), "x.db")
	var all sync.WaitGroup
	for range 8 {
		all.Go(func() {
			s, err := Open(path)
			if err != nil {
				t.Error(err)
				return
			}
			_ = s.Close()
		})
	}
	all.Wait()
}

// The name of a command comes from the first event that has one.
func TestCommand(t *testing.T) {
	s, ctx := at(t, filepath.Join(t.TempDir(), "x.db")), t.Context()
	id, err := s.StartRun(ctx, Run{By: "ana", Agent: true, Task: "exec", Check: true, Hosts: []string{"web1"}, Steps: 2}, 100)
	if err != nil {
		t.Fatal(err)
	}
	if r, err := s.Run(ctx, id); err != nil || r.Command != "" || r.State != Running || r.By != "ana" || !r.Check || r.Hosts[0] != "web1" {
		t.Errorf("%+v %v", r, err)
	}
	for _, data := range []string{`{"host":"web1"}`, `{"result":{"name":"uptime"}}`, `{"result":{"name":"other"}}`} {
		if _, err := s.AddEvent(ctx, id, []byte(data), []byte{4}); err != nil {
			t.Fatal(err)
		}
	}
	if r, err := s.Runs(ctx, 5); err != nil || len(r) != 1 || r[0].Command != "uptime" {
		t.Errorf("%+v %v", r, err)
	}
}

// One of before the migrations is refused, and stays as it is.
func TestOldDatabase(t *testing.T) {
	path := filepath.Join(t.TempDir(), "x.db")
	s := at(t, path)
	if _, err := s.db.Exec("DROP TABLE bun_migrations"); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(path); err == nil || !strings.Contains(err.Error(), "another version") {
		t.Error(err)
	}
}

func TestNewerDatabase(t *testing.T) {
	path := filepath.Join(t.TempDir(), "x.db")
	s := at(t, path)
	if _, err := s.db.Exec("INSERT INTO bun_migrations (name, group_id) VALUES ('29990101000000', 9)"); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(path); err == nil || !strings.Contains(err.Error(), "another version") {
		t.Error(err)
	}
}

func TestRuns(t *testing.T) {
	s, ctx := at(t, filepath.Join(t.TempDir(), "x.db")), t.Context()
	var last int64
	for range 4 {
		id, err := s.StartRun(ctx, Run{Task: "site", Hosts: []string{"a", "b"}, Steps: 1}, 2)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := s.AddEvent(ctx, id, []byte(`{}`), nil); err != nil {
			t.Fatal(err)
		}
		if err := s.EndRun(ctx, id, &core.Summary{}); err != nil {
			t.Fatal(err)
		}
		last = id
	}
	runs, err := s.Runs(ctx, 10)
	if err != nil || len(runs) != 2 || runs[0].ID != last || runs[0].Summary == nil {
		t.Errorf("%+v %v", runs, err)
	}
	if e, err := s.Events(ctx, 1, 0); err != nil || len(e) != 0 {
		t.Errorf("the events stay after their run: %v %v", e, err)
	}
	if stop, err := s.Alive(ctx, last); err != nil || stop {
		t.Error(stop, err)
	}
	if err := s.CancelRun(ctx, last); err != nil {
		t.Error(err)
	}
	if stop, err := s.Alive(ctx, last); err != nil || !stop {
		t.Error(stop, err)
	}
	if err := s.CancelRun(ctx, 999); !errors.Is(err, ErrNotFound) {
		t.Error(err)
	}
	if _, err := s.Run(ctx, 999); !errors.Is(err, ErrNotFound) {
		t.Error(err)
	}
}

func TestDebtsAndFacts(t *testing.T) {
	s, ctx := at(t, filepath.Join(t.TempDir(), "x.db")), t.Context()
	for _, owed := range []bool{true, true} {
		if err := s.SetDebt(ctx, "t", "h", "n", owed); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.SetDebt(ctx, "t", "h", "m", true); err != nil {
		t.Fatal(err)
	}
	if err := s.SetDebt(ctx, "t", "h", "m", false); err != nil {
		t.Fatal(err)
	}
	if d, err := s.Debts(ctx, "t", "h"); err != nil || len(d) != 1 || d[0] != "n" {
		t.Error(d, err)
	}
	if err := s.ClearDebts(ctx, "t", "h"); err != nil {
		t.Fatal(err)
	}
	if d, err := s.Debts(ctx, "t", "h"); err != nil || len(d) != 0 {
		t.Error(d, err)
	}
	for _, os := range []string{"a", "b"} {
		if err := s.SetFacts(ctx, "h", map[string]string{"os": os}); err != nil {
			t.Fatal(err)
		}
	}
	if f, err := s.Facts(ctx); err != nil || f["h"].Values["os"] != "b" || f["h"].Updated.IsZero() {
		t.Error(f, err)
	}
}

// What a user can do goes away with them, and is replaced as a whole.
func TestAccess(t *testing.T) {
	s, ctx := homeAt(t, filepath.Join(t.TempDir(), "x.db")), t.Context()
	ana := User{Name: "ana", Access: []Access{{Project: "shop", Role: "operator", On: []string{"web"}}, {Project: "all", Role: "viewer"}}}
	add := func(hash string) bool {
		t.Helper()
		ok, err := s.AddUser(ctx, ana, Key{User: "ana", Name: "link"}, []byte(hash))
		if err != nil {
			t.Fatal(err)
		}
		return ok
	}
	if !add("one") || add("two") {
		t.Error("a name is taken only once")
	}
	if a, err := s.Access(ctx, "ana"); err != nil || len(a) != 2 || a[1].On[0] != "web" {
		t.Errorf("%+v %v", a, err)
	}
	if err := s.EditUser(ctx, User{Name: "ana", Access: []Access{{Project: "blog", Role: "admin"}}}); err != nil {
		t.Fatal(err)
	}
	if u, err := s.Users(ctx); err != nil || len(u) != 1 || len(u[0].Access) != 1 || u[0].Access[0].Project != "blog" {
		t.Errorf("%+v %v", u, err)
	}
	if err := s.EditUser(ctx, User{Name: "nobody"}); !errors.Is(err, ErrNotFound) {
		t.Error(err)
	}
	if err := s.DeleteUser(ctx, "ana"); err != nil {
		t.Fatal(err)
	}
	if a, err := s.Access(ctx, "ana"); err != nil || len(a) != 0 {
		t.Errorf("it stayed: %+v %v", a, err)
	}
	if _, _, err := s.KeyByHash(ctx, []byte("one")); !errors.Is(err, ErrNotFound) {
		t.Errorf("the key stayed: %v", err)
	}
}
