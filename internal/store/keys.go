package store

import (
	"cmp"
	"context"
	"time"

	"github.com/uptrace/bun"
)

type keyRow struct {
	bun.BaseModel `bun:"table:api_keys,alias:api_keys"`
	ID            int64  `bun:",pk,autoincrement"`
	User          string `bun:",nullzero"` // nobody is the owner
	Name          string `bun:",notnull"`
	Prefix        string `bun:",notnull"`
	KeyHash       []byte `bun:",notnull"`
	ReadOnly      bool   `bun:",notnull"`
	Created       int64  `bun:",notnull"`
	Used          *int64 `bun:","`
	Agent         bool   `bun:",notnull"`
	Expires       *int64 `bun:","`
}

// Key opens the API. Only its hash is kept, so it is shown once.
type Key struct {
	ID       int64      `json:"id"`
	User     string     `json:"-"`
	Name     string     `json:"name"`
	Prefix   string     `json:"prefix"` // how it starts, to recognise it
	ReadOnly bool       `json:"read_only"`
	Created  time.Time  `json:"created"`
	Used     *time.Time `json:"used,omitempty"` // the last time, more or less
	// Agent is of an AI agent that came in through the browser. It opens only the
	// MCP, and ends soon if the agent does not renew it.
	Agent   bool       `json:"agent,omitempty"`
	Expires *time.Time `json:"-"`
}

func keyOf(r keyRow) Key {
	return Key{ID: r.ID, User: r.User, Name: r.Name, Prefix: r.Prefix, ReadOnly: r.ReadOnly, Created: time.UnixMilli(r.Created), Used: timeOf(r.Used), Agent: r.Agent, Expires: timeOf(r.Expires)}
}

func rowOf(k Key, hash []byte) *keyRow {
	r := &keyRow{User: k.User, Name: k.Name, Prefix: k.Prefix, KeyHash: hash, ReadOnly: k.ReadOnly, Created: now(), Agent: k.Agent}
	if k.Expires != nil {
		ends := k.Expires.UnixMilli()
		r.Expires = &ends
	}
	return r
}

func timeOf(ms *int64) *time.Time {
	if ms == nil {
		return nil
	}
	at := time.UnixMilli(*ms)
	return &at
}

// Keys are the ones of a user, or of the owner.
func (s *Home) Keys(ctx context.Context, user string) ([]Key, error) {
	var rows []keyRow
	if err := s.db.NewSelect().Model(&rows).Where("coalesce(?, '') = ?", bun.Ident("user"), user).Order("id").Scan(ctx); err != nil {
		return nil, err
	}
	out := make([]Key, len(rows))
	for i, r := range rows {
		out[i] = keyOf(r)
	}
	return out, nil
}

func (s *Home) AddKey(ctx context.Context, k Key, hash []byte) error {
	return s.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		if _, err := tx.NewInsert().Model(rowOf(k, hash)).Exec(ctx); err != nil {
			return err
		}
		return noted(ctx, tx)
	})
}

func (s *Home) DeleteKey(ctx context.Context, user string, id int64) error {
	return s.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		if err := one(tx.NewDelete().Model((*keyRow)(nil)).Where("id = ?", id).Where("coalesce(?, '') = ?", bun.Ident("user"), user).Exec(ctx)); err != nil {
			return err
		}
		return noted(ctx, tx)
	})
}

// ReplaceKeys leaves a user with only this one.
func (s *Home) ReplaceKeys(ctx context.Context, k Key, hash []byte) error {
	return s.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		if n, err := tx.NewSelect().Model((*userRow)(nil)).Where("name = ?", k.User).Count(ctx); err != nil || n == 0 {
			return cmp.Or(err, ErrNotFound)
		}
		if _, err := tx.NewDelete().Model((*keyRow)(nil)).Where("? = ?", bun.Ident("user"), k.User).Exec(ctx); err != nil {
			return err
		}
		if _, err := tx.NewInsert().Model(rowOf(k, hash)).Exec(ctx); err != nil {
			return err
		}
		return noted(ctx, tx)
	})
}

// KeyByHash also gives its user, who is nil for the owner, and keeps when it
// was used, at most once a minute.
func (s *Home) KeyByHash(ctx context.Context, hash []byte) (*Key, *User, error) {
	var r keyRow
	if err := s.db.NewSelect().Model(&r).Where("key_hash = ?", hash).Where("expires IS NULL OR expires > ?", now()).Scan(ctx); err != nil {
		return nil, nil, notFound(err)
	}
	if at := now(); r.Used == nil || at-*r.Used > time.Minute.Milliseconds() {
		// With a full disk this fails, and that is when somebody has to come in.
		_, _ = s.db.NewUpdate().Model((*keyRow)(nil)).Set("used = ?", at).Where("id = ?", r.ID).Exec(ctx)
	}
	k := keyOf(r)
	if r.User == "" {
		return &k, nil, nil
	}
	var u userRow
	if err := s.db.NewSelect().Model(&u).Where("name = ?", r.User).Scan(ctx); err != nil {
		return nil, nil, notFound(err)
	}
	access, err := s.Access(ctx, r.User)
	return &k, &User{Name: u.Name, Access: access, Created: time.UnixMilli(u.Created)}, err
}
