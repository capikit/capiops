package migrations

import (
	"context"

	"github.com/uptrace/bun"
)

func init() {
	Project.MustRegister(func(ctx context.Context, db *bun.DB) error {
		_, err := db.NewAddColumn().Table("runs").ColumnExpr("agent BOOLEAN NOT NULL DEFAULT FALSE").Exec(ctx)
		return err
	}, func(ctx context.Context, db *bun.DB) error {
		_, err := db.NewDropColumn().Table("runs").Column("agent").Exec(ctx)
		return err
	})
}
