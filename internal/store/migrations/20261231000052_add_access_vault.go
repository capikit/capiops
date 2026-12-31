package migrations

import (
	"context"

	"github.com/uptrace/bun"
)

// Somebody who is not an admin can look after the secrets. Nobody can from
// before.
func init() {
	Home.MustRegister(func(ctx context.Context, db *bun.DB) error {
		_, err := db.NewAddColumn().Table("access").ColumnExpr("vault BOOLEAN NOT NULL DEFAULT FALSE").Exec(ctx)
		return err
	}, func(ctx context.Context, db *bun.DB) error {
		_, err := db.NewDropColumn().Table("access").Column("vault").Exec(ctx)
		return err
	})
}
