package migrations

import "github.com/uptrace/bun"

func init() {
	type row struct {
		bun.BaseModel `bun:"table:debts"`
		Task          string `bun:",pk"`
		Host          string `bun:",pk"`
		Name          string `bun:",pk"`
	}
	Project.MustRegister(create((*row)(nil)))
}
