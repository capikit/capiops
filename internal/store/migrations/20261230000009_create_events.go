package migrations

import (
	"context"

	"github.com/uptrace/bun"
)

func init() {
	type row struct {
		bun.BaseModel `bun:"table:events"`
		ID            int64  `bun:",pk,autoincrement"`
		Run           int64  `bun:",notnull"`
		Data          string `bun:",notnull"`
		Output        []byte
	}
	table, down := create((*row)(nil), func(q *bun.CreateTableQuery) *bun.CreateTableQuery {
		return q.ForeignKey("(run) REFERENCES runs (id) ON DELETE CASCADE")
	})
	Project.MustRegister(func(ctx context.Context, db *bun.DB) error {
		if err := table(ctx, db); err != nil {
			return err
		}
		_, err := db.NewCreateIndex().Model((*row)(nil)).Index("events_run").Column("run", "id").Exec(ctx)
		return err
	}, down)
}
