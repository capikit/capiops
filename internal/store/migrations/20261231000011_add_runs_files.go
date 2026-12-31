package migrations

import (
	"context"

	"github.com/uptrace/bun"
)

// The files that an execution was made of, with the fingerprint of each one.
func init() {
	Project.MustRegister(func(ctx context.Context, db *bun.DB) error {
		_, err := db.NewAddColumn().Table("runs").ColumnExpr("files TEXT NOT NULL DEFAULT '[]'").Exec(ctx)
		return err
	}, func(ctx context.Context, db *bun.DB) error {
		_, err := db.NewDropColumn().Table("runs").Column("files").Exec(ctx)
		return err
	})
}
