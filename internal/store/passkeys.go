package store

import (
	"context"
	"time"

	"github.com/uptrace/bun"
)

type passkeyRow struct {
	bun.BaseModel `bun:"table:passkeys,alias:passkeys"`
	ID            []byte `bun:",pk"`
	User          string `bun:",notnull"`
	Name          string `bun:",notnull"`
	Domain        string `bun:",notnull"`
	Handle        []byte `bun:",notnull"`
	Credential    string `bun:",notnull"`
	Created       int64  `bun:",notnull"`
	Used          *int64 `bun:","`
}

// Passkey is the public half of one. The other half never leaves the device.
type Passkey struct {
	ID   []byte
	User string
	Name string
	// Domain is the name of the server when it was made: it works only there.
	Domain string
	// Handle is how the devices know the user. It says nothing about them.
	Handle     []byte
	Credential string // in JSON
	Created    time.Time
	Used       *time.Time
}

func passkeyOf(r passkeyRow) Passkey {
	return Passkey{ID: r.ID, User: r.User, Name: r.Name, Domain: r.Domain, Handle: r.Handle, Credential: r.Credential, Created: time.UnixMilli(r.Created), Used: timeOf(r.Used)}
}

// Passkeys are the ones of a user, the oldest first.
func (s *Home) Passkeys(ctx context.Context, user string) ([]Passkey, error) {
	var rows []passkeyRow
	err := s.db.NewSelect().Model(&rows).Where("? = ?", bun.Ident("user"), user).Order("created", "id").Scan(ctx)
	out := make([]Passkey, len(rows))
	for i, r := range rows {
		out[i] = passkeyOf(r)
	}
	return out, err
}

func (s *Home) Passkey(ctx context.Context, id []byte) (Passkey, error) {
	var r passkeyRow
	err := s.db.NewSelect().Model(&r).Where("id = ?", id).Scan(ctx)
	return passkeyOf(r), notFound(err)
}

// AddPasskey is for who proved it with a password, that has to be still the one.
func (s *Home) AddPasskey(ctx context.Context, p Passkey, password string) error {
	return s.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		if err := hasPassword(ctx, tx, p.User, password); err != nil {
			return err
		}
		r := &passkeyRow{ID: p.ID, User: p.User, Name: p.Name, Domain: p.Domain, Handle: p.Handle, Credential: p.Credential, Created: now()}
		if _, err := tx.NewInsert().Model(r).Exec(ctx); err != nil {
			return err
		}
		return noted(ctx, tx)
	})
}

func (s *Home) DeletePasskey(ctx context.Context, user string, id []byte) error {
	return s.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		if err := one(tx.NewDelete().Model((*passkeyRow)(nil)).Where("id = ?", id).Where("? = ?", bun.Ident("user"), user).Exec(ctx)); err != nil {
			return err
		}
		return noted(ctx, tx)
	})
}

func deletePasskeys(ctx context.Context, tx bun.Tx, user string) error {
	_, err := tx.NewDelete().Model((*passkeyRow)(nil)).Where("? = ?", bun.Ident("user"), user).Exec(ctx)
	return err
}

// HasPasskeys says whether anybody has one.
func (s *Home) HasPasskeys(ctx context.Context) (bool, error) {
	return s.db.NewSelect().Model((*passkeyRow)(nil)).Exists(ctx)
}
