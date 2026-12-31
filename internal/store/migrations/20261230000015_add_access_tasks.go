package migrations

import (
	"context"

	"github.com/uptrace/bun"
)

// An operator can have only some tasks. The ones from before go on with all of
// them. Without a list, there is none.
func init() {
	Home.MustRegister(func(ctx context.Context, db *bun.DB) error {
		return db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
			if _, err := tx.NewAddColumn().Table("access").ColumnExpr("tasks TEXT NOT NULL DEFAULT '[]'").Exec(ctx); err != nil {
				return err
			}
			_, err := tx.NewUpdate().Table("access").Set("tasks = ?", `["all"]`).Where("role = 'operator'").Exec(ctx)
			return err
		})
	}, func(ctx context.Context, db *bun.DB) error {
		_, err := db.NewDropColumn().Table("access").Column("tasks").Exec(ctx)
		return err
	})
}
