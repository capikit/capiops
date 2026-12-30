package migrations

import "github.com/uptrace/bun"

func init() {
	type row struct {
		bun.BaseModel `bun:"table:sessions"`
		Hash          []byte `bun:",pk"`
		KeyHash       []byte `bun:",notnull"`
		Expires       int64  `bun:",notnull"`
	}
	Home.MustRegister(create((*row)(nil)))
}
