package migrations

import "github.com/uptrace/bun"

func init() {
	type row struct {
		bun.BaseModel `bun:"table:vault"`
		ID            int    `bun:",pk"`
		Params        string `bun:",notnull"`
		Wrapped       []byte `bun:",notnull"`
	}
	Home.MustRegister(create((*row)(nil)))
}
