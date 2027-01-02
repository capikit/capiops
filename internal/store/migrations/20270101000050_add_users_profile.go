package migrations

import (
	"context"

	"github.com/uptrace/bun"
)

// How a user is called in the pages, and an e-mail to sign in with, which is of
// only one of them. Who is from before has neither, and goes by the name.
func init() {
	Home.MustRegister(func(ctx context.Context, db *bun.DB) error {
		return db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
			for _, column := range []string{"full_name", "email"} {
				if _, err := tx.NewAddColumn().Table("users").ColumnExpr("? TEXT NOT NULL DEFAULT ''", bun.Ident(column)).Exec(ctx); err != nil {
					return err
				}
			}
			_, err := tx.NewCreateIndex().Table("users").Index("users_email").Unique().Column("email").Where("email != ''").Exec(ctx)
			return err
		})
	}, func(ctx context.Context, db *bun.DB) error {
		return db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
			_, err := tx.NewDropIndex().Index("users_email").IfExists().Exec(ctx)
			for _, column := range []string{"full_name", "email"} {
				if err == nil {
					_, err = tx.NewDropColumn().Table("users").Column(column).Exec(ctx)
				}
			}
			return err
		})
	})
}
