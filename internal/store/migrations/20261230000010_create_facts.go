package migrations

import "github.com/uptrace/bun"

func init() {
	type row struct {
		bun.BaseModel `bun:"table:facts"`
		Host          string `bun:",pk"`
		Data          string `bun:",notnull"`
		Updated       int64  `bun:",notnull"`
	}
	Project.MustRegister(create((*row)(nil)))
}
