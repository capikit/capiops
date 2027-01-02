package store

import (
	"context"
	"encoding/json"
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

// Proof is how somebody proved to be a user. Only what was used is filled in, and
// it has to be still there when they come in: it can have changed just now.
type Proof struct {
	Password string // its hash
	// Passkey also says what the device counts now.
	Passkey *Passkey
	// Second goes with the password, for who has a second step.
	Second *Second
	// Identity is for who the company says that they are.
	Identity *Identity
}

func hasPassword(ctx context.Context, tx bun.Tx, user, hash string) error {
	n, err := tx.NewSelect().Model((*userRow)(nil)).Where("name = ?", user).Where("password_hash = ?", hash).Count(ctx)
	if err == nil && n == 0 {
		err = ErrNotFound
	}
	return err
}

func (p Proof) check(ctx context.Context, tx bun.Tx, user string) error {
	switch {
	case p.Passkey != nil:
		return one(tx.NewUpdate().Model((*passkeyRow)(nil)).Set("credential = ?", p.Passkey.Credential).Set("used = ?", now()).
			Where("id = ?", p.Passkey.ID).Where("? = ?", bun.Ident("user"), user).Exec(ctx))
	case p.Identity != nil:
		if err := sameCompany(ctx, tx, p.Identity.Settings); err != nil {
			return err
		}
		groups, err := json.Marshal(p.Identity.Groups)
		if err != nil {
			return err
		}
		return one(tx.NewUpdate().Model((*identityRow)(nil)).Set("groups = ?", string(groups)).Set("seen = ?", now()).
			Where("provider = ?", p.Identity.Provider).Where("subject = ?", p.Identity.Subject).Where("? = ?", bun.Ident("user"), user).Exec(ctx))
	case p.Password != "":
		if err := hasPassword(ctx, tx, user, p.Password); err != nil {
			return err
		}
		return useSecond(ctx, tx, user, p.Second)
	}
	return ErrNotFound
}

// AddSession is for who proved to be a user. It also forgets the ones that ended.
func (s *Home) AddSession(ctx context.Context, hash []byte, user string, proof Proof, until time.Time) error {
	return s.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		if err := proof.check(ctx, tx, user); err != nil {
			return err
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
