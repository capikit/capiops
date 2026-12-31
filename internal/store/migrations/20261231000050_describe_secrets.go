package migrations

import (
	"context"

	"github.com/uptrace/bun"
)

// A secret has a kind, fields, and who looks after it. The ones from before are
// one text each, and stay sealed as they are: who made them is not known.
func init() {
	columns := []string{
		"kind TEXT NOT NULL DEFAULT 'text'",
		"public TEXT NOT NULL DEFAULT '{}'",
		`hidden TEXT NOT NULL DEFAULT '["value"]'`,
		"tasks BOOLEAN NOT NULL DEFAULT FALSE",
		"description TEXT NOT NULL DEFAULT ''",
		"created INTEGER",
		"created_by TEXT NOT NULL DEFAULT ''",
		"updated_by TEXT NOT NULL DEFAULT ''",
		"used INTEGER",
		"expires INTEGER",
	}
	Project.MustRegister(func(ctx context.Context, db *bun.DB) error {
		return db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
			for _, c := range columns {
				if _, err := tx.NewAddColumn().Table("secrets").ColumnExpr(c).Exec(ctx); err != nil {
					return err
				}
			}
			return nil
		})
	}, func(ctx context.Context, db *bun.DB) error {
		return db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
			// What was before knows only texts.
			if _, err := tx.NewDelete().Table("secrets").Where("kind <> 'text'").Exec(ctx); err != nil {
				return err
			}
			for _, c := range []string{"kind", "public", "hidden", "tasks", "description", "created", "created_by", "updated_by", "used", "expires"} {
				if _, err := tx.NewDropColumn().Table("secrets").Column(c).Exec(ctx); err != nil {
					return err
				}
			}
			return nil
		})
	})
}
