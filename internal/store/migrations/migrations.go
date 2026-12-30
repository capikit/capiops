// Package migrations holds the schema of the database, one migration per file:
// <YYYYMMDDHHMMSS>_<what>.go, applied in that order (bun records each one in
// bun_migrations). After a release, a change is a new file, never an edit.
//
// A migration declares its own copy of the table, so what it creates is fixed:
// the rows of package store change with the code, these do not.
package migrations

import (
	"context"

	"github.com/uptrace/bun"
	"github.com/uptrace/bun/migrate"
)

// Home has the tables of the directory with all projects, and Project the ones
// of each project. The files of this package register them.
var (
	Home    = migrate.NewMigrations()
	Project = migrate.NewMigrations()
)

// create makes a table, and drops it on the way down.
func create(model any, more ...func(*bun.CreateTableQuery) *bun.CreateTableQuery) (up, down migrate.MigrationFunc) {
	up = func(ctx context.Context, db *bun.DB) error {
		q := db.NewCreateTable().Model(model)
		for _, change := range more {
			q = change(q)
		}
		_, err := q.Exec(ctx)
		return err
	}
	down = func(ctx context.Context, db *bun.DB) error {
		_, err := db.NewDropTable().Model(model).IfExists().Exec(ctx)
		return err
	}
	return up, down
}
