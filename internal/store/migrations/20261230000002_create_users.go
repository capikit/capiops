package migrations

import "github.com/uptrace/bun"

func init() {
	type row struct {
		bun.BaseModel `bun:"table:users"`
		Name          string `bun:",pk"`
		Created       int64  `bun:",notnull"`
	}
	Home.MustRegister(create((*row)(nil)))
}
