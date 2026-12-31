package migrations

import (
	"context"

	"github.com/uptrace/bun"
)

// People sign in with a name and a password. One user is the owner. A session is
// of a user or, in the computer of a person, of the key that opened it. A code
// lets somebody choose a password: of a user or, with none, of who is going to be
// the owner.
//
// The browsers that came in with a link have to sign in, so their sessions are
// not kept. The users, what they can do and the keys are.
func init() {
	type session struct {
		bun.BaseModel `bun:"table:sessions"`
		Hash          []byte `bun:",pk"`
		User          string `bun:",nullzero"`
		KeyHash       []byte
		Expires       int64 `bun:",notnull"`
	}
	type code struct {
		bun.BaseModel `bun:"table:codes"`
		User          string `bun:",nullzero"`
		Hash          []byte `bun:",notnull"`
		Expires       int64  `bun:",notnull"`
		Wrong         int64  `bun:",notnull"`
	}
	type before struct {
		bun.BaseModel `bun:"table:sessions"`
		Hash          []byte `bun:",pk"`
		KeyHash       []byte `bun:",notnull"`
		Expires       int64  `bun:",notnull"`
	}
	const user = `("user") REFERENCES users (name) ON DELETE CASCADE`
	all := func(ctx context.Context, tx bun.Tx, queries ...string) error {
		for _, q := range queries {
			if _, err := tx.NewRaw(q).Exec(ctx); err != nil {
				return err
			}
		}
		return nil
	}
	Home.MustRegister(func(ctx context.Context, db *bun.DB) error {
		return db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
			if err := all(ctx, tx,
				`ALTER TABLE users ADD COLUMN owner BOOLEAN NOT NULL DEFAULT FALSE`,
				`ALTER TABLE users ADD COLUMN password_hash TEXT NOT NULL DEFAULT ''`,
				`ALTER TABLE users ADD COLUMN seen INTEGER`,
				`CREATE UNIQUE INDEX users_owner ON users (owner) WHERE owner`,
				`DROP TABLE sessions`,
			); err != nil {
				return err
			}
			for _, model := range []any{(*session)(nil), (*code)(nil)} {
				if _, err := tx.NewCreateTable().Model(model).ForeignKey(user).Exec(ctx); err != nil {
					return err
				}
			}
			return all(ctx, tx, `CREATE UNIQUE INDEX codes_user ON codes (coalesce("user", ''))`)
		})
	}, func(ctx context.Context, db *bun.DB) error {
		return db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
			if err := all(ctx, tx, `DROP TABLE codes`, `DROP TABLE sessions`, `DROP INDEX users_owner`,
				`ALTER TABLE users DROP COLUMN seen`, `ALTER TABLE users DROP COLUMN password_hash`, `ALTER TABLE users DROP COLUMN owner`); err != nil {
				return err
			}
			_, err := tx.NewCreateTable().Model((*before)(nil)).Exec(ctx)
			return err
		})
	})
}
