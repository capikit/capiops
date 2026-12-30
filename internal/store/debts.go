package store

import (
	"context"

	"github.com/uptrace/bun"
)

type debtRow struct {
	bun.BaseModel `bun:"table:debts"`
	Task          string `bun:",pk"`
	Host          string `bun:",pk"`
	Name          string `bun:",pk"`
}

// Debts are the steps of a task that changed something in a host, in a run that
// stopped before what depends on them.
func (s *Store) Debts(ctx context.Context, task, host string) (out []string, err error) {
	err = s.db.NewSelect().Model((*debtRow)(nil)).Column("name").Where("task = ?", task).Where("host = ?", host).Scan(ctx, &out)
	return out, err
}

func (s *Store) SetDebt(ctx context.Context, task, host, name string, owed bool) (err error) {
	r := &debtRow{Task: task, Host: host, Name: name}
	if owed {
		_, err = s.db.NewInsert().Model(r).On("CONFLICT DO NOTHING").Exec(ctx)
	} else {
		_, err = s.db.NewDelete().Model(r).WherePK().Exec(ctx)
	}
	return err
}

// ClearDebts is for a task that reached the end: what is left is of steps that
// are not in the file anymore.
func (s *Store) ClearDebts(ctx context.Context, task, host string) error {
	_, err := s.db.NewDelete().Model((*debtRow)(nil)).Where("task = ?", task).Where("host = ?", host).Exec(ctx)
	return err
}
