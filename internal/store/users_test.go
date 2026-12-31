package store

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/capikit/capiops/internal/store/migrations"
	"github.com/uptrace/bun/migrate"
)

// A database from before the operators had tasks opens with nothing lost: who
// could run all the tasks still can.
func TestAccessFromBefore(t *testing.T) {
	path, before := filepath.Join(t.TempDir(), "home.db"), migrate.NewMigrations()
	for _, m := range migrations.Home.Sorted() {
		if m.Name < "20261230000015" {
			before.Add(m)
		}
	}
	old, err := open(path, before)
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{
		`INSERT INTO users (name, created) VALUES ('ana', 1), ('maria', 2)`,
		`INSERT INTO access ("user", project, role, places) VALUES ('ana', 'all', 'admin', '[]'), ('maria', 'blog', 'viewer', '[]'), ('maria', 'shop', 'operator', '["web","db"]')`,
	} {
		if _, err := old.db.ExecContext(t.Context(), q); err != nil {
			t.Fatal(err)
		}
	}
	if err := old.Close(); err != nil {
		t.Fatal(err)
	}
	for range 2 { // and once more, with nothing to change
		s, err := OpenHome(path)
		if err != nil {
			t.Fatal(err)
		}
		u, err := s.Users(t.Context())
		if err != nil || len(u) != 2 || len(u[0].Access) != 1 || len(u[1].Access) != 2 {
			t.Fatalf("%+v %v", u, err)
		}
		if a := u[0].Access[0]; a.Role != "admin" || a.Tasks != nil {
			t.Errorf("%+v", a)
		}
		if a := u[1].Access[0]; a.Role != "viewer" || a.Tasks != nil {
			t.Errorf("%+v", a)
		}
		if a := u[1].Access[1]; a.Role != "operator" || !slices.Equal(a.On, []string{"web", "db"}) || !slices.Equal(a.Tasks, []string{"all"}) {
			t.Errorf("%+v", a)
		}
		if err := s.Close(); err != nil {
			t.Fatal(err)
		}
	}
}
