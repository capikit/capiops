package store

import (
	"context"
	"errors"
	"time"

	"github.com/uptrace/bun"
)

type stepRow struct {
	bun.BaseModel `bun:"table:second_steps,alias:second_steps"`
	User          string `bun:",pk"`
	Secret        []byte `bun:",notnull"`
	Last          int64  `bun:",notnull"`
	Wrong         int64  `bun:",notnull"` // tries since the last good one
	Tried         int64  `bun:",notnull"`
	Created       int64  `bun:",notnull"`
	Codes         int    `bun:",scanonly"`
}

type reserveRow struct {
	bun.BaseModel `bun:"table:reserve_codes,alias:reserve_codes"`
	User          string `bun:",pk"`
	Hash          []byte `bun:",pk"`
}

// SecondStep is the code that a user types after the password.
type SecondStep struct {
	Secret  []byte // closed by the vault
	Created time.Time
	Codes   int // the reserve codes that were not used
}

// Second is what somebody typed in the second step: the code of a moment, or the
// hash of a reserve one.
type Second struct {
	Moment  int64
	Reserve []byte
}

// ErrSecond is for a user with a second step, that was not proved.
var ErrSecond = errors.New("the second step is missing")

// SecondStep is ErrNotFound for who has none.
func (s *Home) SecondStep(ctx context.Context, user string) (SecondStep, error) {
	var r stepRow
	err := s.db.NewSelect().Model(&r).ColumnExpr("?TableAlias.*").
		ColumnExpr("(?) AS codes", s.db.NewSelect().Model((*reserveRow)(nil)).ColumnExpr("count(*)").Where("? = ?", bun.Ident("reserve_codes.user"), bun.Ident("second_steps.user"))).
		Where("? = ?", bun.Ident("user"), user).Scan(ctx)
	return SecondStep{Secret: r.Secret, Created: time.UnixMilli(r.Created), Codes: r.Codes}, notFound(err)
}

// SetSecondStep takes the place of the one before. Moment is the one of the code
// that proved it, which is not good again.
func (s *Home) SetSecondStep(ctx context.Context, user, password string, secret []byte, moment int64, codes [][]byte) error {
	return s.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		if err := hasPassword(ctx, tx, user, password); err != nil {
			return err
		}
		if err := deleteSecondStep(ctx, tx, user); err != nil {
			return err
		}
		if _, err := tx.NewInsert().Model(&stepRow{User: user, Secret: secret, Last: moment, Created: now()}).Exec(ctx); err != nil {
			return err
		}
		if err := addReserve(ctx, tx, user, codes); err != nil {
			return err
		}
		return noted(ctx, tx)
	})
}

func addReserve(ctx context.Context, tx bun.Tx, user string, codes [][]byte) error {
	rows := make([]reserveRow, len(codes))
	for i, c := range codes {
		rows[i] = reserveRow{User: user, Hash: c}
	}
	_, err := tx.NewInsert().Model(&rows).Exec(ctx)
	return err
}

// SetReserveCodes ends the ones of before.
func (s *Home) SetReserveCodes(ctx context.Context, user string, codes [][]byte) error {
	return s.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		if n, err := tx.NewSelect().Model((*stepRow)(nil)).Where("? = ?", bun.Ident("user"), user).Count(ctx); err != nil {
			return err
		} else if n == 0 {
			return ErrNotFound
		}
		if err := deleteReserve(ctx, tx, user); err != nil {
			return err
		}
		if err := addReserve(ctx, tx, user, codes); err != nil {
			return err
		}
		return noted(ctx, tx)
	})
}

func (s *Home) DeleteSecondStep(ctx context.Context, user string) error {
	return s.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		if err := deleteReserve(ctx, tx, user); err != nil {
			return err
		}
		if err := one(tx.NewDelete().Model((*stepRow)(nil)).Where("? = ?", bun.Ident("user"), user).Exec(ctx)); err != nil {
			return err
		}
		return noted(ctx, tx)
	})
}

func deleteReserve(ctx context.Context, tx bun.Tx, user string) error {
	_, err := tx.NewDelete().Model((*reserveRow)(nil)).Where("? = ?", bun.Ident("user"), user).Exec(ctx)
	return err
}

func deleteSecondStep(ctx context.Context, tx bun.Tx, user string) error {
	if err := deleteReserve(ctx, tx, user); err != nil {
		return err
	}
	_, err := tx.NewDelete().Model((*stepRow)(nil)).Where("? = ?", bun.Ident("user"), user).Exec(ctx)
	return err
}

// TrySecondStep counts a try before the code is looked at, so many at the same
// time do not go around the limit: some, and then one each time. It is ErrNotFound
// for who tried too much.
func (s *Home) TrySecondStep(ctx context.Context, user string, most int64, each time.Duration) error {
	at := now()
	return one(s.db.NewUpdate().Model((*stepRow)(nil)).Set("wrong = wrong + 1").Set("tried = ?", at).
		Where("? = ?", bun.Ident("user"), user).Where("(wrong < ? OR tried < ?)", most, at-each.Milliseconds()).Exec(ctx))
}

// useSecond is the last word about it, for who came in with a password.
func useSecond(ctx context.Context, tx bun.Tx, user string, x *Second) error {
	n, err := tx.NewSelect().Model((*stepRow)(nil)).Where("? = ?", bun.Ident("user"), user).Count(ctx)
	if err != nil || n == 0 {
		return err
	}
	if x == nil {
		return ErrSecond
	}
	q := tx.NewUpdate().Model((*stepRow)(nil)).Set("wrong = 0").Where("? = ?", bun.Ident("user"), user)
	if x.Reserve != nil {
		err = one(tx.NewDelete().Model((*reserveRow)(nil)).Where("? = ?", bun.Ident("user"), user).Where("hash = ?", x.Reserve).Exec(ctx))
	} else {
		q = q.Set("last = ?", x.Moment).Where("last < ?", x.Moment)
	}
	if err == nil {
		err = one(q.Exec(ctx))
	}
	if errors.Is(err, ErrNotFound) { // it was used already
		return ErrSecond
	}
	return err
}
