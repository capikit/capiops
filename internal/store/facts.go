package store

import (
	"context"
	"time"

	"github.com/uptrace/bun"
)

type factsRow struct {
	bun.BaseModel `bun:"table:facts"`
	Host          string            `bun:",pk"`
	Data          map[string]string `bun:",notnull,type:text"`
	Updated       int64             `bun:",notnull"`
}

// Facts are what the last run read from a host.
type Facts struct {
	Values  map[string]string
	Updated time.Time
}

func (s *Store) SetFacts(ctx context.Context, host string, values map[string]string) error {
	_, err := s.db.NewInsert().Model(&factsRow{Host: host, Data: values, Updated: now()}).
		On("CONFLICT (host) DO UPDATE").Set("data = EXCLUDED.data").Set("updated = EXCLUDED.updated").Exec(ctx)
	return err
}

// Facts are of every host, by name.
func (s *Store) Facts(ctx context.Context) (map[string]Facts, error) {
	var rows []factsRow
	if err := s.db.NewSelect().Model(&rows).Scan(ctx); err != nil {
		return nil, err
	}
	out := make(map[string]Facts, len(rows))
	for _, r := range rows {
		out[r.Host] = Facts{Values: r.Data, Updated: time.UnixMilli(r.Updated)}
	}
	return out, nil
}
