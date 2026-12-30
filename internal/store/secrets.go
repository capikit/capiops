package store

import (
	"context"
	"time"

	"github.com/uptrace/bun"
)

type secretRow struct {
	bun.BaseModel `bun:"table:secrets"`
	Name          string `bun:",pk"`
	Sealed        []byte `bun:",notnull"`
	Updated       int64  `bun:",notnull"`
}

type Secret struct {
	Name    string    `json:"name"`
	Updated time.Time `json:"updated"`
}

func (s *Store) Secrets(ctx context.Context) ([]Secret, error) {
	var rows []secretRow
	if err := s.db.NewSelect().Model(&rows).Column("name", "updated").Order("name").Scan(ctx); err != nil {
		return nil, err
	}
	out := make([]Secret, len(rows))
	for i, r := range rows {
		out[i] = Secret{Name: r.Name, Updated: time.UnixMilli(r.Updated)}
	}
	return out, nil
}

func (s *Store) Secret(ctx context.Context, name string) (sealed []byte, err error) {
	r := secretRow{Name: name}
	err = s.db.NewSelect().Model(&r).WherePK().Scan(ctx)
	return r.Sealed, notFound(err)
}

func (s *Store) SetSecret(ctx context.Context, name string, sealed []byte) error {
	_, err := s.db.NewInsert().Model(&secretRow{Name: name, Sealed: sealed, Updated: now()}).
		On("CONFLICT (name) DO UPDATE").Set("sealed = EXCLUDED.sealed").Set("updated = EXCLUDED.updated").Exec(ctx)
	return err
}

func (s *Store) DeleteSecret(ctx context.Context, name string) error {
	return one(s.db.NewDelete().Model(&secretRow{Name: name}).WherePK().Exec(ctx))
}
