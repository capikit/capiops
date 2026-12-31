package migrations

import (
	"context"

	"github.com/uptrace/bun"
)

// What waits for another person before it runs. An execution keeps who approved
// it, and a schedule the last request about it.
func init() {
	type row struct {
		bun.BaseModel `bun:"table:approvals"`
		ID            int64  `bun:",pk,autoincrement"`
		State         string `bun:",notnull"`
		Asked         int64  `bun:",notnull"`
		ByUser        string `bun:",notnull"`
		UserSince     int64  `bun:",notnull"`
		Role          string `bun:",notnull"`
		Agent         bool   `bun:",notnull"`
		Reason        string `bun:",notnull"`
		Task          string `bun:",notnull"`
		Command       string `bun:",notnull"`
		Schedule      string `bun:",notnull"`
		Hosts         string `bun:",notnull"`
		Protected     string `bun:",notnull"`
		Vars          string `bun:",notnull"`
		Box           []byte
		Sudo          bool   `bun:",notnull"`
		Trace         bool   `bun:",notnull"`
		Forks         int    `bun:",notnull"`
		SSHConfig     string `bun:"ssh_config,notnull"`
		Files         string `bun:",notnull"`
		Decided       *int64
		DecidedBy     string `bun:",notnull"`
		Note          string `bun:",notnull"`
		Run           int64  `bun:",notnull"`
	}
	columns := []struct{ table, name, kind string }{
		{"runs", "approval", "INTEGER NOT NULL DEFAULT 0"},
		{"runs", "approved_by", "TEXT NOT NULL DEFAULT ''"},
		{"schedules", "approval", "INTEGER NOT NULL DEFAULT 0"},
	}
	Project.MustRegister(func(ctx context.Context, db *bun.DB) error {
		for _, c := range columns {
			if _, err := db.NewAddColumn().Table(c.table).ColumnExpr(c.name + " " + c.kind).Exec(ctx); err != nil {
				return err
			}
		}
		_, err := db.NewCreateTable().Model((*row)(nil)).Exec(ctx)
		return err
	}, func(ctx context.Context, db *bun.DB) error {
		for _, c := range columns {
			if _, err := db.NewDropColumn().Table(c.table).Column(c.name).Exec(ctx); err != nil {
				return err
			}
		}
		_, err := db.NewDropTable().Model((*row)(nil)).IfExists().Exec(ctx)
		return err
	})
}
