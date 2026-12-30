package store

import (
	"context"
	"errors"
	"fmt"

	"github.com/uptrace/bun/migrate"
)

// Until the first release, the tables change without keeping what was there.
var errOther = errors.New("was made by another version of capiops. Use that one, or move the file to another place to start again without its secrets, users and history")

// migrate brings the database to the schema of this version. Every command
// opens the database, so it only reads when there is nothing to do. Open has the
// lock.
func (s file) migrate(ctx context.Context, schema *migrate.Migrations) error {
	pending, err := s.pending(ctx, schema)
	if err != nil || !pending {
		return err
	}
	m := migrate.NewMigrator(s.db, schema, migrate.WithMarkAppliedOnSuccess(true))
	if err := m.Init(ctx); err != nil {
		return fmt.Errorf("init migrations: %w", err)
	}
	_, err = m.Migrate(ctx)
	return err
}

func (s file) pending(ctx context.Context, schema *migrate.Migrations) (bool, error) {
	var there int
	if err := s.db.NewSelect().Table("sqlite_master").ColumnExpr("count(*)").Where("name = 'bun_migrations'").Scan(ctx, &there); err != nil {
		return false, err
	}
	if there == 0 {
		var tables int
		err := s.db.NewSelect().Table("sqlite_master").ColumnExpr("count(*)").Where("type = 'table'").Scan(ctx, &tables)
		if err == nil && tables > 0 {
			err = errOther
		}
		return true, err
	}
	var done []string
	if err := s.db.NewSelect().Table("bun_migrations").Column("name").Scan(ctx, &done); err != nil {
		return false, err
	}
	missing := map[string]bool{}
	for _, m := range schema.Sorted() {
		missing[m.Name] = true
	}
	for _, name := range done {
		if !missing[name] {
			return false, errOther
		}
		delete(missing, name)
	}
	return len(missing) > 0, nil
}
