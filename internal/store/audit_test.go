package store

import (
	"context"
	"errors"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/uptrace/bun/migrate"

	"github.com/capikit/capiops/internal/core"
	"github.com/capikit/capiops/internal/project"
	"github.com/capikit/capiops/internal/store/migrations"
)

const year = 365 * 24 * time.Hour

func targets(all []Change) (out []string) {
	for _, c := range all {
		out = append(out, c.Target)
	}
	return out
}

// The limit counts after the filter, and who sees only some projects never sees
// what is of none.
func TestWhichChanges(t *testing.T) {
	s, ctx := homeAt(t, filepath.Join(t.TempDir(), "x.db")), t.Context()
	add := func(c Change) {
		t.Helper()
		if err := s.AddChange(ctx, c, year); err != nil {
			t.Fatal(err)
		}
	}
	add(Change{Target: "1", Project: "shop"})
	add(Change{Target: "2", Project: "shop", By: "ana"})
	time.Sleep(5 * time.Millisecond)
	half := time.Now()
	add(Change{Target: "3", Project: "blog", By: "ana", Agent: true})
	add(Change{Target: "4", By: "owner"})
	for _, x := range []struct {
		which WhichChanges
		limit int
		want  []string
	}{
		{WhichChanges{}, 9, []string{"4", "3", "2", "1"}},
		{WhichChanges{Project: "shop"}, 1, []string{"2"}},
		{WhichChanges{User: "ana"}, 9, []string{"3", "2"}},
		{WhichChanges{User: "owner"}, 9, []string{"4", "1"}},
		{WhichChanges{Since: half}, 9, []string{"4", "3"}},
		{WhichChanges{Until: half}, 9, []string{"2", "1"}},
		{WhichChanges{In: []string{"shop"}}, 9, []string{"2", "1"}},
		{WhichChanges{In: []string{"shop"}, Project: "blog"}, 9, nil},
		{WhichChanges{In: []string{}}, 9, nil},
		{WhichChanges{In: []string{""}}, 9, nil},
	} {
		got, err := s.Changes(ctx, x.which, x.limit)
		if err != nil || !slices.Equal(targets(got), x.want) {
			t.Errorf("%+v: %v %v", x.which, targets(got), err)
		}
	}
	all, _ := s.Changes(ctx, WhichChanges{}, 9)
	if all[0].Who() != "owner" || all[1].Who() != "ana, with an AI agent" || all[3].Who() != "the owner" {
		t.Errorf("%+v", all)
	}
}

func TestOldChangesGo(t *testing.T) {
	s, ctx := homeAt(t, filepath.Join(t.TempDir(), "x.db")), t.Context()
	put := func(target string, keep time.Duration) {
		t.Helper()
		if err := s.AddChange(ctx, Change{Target: target}, keep); err != nil {
			t.Fatal(err)
		}
	}
	put("old", year)
	if _, err := s.db.Exec("UPDATE audit SET happened = ?", time.Now().Add(-40*24*time.Hour).UnixMilli()); err != nil {
		t.Fatal(err)
	}
	put("a", year)
	put("b", 0) // the settings could not be read
	if all, err := s.Changes(ctx, WhichChanges{}, 9); err != nil || len(all) != 3 {
		t.Errorf("%+v %v", all, err)
	}
	put("c", 30*24*time.Hour)
	if all, err := s.Changes(ctx, WhichChanges{}, 9); err != nil || !slices.Equal(targets(all), []string{"c", "b", "a"}) {
		t.Errorf("%+v %v", all, err)
	}
}

// Both are kept, or none.
func TestChangeWithItsLine(t *testing.T) {
	s, ctx := homeAt(t, filepath.Join(t.TempDir(), "x.db")), t.Context()
	user := func(name string) func(context.Context) error {
		return func(ctx context.Context) error {
			_, err := s.AddUser(ctx, User{Name: name}, Key{User: name, Name: "link"}, []byte(name))
			return err
		}
	}
	if err := s.WithChange(ctx, &Change{Target: "ana"}, year, user("ana")); err != nil {
		t.Fatal(err)
	}
	failed := errors.New("no")
	if err := s.WithChange(ctx, &Change{Target: "x"}, year, func(context.Context) error { return failed }); !errors.Is(err, failed) {
		t.Error(err)
	}
	if err := s.WithChange(ctx, &Change{Target: "x"}, year, func(context.Context) error { return nil }); err == nil {
		t.Error("a function that writes no line has to be found")
	}
	if all, err := s.Changes(ctx, WhichChanges{}, 9); err != nil || !slices.Equal(targets(all), []string{"ana"}) {
		t.Errorf("%+v %v", all, err)
	}
	if _, err := s.db.Exec("DROP TABLE audit"); err != nil {
		t.Fatal(err)
	}
	if err := s.WithChange(ctx, &Change{Target: "bia"}, year, user("bia")); err == nil {
		t.Error("it said that it worked")
	}
	if u, err := s.Users(ctx); err != nil || len(u) != 1 {
		t.Errorf("%+v %v", u, err)
	}
}

