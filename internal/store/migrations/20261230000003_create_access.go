package migrations

import "github.com/uptrace/bun"

func init() {
	type row struct {
		bun.BaseModel `bun:"table:access"`
		User          string `bun:",pk"`
		Project       string `bun:",pk"`
		Role          string `bun:",notnull"`
		Places        string `bun:",notnull"`
	}
	Home.MustRegister(create((*row)(nil), func(q *bun.CreateTableQuery) *bun.CreateTableQuery {
		return q.ForeignKey(`("user") REFERENCES users (name) ON DELETE CASCADE`)
	}))
}
