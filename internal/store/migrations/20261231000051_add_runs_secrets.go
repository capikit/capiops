package migrations

import (
	"context"

	"github.com/uptrace/bun"
)

// A run says which secrets it used, by name.
func init() {
	Project.MustRegister(func(ctx context.Context, db *bun.DB) error {
		_, err := db.NewAddColumn().Table("runs").ColumnExpr("secrets TEXT NOT NULL DEFAULT '[]'").Exec(ctx)
		return err
	}, func(ctx context.Context, db *bun.DB) error {
		_, err := db.NewDropColumn().Table("runs").Column("secrets").Exec(ctx)
		return err
	})
}
