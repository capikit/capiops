package migrations

import "github.com/uptrace/bun"

func init() {
	type row struct {
		bun.BaseModel `bun:"table:runs"`
		ID            int64  `bun:",pk,autoincrement"`
		ByUser        string `bun:",notnull"`
		Task          string `bun:",notnull"`
		IsCheck       bool   `bun:",notnull"`
		Hosts         string `bun:",notnull"`
		Steps         int    `bun:",notnull"`
		Started       int64  `bun:",notnull"`
		Alive         int64  `bun:",notnull"`
		Ended         *int64
		Cancel        bool `bun:",notnull"`
		Summary       *string
	}
	Project.MustRegister(create((*row)(nil)))
}
