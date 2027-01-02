package migrations

import "github.com/uptrace/bun"

// A passkey opens the door for a person, in the address where it was made. Nothing
// in it is secret: the secret never leaves their device.
func init() {
	type row struct {
		bun.BaseModel `bun:"table:passkeys"`
		ID            []byte `bun:",pk"`
		User          string `bun:",notnull"`
		Name          string `bun:",notnull"`
		Domain        string `bun:",notnull"`
		Handle        []byte `bun:",notnull"`
		Credential    string `bun:",notnull"`
		Created       int64  `bun:",notnull"`
		Used          *int64
	}
	Home.MustRegister(create((*row)(nil), func(q *bun.CreateTableQuery) *bun.CreateTableQuery {
		return q.ForeignKey(`("user") REFERENCES users (name) ON DELETE CASCADE`)
	}))
}
