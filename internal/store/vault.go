package store

import (
	"context"

	"github.com/uptrace/bun"
)

// vaultRow is the key that opens the secrets, wrapped by the master password.
// There is only one.
type vaultRow struct {
	bun.BaseModel `bun:"table:vault"`
	ID            int    `bun:",pk"`
	Params        string `bun:",notnull"`
	Wrapped       []byte `bun:",notnull"`
}

func (s *Home) VaultKey(ctx context.Context) (params string, wrapped []byte, err error) {
	var r vaultRow
	err = s.db.NewSelect().Model(&r).Limit(1).Scan(ctx)
	return r.Params, r.Wrapped, notFound(err)
}

// SetVaultKey creates the key. With replace, it changes the one that is there.
func (s *Home) SetVaultKey(ctx context.Context, params string, wrapped []byte, replace bool) error {
	return s.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		q := tx.NewInsert().Model(&vaultRow{ID: 1, Params: params, Wrapped: wrapped})
		if replace {
			q = q.On("CONFLICT (id) DO UPDATE").Set("params = EXCLUDED.params").Set("wrapped = EXCLUDED.wrapped")
		}
		if _, err := q.Exec(ctx); err != nil {
			return err
		}
		return noted(ctx, tx)
	})
}
