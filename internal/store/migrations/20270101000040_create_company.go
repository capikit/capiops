package migrations

import (
	"context"

	"github.com/uptrace/bun"
)

// The login of a company: how to reach it, with its secrets closed by the vault,
// and who each person of it is here. They are known by what never changes there,
// and not by the name.
func init() {
	type company struct {
		bun.BaseModel `bun:"table:company"`
		ID            int    `bun:",pk"`
		Settings      string `bun:",notnull"`
		OIDCSecret    []byte `bun:"oidc_secret"`
		LDAPPassword  []byte `bun:"ldap_password"`
	}
	type identity struct {
		bun.BaseModel `bun:"table:identities"`
		Provider      string `bun:",pk"`
		Subject       string `bun:",pk"`
		User          string `bun:",notnull"`
		Made          bool   `bun:",notnull"`
		Groups        string `bun:",notnull"`
		Seen          int64  `bun:",notnull"`
		Known         []byte `bun:",notnull"`
		Created       int64  `bun:",notnull"`
	}
	Home.MustRegister(func(ctx context.Context, db *bun.DB) error {
		return db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
			if _, err := tx.NewCreateTable().Model((*company)(nil)).Exec(ctx); err != nil {
				return err
			}
			_, err := tx.NewCreateTable().Model((*identity)(nil)).ForeignKey(`("user") REFERENCES users (name) ON DELETE CASCADE`).Exec(ctx)
			return err
		})
	}, func(ctx context.Context, db *bun.DB) error {
		return db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
			for _, model := range []any{(*identity)(nil), (*company)(nil)} {
				if _, err := tx.NewDropTable().Model(model).IfExists().Exec(ctx); err != nil {
					return err
				}
			}
			return nil
		})
	})
}
