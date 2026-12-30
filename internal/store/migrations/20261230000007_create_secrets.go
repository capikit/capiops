package migrations

import "github.com/uptrace/bun"

func init() {
	type row struct {
		bun.BaseModel `bun:"table:secrets"`
		Name          string `bun:",pk"`
		Sealed        []byte `bun:",notnull"`
		Updated       int64  `bun:",notnull"`
	}
	Project.MustRegister(create((*row)(nil)))
}
