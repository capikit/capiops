package migrations

import (
	"context"

	"github.com/uptrace/bun"
)

// A schedule runs a task by itself, in a server. What it ran, or missed, is in
// the runs, with its name.
func init() {
	type row struct {
		bun.BaseModel `bun:"table:schedules"`
		ID            int64  `bun:",pk,autoincrement"`
		Name          string `bun:",notnull,unique"`
		Task          string `bun:",notnull"`
		Hosts         string `bun:",notnull"`
		Vars          string `bun:",notnull"`
		Times         string `bun:",notnull"`
		Paused        bool   `bun:",notnull"`
		Next          int64  `bun:",notnull"`
	}
	columns := []string{"schedule TEXT NOT NULL DEFAULT ''", "note TEXT NOT NULL DEFAULT ''"}
	Project.MustRegister(func(ctx context.Context, db *bun.DB) error {
		for _, column := range columns {
			if _, err := db.NewAddColumn().Table("runs").ColumnExpr(column).Exec(ctx); err != nil {
				return err
			}
		}
		_, err := db.NewCreateTable().Model((*row)(nil)).Exec(ctx)
		return err
	}, func(ctx context.Context, db *bun.DB) error {
		for _, column := range []string{"schedule", "note"} {
			if _, err := db.NewDropColumn().Table("runs").Column(column).Exec(ctx); err != nil {
				return err
			}
		}
		_, err := db.NewDropTable().Model((*row)(nil)).IfExists().Exec(ctx)
		return err
	})
}
