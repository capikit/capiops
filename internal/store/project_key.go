package store

import (
	"context"

	"github.com/uptrace/bun"
)

// projectKeyRow is the key that seals what is of this project, wrapped by the
// one of the home. There is only one.
type projectKeyRow struct {
	bun.BaseModel `bun:"table:project_key"`
	ID            int    `bun:",pk"`
	Wrapped       []byte `bun:",notnull"`
}

func (s *Store) Key(ctx context.Context) (wrapped []byte, err error) {
	var r projectKeyRow
	err = s.db.NewSelect().Model(&r).Limit(1).Scan(ctx)
	return r.Wrapped, notFound(err)
}

// SetKey keeps the first one. With replace, it changes the one that is there.
func (s *Store) SetKey(ctx context.Context, wrapped []byte, replace bool) error {
	q := s.db.NewInsert().Model(&projectKeyRow{ID: 1, Wrapped: wrapped})
	if replace {
		q = q.On("CONFLICT (id) DO UPDATE").Set("wrapped = EXCLUDED.wrapped")
	} else {
		q = q.On("CONFLICT (id) DO NOTHING")
	}
	_, err := q.Exec(ctx)
	return err
}
