package migrations

import "github.com/uptrace/bun"

func init() {
	type row struct {
		bun.BaseModel `bun:"table:project_key"`
		ID            int    `bun:",pk"`
		Wrapped       []byte `bun:",notnull"`
	}
	Project.MustRegister(create((*row)(nil)))
}
