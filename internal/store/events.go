package store

import (
	"context"

	"github.com/uptrace/bun"
)

type eventRow struct {
	bun.BaseModel `bun:"table:events"`
	ID            int64  `bun:",pk,autoincrement"`
	Run           int64  `bun:",notnull"`
	Data          string `bun:",notnull"`
	Output        []byte `bun:","`
}

// Event is one saved event. The output is apart because it is sealed.
type Event struct {
	ID     int64
	Data   []byte
	Sealed []byte
}

func (s *Store) AddEvent(ctx context.Context, run int64, data, sealed []byte) (int64, error) {
	r := &eventRow{Run: run, Data: string(data), Output: sealed}
	_, err := s.db.NewInsert().Model(r).Exec(ctx)
	return r.ID, err
}

func (s *Store) Events(ctx context.Context, run, after int64) ([]Event, error) {
	var rows []eventRow
	if err := s.db.NewSelect().Model(&rows).Where("run = ?", run).Where("id > ?", after).Order("id").Limit(500).Scan(ctx); err != nil {
		return nil, err
	}
	out := make([]Event, len(rows))
	for i, r := range rows {
		out[i] = Event{ID: r.ID, Data: []byte(r.Data), Sealed: r.Output}
	}
	return out, nil
}
