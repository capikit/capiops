package store

import (
	"database/sql"
	"errors"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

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
	schema(t, homeAt(t, filepath.Join(t.TempDir(), "x.db")).file, (*vaultRow)(nil), (*userRow)(nil), (*accessRow)(nil), (*keyRow)(nil), (*sessionRow)(nil), (*codeRow)(nil), (*agentRow)(nil), (*grantRow)(nil), (*auditRow)(nil), (*httpsRow)(nil), (*passkeyRow)(nil), (*stepRow)(nil), (*reserveRow)(nil), (*companyRow)(nil), (*identityRow)(nil))
	schema(t, at(t, filepath.Join(t.TempDir(), "x.db")).file, (*projectKeyRow)(nil), (*secretRow)(nil), (*runRow)(nil), (*eventRow)(nil), (*factsRow)(nil), (*debtRow)(nil), (*scheduleRow)(nil), (*approvalRow)(nil))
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
	if r, err := s.Runs(ctx, Which{}, 5); err != nil || len(r) != 1 || r[0].Command != "uptime" {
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
	runs, err := s.Runs(ctx, Which{}, 10)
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
		ok, err := s.AddUser(ctx, ana, []byte(hash), time.Now().Add(time.Hour))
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
	if err := s.AddKey(ctx, Key{User: "ana", Name: "x"}, []byte("one")); err != nil {
		t.Fatal(err)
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

// The limit counts after the filter, and the last time of a task is never one
// that only looked, was missed or still runs.
func TestWhichRuns(t *testing.T) {
	s, ctx := at(t, filepath.Join(t.TempDir(), "x.db")), t.Context()
	add := func(r Run, sum *core.Summary) int64 {
		t.Helper()
		r.Hosts = []string{"a", "b"}
		id, err := s.StartRun(ctx, r, 100)
		if err != nil {
			t.Fatal(err)
		}
		if sum != nil {
			if err := s.EndRun(ctx, id, sum); err != nil {
				t.Fatal(err)
			}
		}
		return id
	}
	last := func(task string) int64 {
		t.Helper()
		r, err := s.LastRun(ctx, task)
		if errors.Is(err, ErrNotFound) {
			return 0
		}
		if err != nil {
			t.Fatal(err)
		}
		return r.ID
	}
	lose := func(id int64) {
		t.Helper()
		if _, err := s.db.Exec("UPDATE runs SET alive = 0 WHERE id = ?", id); err != nil {
			t.Fatal(err)
		}
	}
	good := &core.Summary{Hosts: []core.HostSummary{{Host: "a"}, {Host: "b"}}}
	bad := &core.Summary{Hosts: []core.HostSummary{{Host: "a"}, {Host: "b", Failed: true}}}
	add(Run{Task: "site"}, bad)                                                                                         // 1
	add(Run{Task: "site"}, good)                                                                                        // 2
	add(Run{Task: "db"}, bad)                                                                                           // 3
	lose(add(Run{Task: "site"}, nil))                                                                                   // 4
	add(Run{Task: "site"}, good)                                                                                        // 5
	add(Run{Task: "site", Check: true}, bad)                                                                            // 6
	add(Run{Task: "site"}, nil)                                                                                         // 7, still running
	if err := s.MissRun(ctx, Schedule{Name: "n", Task: "site", Next: new(time.Now())}, "it was off", 100); err != nil { // 8
		t.Fatal(err)
	}
	for _, x := range []struct {
		which Which
		limit int
		want  []int64
	}{
		{Which{}, 2, []int64{8, 7}},
		{Which{Task: "site"}, 100, []int64{8, 7, 6, 5, 4, 2, 1}},
		{Which{Failed: true}, 100, []int64{6, 4, 3, 1}},
		{Which{Task: "site", Failed: true}, 100, []int64{6, 4, 1}},
		{Which{Task: "site", Failed: true}, 2, []int64{6, 4}},
		{Which{Task: "db", Failed: true}, 1, []int64{3}},
		{Which{Task: "nope"}, 100, nil},
	} {
		runs, err := s.Runs(ctx, x.which, x.limit)
		var got []int64
		for _, r := range runs {
			got = append(got, r.ID)
		}
		if err != nil || !slices.Equal(got, x.want) {
			t.Errorf("%+v: %v %v", x.which, got, err)
		}
	}
	if got := last("site"); got != 5 {
		t.Errorf("the last is %d", got)
	}
	lose(7)
	if got := last("site"); got != 7 {
		t.Errorf("a lost one is skipped: %d", got)
	}
	if got := last("nope"); got != 0 {
		t.Errorf("the last of nothing is %d", got)
	}
}

// Many hosts with long outputs come a part at a time, and nothing is left out.
func TestEventsInParts(t *testing.T) {
	s, ctx := at(t, filepath.Join(t.TempDir(), "x.db")), t.Context()
	run, err := s.StartRun(ctx, Run{Task: "x", Hosts: []string{"a"}}, 10)
	if err != nil {
		t.Fatal(err)
	}
	const all, each = 20, enough / 8
	for range all {
		if _, err := s.AddEvent(ctx, run, []byte("{}"), make([]byte, each)); err != nil {
			t.Fatal(err)
		}
	}
	seen, last := 0, int64(0)
	for {
		part, err := s.Events(ctx, run, last)
		if err != nil {
			t.Fatal(err)
		}
		if len(part) == 0 {
			break
		}
		if len(part) > 9 {
			t.Fatalf("%d MB at once", len(part)*each>>20)
		}
		for _, e := range part {
			if e.ID <= last || len(e.Sealed) != each {
				t.Fatal(e.ID, last, len(e.Sealed))
			}
			last = e.ID
			seen++
		}
	}
	if seen != all {
		t.Errorf("%d of %d", seen, all)
	}
}

// With a full disk nothing is written, and who has a key still comes in.
func TestKeyWithoutWriting(t *testing.T) {
	s, ctx := homeAt(t, filepath.Join(t.TempDir(), "x.db")), t.Context()
	if err := s.AddKey(ctx, Key{Name: "link"}, []byte("hash")); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, "CREATE TRIGGER full BEFORE UPDATE ON api_keys BEGIN SELECT RAISE(ABORT, 'disk is full'); END"); err != nil {
		t.Fatal(err)
	}
	if k, _, err := s.KeyByHash(ctx, []byte("hash")); err != nil || k.Name != "link" {
		t.Error(k, err)
	}
}

// The history also forgets what was lost, but never what still runs.
func TestForgetLost(t *testing.T) {
	s, ctx := at(t, filepath.Join(t.TempDir(), "x.db")), t.Context()
	var ids []int64
	for range 3 {
		id, err := s.StartRun(ctx, Run{Task: "x", Hosts: []string{"a"}}, 1)
		if err != nil {
			t.Fatal(err)
		}
		if ids = append(ids, id); len(ids) == 1 { // its program died
			if _, err := s.db.NewUpdate().Model((*runRow)(nil)).Set("alive = 1").Where("id = ?", id).Exec(ctx); err != nil {
				t.Fatal(err)
			}
		}
	}
	if _, err := s.Run(ctx, ids[0]); !errors.Is(err, ErrNotFound) {
		t.Error("the lost one stays forever:", err)
	}
	if _, err := s.Run(ctx, ids[1]); err != nil {
		t.Error("it forgot one that still runs:", err)
	}
}
