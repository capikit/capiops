package migrations

import (
	"context"

	"github.com/uptrace/bun"
)

// The second step is a code of an app in the phone, after the password. Its secret
// is closed by the vault. Of the reserve codes, each good once, only the hashes
// are kept.
func init() {
	type step struct {
		bun.BaseModel `bun:"table:second_steps"`
		User          string `bun:",pk"`
		Secret        []byte `bun:",notnull"`
		Last          int64  `bun:",notnull"`
		Wrong         int64  `bun:",notnull"`
		Tried         int64  `bun:",notnull"`
		Created       int64  `bun:",notnull"`
	}
	type code struct {
		bun.BaseModel `bun:"table:reserve_codes"`
		User          string `bun:",pk"`
		Hash          []byte `bun:",pk"`
	}
	Home.MustRegister(func(ctx context.Context, db *bun.DB) error {
		return db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
			for _, model := range []any{(*step)(nil), (*code)(nil)} {
				if _, err := tx.NewCreateTable().Model(model).ForeignKey(`("user") REFERENCES users (name) ON DELETE CASCADE`).Exec(ctx); err != nil {
					return err
				}
			}
			return nil
		})
	}, func(ctx context.Context, db *bun.DB) error {
		return db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
			for _, model := range []any{(*code)(nil), (*step)(nil)} {
				if _, err := tx.NewDropTable().Model(model).IfExists().Exec(ctx); err != nil {
					return err
				}
			}
			return nil
		})
	})
}
