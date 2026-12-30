package store

import (
	"context"
	"time"

	"github.com/uptrace/bun"
)

// sessionRow is a browser that came in with a key. It is worth while the key
// is, so that taking the key back also closes the browser.
type sessionRow struct {
	bun.BaseModel `bun:"table:sessions"`
	Hash          []byte `bun:",pk"`
	KeyHash       []byte `bun:",notnull"`
	Expires       int64  `bun:",notnull"`
}

// AddSession also forgets the ones that ended.
func (s *Home) AddSession(ctx context.Context, hash, key []byte, until time.Time) error {
	if _, err := s.db.NewDelete().Model((*sessionRow)(nil)).Where("expires < ?", now()).Exec(ctx); err != nil {
		return err
	}
	_, err := s.db.NewInsert().Model(&sessionRow{Hash: hash, KeyHash: key, Expires: until.UnixMilli()}).Exec(ctx)
	return err
}

// SessionKey is the hash of the key that opened a session.
func (s *Home) SessionKey(ctx context.Context, hash []byte) ([]byte, error) {
	var r sessionRow
	err := s.db.NewSelect().Model(&r).Where("hash = ?", hash).Where("expires > ?", now()).Scan(ctx)
	return r.KeyHash, notFound(err)
}

func (s *Home) DeleteSession(ctx context.Context, hash []byte) error {
	_, err := s.db.NewDelete().Model((*sessionRow)(nil)).Where("hash = ?", hash).Exec(ctx)
	return err
}
