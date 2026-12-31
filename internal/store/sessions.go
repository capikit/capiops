package store

import (
	"cmp"
	"context"
	"time"

	"github.com/uptrace/bun"
)

// sessionRow is a browser that came in to a server. It is of a user, however they
// signed in, and ends with them.
type sessionRow struct {
	bun.BaseModel `bun:"table:sessions,alias:sessions"`
	Hash          []byte `bun:",pk"`
	User          string `bun:",notnull"`
	Expires       int64  `bun:",notnull"`
}

// AddSession is for who proved to be a user, while their password is still the one
// that they proved it with: it can have changed just now. It also forgets the ones
// that ended.
func (s *Home) AddSession(ctx context.Context, hash []byte, user, password string, until time.Time) error {
	return s.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		if n, err := tx.NewSelect().Model((*userRow)(nil)).Where("name = ?", user).Where("password_hash = ?", password).Count(ctx); err != nil || n == 0 {
			return cmp.Or(err, ErrNotFound)
		}
		if _, err := tx.NewDelete().Model((*sessionRow)(nil)).Where("expires < ?", now()).Exec(ctx); err != nil {
			return err
		}
		if _, err := tx.NewInsert().Model(&sessionRow{Hash: hash, User: user, Expires: until.UnixMilli()}).Exec(ctx); err != nil {
			return err
		}
		return noted(ctx, tx)
	})
}

// SessionUser is whose a session is. It keeps when they were last seen, at most
// once a minute.
func (s *Home) SessionUser(ctx context.Context, hash []byte) (*User, error) {
	r, err := s.session(ctx, hash)
	if err != nil {
		return nil, err
	}
	at := now()
	// With a full disk this fails, and that is when somebody has to come in.
	_, _ = s.db.NewUpdate().Model((*userRow)(nil)).Set("seen = ?", at).Where("name = ?", r.User).Where("coalesce(seen, 0) < ?", at-time.Minute.Milliseconds()).Exec(ctx)
	return s.User(ctx, r.User)
}

func (s *Home) session(ctx context.Context, hash []byte) (r sessionRow, err error) {
	err = s.db.NewSelect().Model(&r).Where("hash = ?", hash).Where("expires > ?", now()).Scan(ctx)
	return r, notFound(err)
}

func (s *Home) DeleteSession(ctx context.Context, hash []byte) error {
	_, err := s.db.NewDelete().Model((*sessionRow)(nil)).Where("hash = ?", hash).Exec(ctx)
	return err
}

// endSessions leaves only one of a user, or none.
func endSessions(ctx context.Context, tx bun.Tx, user string, but []byte) error {
	q := tx.NewDelete().Model((*sessionRow)(nil)).Where("? = ?", bun.Ident("user"), user)
	if but != nil {
		q = q.Where("hash <> ?", but)
	}
	_, err := q.Exec(ctx)
	return err
}
