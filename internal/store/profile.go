package store

import (
	"context"
	"errors"

	"github.com/uptrace/bun"
)

// ErrEmail is for the e-mail of another user.
var ErrEmail = errors.New("there is already a user with this e-mail")

// Profile is how a user is called, and where they get e-mails. Nil is that nobody
// said it, so it stays as it is.
type Profile struct {
	FullName *string `json:"full_name,omitempty"`
	Email    *string `json:"email,omitempty"`
}

func emailIsFree(ctx context.Context, db bun.IDB, email, user string) error {
	if email == "" {
		return nil
	}
	taken, err := db.NewSelect().Model((*userRow)(nil)).Where("email = ?", email).Where("name != ?", user).Exists(ctx)
	if err == nil && taken {
		err = ErrEmail
	}
	return err
}

func emailIn(ctx context.Context, db bun.IDB, user string) (email string, err error) {
	err = db.NewSelect().Model((*userRow)(nil)).Column("email").Where("name = ?", user).Scan(ctx, &email)
	return email, notFound(err)
}

// SetProfile changes only what was said.
func (s *Home) SetProfile(ctx context.Context, name string, p Profile) error {
	return s.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		q := tx.NewUpdate().Model((*userRow)(nil)).Where("name = ?", name)
		if p.FullName != nil {
			q.Set("full_name = ?", *p.FullName)
		}
		if p.Email != nil {
			if err := emailIsFree(ctx, tx, *p.Email, name); err != nil {
				return err
			}
			q.Set("email = ?", *p.Email)
		}
		if err := one(q.Exec(ctx)); err != nil {
			return err
		}
		return noted(ctx, tx)
	})
}

// EmailOf is the name of the user that has this e-mail.
func (s *Home) EmailOf(ctx context.Context, email string) (name string, err error) {
	if email == "" {
		return "", ErrNotFound
	}
	err = s.db.NewSelect().Model((*userRow)(nil)).Column("name").Where("email = ?", email).Scan(ctx, &name)
	return name, notFound(err)
}
