package store

import (
	"context"
	"errors"

	"github.com/uptrace/bun"
)

// httpsRow is the name of a server and its certificate. There is only one.
type httpsRow struct {
	bun.BaseModel `bun:"table:https,alias:https"`
	ID            int    `bun:",pk"`
	Provider      string `bun:",notnull"`
	Domain        string `bun:",notnull"`
	IP            string `bun:"ip,notnull"`
	Token         []byte `bun:",notnull"`
	Pointed       string `bun:",notnull"`
	Account       []byte `bun:","`
	Certificate   []byte `bun:","`
	Failures      int    `bun:",notnull"`
	Next          int64  `bun:",notnull"`
	Error         string `bun:",notnull"`
	Resolves      *bool  `bun:","`
}

// HTTPS is how a server has a name. Token, Account and Certificate are sealed.
type HTTPS struct {
	Provider, Domain string
	IP               string // that the admin chose. Empty follows the server
	Token            []byte
	Pointed          string // where the name leads now
	Account          []byte
	Certificate      []byte
	Failures         int
	Next             int64 // when to try again, in milliseconds. 0 is now
	Error            string
	Resolves         *bool
}

// HTTPS is ErrNotFound when the server has no name.
func (s *Home) HTTPS(ctx context.Context) (*HTTPS, error) {
	var r httpsRow
	if err := s.db.NewSelect().Model(&r).Limit(1).Scan(ctx); err != nil {
		return nil, notFound(err)
	}
	return &HTTPS{r.Provider, r.Domain, r.IP, r.Token, r.Pointed, r.Account, r.Certificate, r.Failures, r.Next, r.Error, r.Resolves}, nil
}

// SetHTTPS takes the place of all that was there.
func (s *Home) SetHTTPS(ctx context.Context, x HTTPS) error {
	return s.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		if err := deleteHTTPS(ctx, tx); err != nil && !errors.Is(err, ErrNotFound) {
			return err
		}
		if _, err := tx.NewInsert().Model(&httpsRow{ID: 1, Provider: x.Provider, Domain: x.Domain, IP: x.IP, Token: x.Token, Pointed: x.Pointed, Account: x.Account, Certificate: x.Certificate, Failures: x.Failures, Next: x.Next, Error: x.Error, Resolves: x.Resolves}).Exec(ctx); err != nil {
			return err
		}
		return noted(ctx, tx)
	})
}

// WorkedHTTPS keeps what the server did about its name: everything that is not a
// choice of the admin. If they chose again meanwhile, it is ErrNotFound.
func (s *Home) WorkedHTTPS(ctx context.Context, x HTTPS) error {
	return one(s.db.NewUpdate().Model(&httpsRow{ID: 1, Pointed: x.Pointed, Account: x.Account, Certificate: x.Certificate, Failures: x.Failures, Next: x.Next, Error: x.Error, Resolves: x.Resolves}).
		Column("pointed", "account", "certificate", "failures", "next", "error", "resolves").WherePK().Where("token = ?", x.Token).Exec(ctx))
}

// DeleteHTTPS is ErrNotFound when the server has no name.
func (s *Home) DeleteHTTPS(ctx context.Context) error {
	return s.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		if err := deleteHTTPS(ctx, tx); err != nil {
			return err
		}
		return noted(ctx, tx)
	})
}

func deleteHTTPS(ctx context.Context, tx bun.Tx) error {
	return one(tx.NewDelete().Model((*httpsRow)(nil)).Where("1 = 1").Exec(ctx))
}
