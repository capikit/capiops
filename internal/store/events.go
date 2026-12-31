package store

import (
	"context"
	"errors"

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

// enough is how much Events reads at once. The outputs of many hosts together do
// not fit in the memory of a small server, for each one who looks at them.
const enough = 4 << 20

// Events are the next ones after another, and not all of them: whoever wants the
// others asks again, until there are none.
func (s *Store) Events(ctx context.Context, run, after int64) (out []Event, err error) {
	rows, err := s.db.NewSelect().Model((*eventRow)(nil)).Where("run = ?", run).Where("id > ?", after).Order("id").Limit(500).Rows(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, rows.Close()) }()
	for size := 0; size < enough && rows.Next(); {
		var r eventRow
		if err := s.db.ScanRow(ctx, rows, &r); err != nil {
			return nil, err
		}
		size += len(r.Data) + len(r.Output)
		out = append(out, Event{ID: r.ID, Data: []byte(r.Data), Sealed: r.Output})
	}
	return out, rows.Err()
}
