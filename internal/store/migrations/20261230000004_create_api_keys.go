package migrations

import "github.com/uptrace/bun"

func init() {
	type row struct {
		bun.BaseModel `bun:"table:api_keys"`
		ID            int64  `bun:",pk,autoincrement"`
		User          string `bun:",nullzero"`
		Name          string `bun:",notnull"`
		Prefix        string `bun:",notnull"`
		KeyHash       []byte `bun:",notnull,unique"`
		ReadOnly      bool   `bun:",notnull"`
		Created       int64  `bun:",notnull"`
		Used          *int64
	}
	Home.MustRegister(create((*row)(nil), func(q *bun.CreateTableQuery) *bun.CreateTableQuery {
		return q.ForeignKey(`("user") REFERENCES users (name) ON DELETE CASCADE`)
	}))
}