// The first releases had no audit and no files of a run. Their databases open
// with all that they had.
func TestDatabaseOfFirstRelease(t *testing.T) {
	before := func(all *migrate.Migrations) *migrate.Migrations {
		old := migrate.NewMigrations()
		for _, m := range all.Sorted() {
			if m.Name <= "20261230000014" {
				old.Add(m)
			}
		}
		return old
	}
	dir, ctx := t.TempDir(), t.Context()
	fill := func(name string, schema *migrate.Migrations, lines ...string) string {
		t.Helper()
		path := filepath.Join(dir, name)
		f, err := open(path, before(schema))
		if err != nil {
			t.Fatal(err)
		}
		for _, line := range lines {
			if _, err := f.db.Exec(line); err != nil {
				t.Fatal(line, err)
			}
		}
		if err := f.Close(); err != nil {
			t.Fatal(err)
		}
		return path
	}
	h := homeAt(t, fill("home.db", migrations.Home,
		`INSERT INTO users (name, created) VALUES ('ana', 1)`,
		`INSERT INTO access ("user", project, role, places) VALUES ('ana', 'shop', 'operator', '["web"]')`,
		`INSERT INTO api_keys ("user", name, prefix, key_hash, read_only, created) VALUES ('ana', 'link', 'cops_AAAA', x'01', 0, 1)`))
	if u, err := h.Users(ctx); err != nil || len(u) != 1 || u[0].Access[0].On[0] != "web" {
		t.Errorf("%+v %v", u, err)
	}
	if k, _, err := h.KeyByHash(ctx, []byte{1}); err != nil || k.Name != "link" {
		t.Errorf("%+v %v", k, err)
	}
	if err := h.AddChange(ctx, Change{Target: "x"}, year); err != nil {
		t.Error(err)
	}
	s := at(t, fill("project.db", migrations.Project,
		`INSERT INTO runs (started, task, is_check, hosts, steps, alive, cancel, by_user) VALUES (1, 'site', 0, '["a"]', 1, 1, 0, '')`,
		`INSERT INTO runs (started, ended, task, is_check, hosts, steps, alive, cancel, by_user, summary) VALUES (1, 2, 'halt', 0, '["a","b"]', 1, 1, 1, '',
			'{"task":"halt","hosts":[{"host":"b","ok":2,"failed":false,"took_ns":9000000001},{"host":"a","ok":1,"failed":true,"error":"interrupted","took_ns":9000000002}]}')`,
		`INSERT INTO runs (started, ended, task, is_check, hosts, steps, alive, cancel, by_user, summary) VALUES (1, 2, 'bad', 0, '["a"]', 1, 1, 0, '', '{"hosts":[{"host":"a","failed":true,"error":"no"}]}')`,
		`INSERT INTO events (run, data) VALUES (2, '{"host":"a","error":"interrupted"}')`,
		`INSERT INTO schedules (name, task, times, hosts, vars, paused, next) VALUES ('nightly', 'site', '0 3 * * *', '[]', '{}', 0, 1)`))
	if x, err := s.Schedules(ctx); err != nil || len(x) != 1 || x[0].Task != "site" || x[0].Approval != nil {
		t.Errorf("%+v %v", x, err)
	}
	if a, err := s.AddApproval(ctx, Approval{Task: "site", Schedule: "nightly", Hosts: []string{"a"}, Protected: []string{"a"}}, 100); err != nil {
		t.Error(err)
	} else if x, err := s.Schedules(ctx); err != nil || x[0].Approval == nil || x[0].Approval.ID != a {
		t.Errorf("%+v %v", x, err)
	}
	if r, err := s.Runs(ctx, Which{Task: "site"}, 5); err != nil || len(r) != 1 || r[0].Task != "site" || len(r[0].Files) != 0 {
		t.Errorf("%+v %v", r, err)
	}
	// What was stopped is not a failure anymore, and nothing else of it changed.
	halted := []core.HostSummary{{Host: "b", OK: 2, Took: 9000000001}, {Host: "a", OK: 1, Stopped: true, Error: "interrupted", Took: 9000000002}}
	if r, err := s.Run(ctx, 2); err != nil || !slices.Equal(r.Summary.Hosts, halted) {
		t.Errorf("%+v %v", r, err)
	}
	if r, err := s.Runs(ctx, Which{Failed: true, Task: "halt"}, 5); err != nil || len(r) != 0 {
		t.Errorf("%+v %v", r, err)
	}
	if r, err := s.Runs(ctx, Which{Failed: true, Task: "bad"}, 5); err != nil || len(r) != 1 || !r[0].Summary.Hosts[0].Failed {
		t.Errorf("%+v %v", r, err)
	}
	var event string
	if err := s.db.NewRaw("SELECT data FROM events").Scan(ctx, &event); err != nil || event != `{"host":"a","error":"interrupted","stopped":true}` {
		t.Errorf("%s %v", event, err)
	}
	made := []project.Used{{File: "tasks/site.yaml", Mark: "aa"}}
	id, err := s.StartRun(ctx, Run{Task: "site", Hosts: []string{"a"}, Files: made}, 100)
	if err != nil {
		t.Fatal(err)
	}
	if r, err := s.Run(ctx, id); err != nil || !slices.Equal(r.Files, made) {
		t.Errorf("%+v %v", r, err)
	}
	made = append(made, project.Used{File: "tasks/other.yaml", Mark: "bb"})
	if err := s.SetRunFiles(ctx, id, made); err != nil {
		t.Fatal(err)
	}
	if r, err := s.Run(ctx, id); err != nil || !slices.Equal(r.Files, made) {
		t.Errorf("%+v %v", r, err)
	}
}
