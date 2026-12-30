package migrations

import (
	"context"

	"github.com/uptrace/bun"
)

// An AI agent that comes in through the browser is a client, and each time that
// a person lets it in is a grant, with a key that ends soon and is renewed.
func init() {
	type client struct {
		bun.BaseModel `bun:"table:agent_clients"`
		ID            string `bun:",pk"`
		Name          string `bun:",notnull"`
		Redirects     string `bun:",notnull"`
		Used          int64  `bun:",notnull"`
	}
	type grant struct {
		bun.BaseModel `bun:"table:agent_grants"`
		ID            string `bun:",pk"`
		Client        string `bun:",notnull"`
		KeyID         int64  `bun:",notnull,unique"`
		RefreshHash   []byte `bun:",notnull"`
		Expires       int64  `bun:",notnull"`
	}
	Home.MustRegister(func(ctx context.Context, db *bun.DB) error {
		for _, column := range []string{"agent BOOLEAN NOT NULL DEFAULT FALSE", "expires INTEGER"} {
			if _, err := db.NewAddColumn().Table("api_keys").ColumnExpr(column).Exec(ctx); err != nil {
				return err
			}
		}
		if _, err := db.NewCreateTable().Model((*client)(nil)).Exec(ctx); err != nil {
			return err
		}
		_, err := db.NewCreateTable().Model((*grant)(nil)).
			ForeignKey(`("client") REFERENCES agent_clients (id) ON DELETE CASCADE`).
			ForeignKey(`("key_id") REFERENCES api_keys (id) ON DELETE CASCADE`).Exec(ctx)
		return err
	}, func(ctx context.Context, db *bun.DB) error {
		for _, model := range []any{(*grant)(nil), (*client)(nil)} {
			if _, err := db.NewDropTable().Model(model).IfExists().Exec(ctx); err != nil {
				return err
			}
		}
		for _, column := range []string{"agent", "expires"} {
			if _, err := db.NewDropColumn().Table("api_keys").Column(column).Exec(ctx); err != nil {
				return err
			}
		}
		return nil
	})
}
