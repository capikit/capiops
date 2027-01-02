package migrations

import (
	"context"

	"github.com/uptrace/bun"
)

// The name of a server, and the certificate that a public authority gave it. There
// is only one. The token, the account and the certificate are closed by the vault.
func init() {
	type row struct {
		bun.BaseModel `bun:"table:https"`
		ID            int    `bun:",pk"`
		Provider      string `bun:",notnull"`
		Domain        string `bun:",notnull"`
		IP            string `bun:"ip,notnull"`
		Token         []byte `bun:",notnull"`
		Pointed       string `bun:",notnull"`
		Account       []byte
		Certificate   []byte
		Failures      int    `bun:",notnull"`
		Next          int64  `bun:",notnull"`
		Error         string `bun:",notnull"`
		Resolves      *bool
	}
	Home.MustRegister(func(ctx context.Context, db *bun.DB) error {
		_, err := db.NewCreateTable().Model((*row)(nil)).Exec(ctx)
		return err
	}, func(ctx context.Context, db *bun.DB) error {
		_, err := db.NewDropTable().Model((*row)(nil)).IfExists().Exec(ctx)
		return err
	})
}
