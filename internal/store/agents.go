package store

import (
	"context"
	"encoding/json"
	"time"

	"github.com/uptrace/bun"
)

type agentRow struct {
	bun.BaseModel `bun:"table:agent_clients,alias:agent_clients"`
	ID            string `bun:",pk"`
	Name          string `bun:",notnull"`
	Redirects     string `bun:",notnull"`
	Used          int64  `bun:",notnull"`
}

type grantRow struct {
	bun.BaseModel `bun:"table:agent_grants,alias:agent_grants"`
	ID            string `bun:",pk"`
	Client        string `bun:",notnull"`
	KeyID         int64  `bun:",notnull"`
	RefreshHash   []byte `bun:",notnull"`
	Expires       int64  `bun:",notnull"`
}

// Agent is a program that asked to come in. It says its name, which nobody
// checks, and where the browser can go back to.
type Agent struct {
	ID, Name  string
	Redirects []string
}

// Grant is a person letting an agent in. It ends with its key.
type Grant struct {
	ID, Client  string
	KeyID       int64
	RefreshHash []byte
	Expires     time.Time
}

func (s *Home) AddAgent(ctx context.Context, a Agent) error {
	to, err := json.Marshal(a.Redirects)
	if err != nil {
		return err
	}
	_, err = s.db.NewInsert().Model(&agentRow{ID: a.ID, Name: a.Name, Redirects: string(to), Used: now()}).Exec(ctx)
	return err
}

func (s *Home) Agents(ctx context.Context) (int64, error) {
	return s.db.NewSelect().Model((*agentRow)(nil)).Count(ctx)
}

func (s *Home) Agent(ctx context.Context, id string) (*Agent, error) {
	var r agentRow
	if err := s.db.NewSelect().Model(&r).Where("id = ?", id).Scan(ctx); err != nil {
		return nil, notFound(err)
	}
	a := &Agent{ID: r.ID, Name: r.Name}
	return a, json.Unmarshal([]byte(r.Redirects), &a.Redirects)
}

// AddGrant also makes its key.
func (s *Home) AddGrant(ctx context.Context, g Grant, k Key, hash []byte) error {
	return s.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		row := rowOf(k, hash)
		if _, err := tx.NewInsert().Model(row).Exec(ctx); err != nil {
			return err
		}
		if _, err := tx.NewUpdate().Model((*agentRow)(nil)).Set("used = ?", now()).Where("id = ?", g.Client).Exec(ctx); err != nil {
			return err
		}
		_, err := tx.NewInsert().Model(&grantRow{ID: g.ID, Client: g.Client, KeyID: row.ID, RefreshHash: g.RefreshHash, Expires: g.Expires.UnixMilli()}).Exec(ctx)
		return err
	})
}

func (s *Home) Grant(ctx context.Context, id string) (*Grant, error) {
	var r grantRow
	if err := s.db.NewSelect().Model(&r).Where("id = ?", id).Scan(ctx); err != nil {
		return nil, notFound(err)
	}
	return &Grant{ID: r.ID, Client: r.Client, KeyID: r.KeyID, RefreshHash: r.RefreshHash, Expires: time.UnixMilli(r.Expires)}, nil
}

// RenewGrant changes the key and what renews it, only if old is still the one
// that does. If not, somebody else already used it: ErrNotFound.
func (s *Home) RenewGrant(ctx context.Context, g Grant, old []byte, k Key, hash []byte) error {
	return s.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		if err := one(tx.NewUpdate().Model((*grantRow)(nil)).Set("refresh_hash = ?", g.RefreshHash).Set("expires = ?", g.Expires.UnixMilli()).
			Where("id = ?", g.ID).Where("refresh_hash = ?", old).Exec(ctx)); err != nil {
			return err
		}
		if _, err := tx.NewUpdate().Model((*agentRow)(nil)).Set("used = ?", now()).Where("id = ?", g.Client).Exec(ctx); err != nil {
			return err
		}
		return one(tx.NewUpdate().Model((*keyRow)(nil)).Set("key_hash = ?", hash).Set("prefix = ?", k.Prefix).Set("expires = ?", k.Expires.UnixMilli()).
			Where("id = ?", g.KeyID).Exec(ctx))
	})
}

// EndGrant takes the key of an agent away.
func (s *Home) EndGrant(ctx context.Context, g Grant) error {
	_, err := s.db.NewDelete().Model((*keyRow)(nil)).Where("id = ?", g.KeyID).Exec(ctx)
	return err
}

// ForgetAgents takes away what ended, and the agents that nobody let in for a
// day.
func (s *Home) ForgetAgents(ctx context.Context) error {
	if _, err := s.db.NewDelete().Model((*keyRow)(nil)).
		Where("id IN (?)", s.db.NewSelect().Model((*grantRow)(nil)).Column("key_id").Where("expires < ?", now())).Exec(ctx); err != nil {
		return err
	}
	_, err := s.db.NewDelete().Model((*agentRow)(nil)).Where("used < ?", now()-(24*time.Hour).Milliseconds()).
		Where("id NOT IN (?)", s.db.NewSelect().Model((*grantRow)(nil)).Column("client")).Exec(ctx)
	return err
}
