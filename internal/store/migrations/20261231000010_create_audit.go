package migrations

import (
	"context"

	"github.com/uptrace/bun"
)

// The audit is who changed what. It has no link to the users or the projects,
// so what a deleted one did stays.
func init() {
	type row struct {
		bun.BaseModel `bun:"table:audit"`
		ID            int64  `bun:",pk,autoincrement"`
		Happened      int64  `bun:",notnull"`
		ByUser        string `bun:",notnull"`
		Agent         bool   `bun:",notnull"`
		Address       string `bun:",notnull"`
		Project       string `bun:",notnull"`
		Action        string `bun:",notnull"`
		Target        string `bun:",notnull"`
		Before        string `bun:",notnull"`
		After         string `bun:",notnull"`
		Detail        string `bun:",notnull"`
	}
	Home.MustRegister(func(ctx context.Context, db *bun.DB) error {
		if _, err := db.NewCreateTable().Model((*row)(nil)).Exec(ctx); err != nil {
			return err
		}
		_, err := db.NewCreateIndex().Model((*row)(nil)).Index("audit_happened").Column("happened").Exec(ctx)
		return err
	}, func(ctx context.Context, db *bun.DB) error {
		_, err := db.NewDropTable().Model((*row)(nil)).IfExists().Exec(ctx)
		return err
	})
}
