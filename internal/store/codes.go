package store

import (
	"context"
	"crypto/subtle"
	"errors"
	"time"

	"github.com/uptrace/bun"
)

// codeRow lets somebody choose a password, once. There is one for each user, and
// one of nobody, for who is going to be the owner.
type codeRow struct {
	bun.BaseModel `bun:"table:codes,alias:codes"`
	User          string `bun:",nullzero"`
	Hash          []byte `bun:",notnull"`
	Expires       int64  `bun:",notnull"`
	Wrong         int64  `bun:",notnull"` // how many times somebody tried another one
}

var (
	// ErrOwner is for a server that has its owner already.
	ErrOwner = errors.New("there is an administrator already")
	// ErrName is for the name of a user that exists.
	ErrName = errors.New("there is already a user with this name")
)

// firstKey is the name of the key that a user had in a link, before there were
// passwords.
const firstKey = "link"

func ofUser(q bun.QueryBuilder, user string) bun.QueryBuilder {
	return q.Where("coalesce(?, '') = ?", bun.Ident("user"), user)
}

// setCode takes the place of the one before.
func setCode(ctx context.Context, tx bun.Tx, user string, hash []byte, until time.Time) error {
	if err := deleteCode(ctx, tx, user); err != nil {
		return err
	}
	_, err := tx.NewInsert().Model(&codeRow{User: user, Hash: hash, Expires: until.UnixMilli()}).Exec(ctx)
	return err
}

func deleteCode(ctx context.Context, tx bun.Tx, user string) error {
	_, err := tx.NewDelete().Model((*codeRow)(nil)).ApplyQueryBuilder(func(q bun.QueryBuilder) bun.QueryBuilder { return ofUser(q, user) }).Exec(ctx)
	return err
}

// SetOwnerCode is for who is going to be the owner or, with a name, for the owner
// to choose another password. Nothing else changes until it is used.
func (s *Home) SetOwnerCode(ctx context.Context, owner string, hash []byte, until time.Time) error {
	return s.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		now, err := ownerIn(ctx, tx)
		if err != nil {
			return err
		}
		if now != owner {
			return ErrOwner
		}
		if err := setCode(ctx, tx, owner, hash, until); err != nil {
			return err
		}
		return noted(ctx, tx)
	})
}

// TryCode says whether a code is the one of a user, without using it. After most
// wrong ones, whoever tried them, it is not good anymore. Nobody is told why one
// is not: the error is always ErrNotFound.
func (s *Home) TryCode(ctx context.Context, user string, hash []byte, most int64) error {
	good := false
	err := s.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		var r codeRow
		err := notFound(tx.NewSelect().Model(&r).ApplyQueryBuilder(func(q bun.QueryBuilder) bun.QueryBuilder { return ofUser(q, user) }).Scan(ctx))
		if errors.Is(err, ErrNotFound) {
			return nil
		}
		if err != nil {
			return err
		}
		if r.Expires < now() || r.Wrong >= most {
			return deleteCode(ctx, tx, user)
		}
		if good = subtle.ConstantTimeCompare(r.Hash, hash) == 1; good {
			return nil
		}
		_, err = tx.NewUpdate().Model((*codeRow)(nil)).Set("wrong = wrong + 1").ApplyQueryBuilder(func(q bun.QueryBuilder) bun.QueryBuilder { return ofUser(q, user) }).Exec(ctx)
		return err
	})
	if err == nil && !good {
		err = ErrNotFound
	}
	return err
}

// takeCode uses it: of two at the same time, only one does.
func takeCode(ctx context.Context, tx bun.Tx, user string, hash []byte) error {
	return one(tx.NewDelete().Model((*codeRow)(nil)).ApplyQueryBuilder(func(q bun.QueryBuilder) bun.QueryBuilder { return ofUser(q, user) }).
		Where("hash = ?", hash).Where("expires > ?", now()).Exec(ctx))
}

func ownerIn(ctx context.Context, db bun.IDB) (name string, err error) {
	var r userRow
	err = notFound(db.NewSelect().Model(&r).Column("name").Where("owner").Scan(ctx))
	if errors.Is(err, ErrNotFound) {
		err = nil
	}
	return r.Name, err
}

// Owner is the name of the owner of a server, or nothing while there is none.
func (s *Home) Owner(ctx context.Context) (string, error) { return ownerIn(ctx, s.db) }

// AddOwner registers the owner, with the code of nobody. Until then the owner was
// who had a link. That one ends, and the other keys without a user are now theirs.
func (s *Home) AddOwner(ctx context.Context, u User, password string, code []byte) error {
	return s.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		if now, err := ownerIn(ctx, tx); err != nil {
			return err
		} else if now != "" {
			return ErrOwner
		}
		if err := takeCode(ctx, tx, "", code); err != nil {
			return err
		}
		r, err := tx.NewInsert().Model(&userRow{Name: u.Name, FullName: u.FullName, Email: u.Email, Created: now(), Owner: true, PasswordHash: password}).On("CONFLICT (name) DO NOTHING").Exec(ctx)
		if err != nil {
			return err
		}
		if n, err := r.RowsAffected(); err != nil {
			return err
		} else if n == 0 {
			return ErrName
		}
		if err := ownKeys(ctx, tx, u.Name); err != nil {
			return err
		}
		return noted(ctx, tx)
	})
}

// InviteOwner makes the owner of a server that has no user at all. They choose the
// password with the code.
func (s *Home) InviteOwner(ctx context.Context, u User, code []byte, until time.Time) error {
	return s.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		if now, err := ownerIn(ctx, tx); err != nil {
			return err
		} else if now != "" {
			return ErrOwner
		}
		if _, err := tx.NewInsert().Model(&userRow{Name: u.Name, FullName: u.FullName, Email: u.Email, Created: now(), Owner: true}).Exec(ctx); err != nil {
			return err
		}
		if err := ownKeys(ctx, tx, u.Name); err != nil {
			return err
		}
		if err := setCode(ctx, tx, u.Name, code, until); err != nil {
			return err
		}
		return noted(ctx, tx)
	})
}

// ownKeys gives the keys without a user to the owner, but not the one of a link.
func ownKeys(ctx context.Context, tx bun.Tx, owner string) error {
	const none = "? IS NULL"
	user := bun.Ident("user")
	if _, err := tx.NewDelete().Model((*keyRow)(nil)).Where(none, user).Where("name = ?", firstKey).Exec(ctx); err != nil {
		return err
	}
	_, err := tx.NewUpdate().Model((*keyRow)(nil)).Set("? = ?", user, owner).Where(none, user).Exec(ctx)
	return err
}

// SetPassword changes the password of a user with their code. They start over: it
// closes all their browsers, and takes out the other ways to come in.
func (s *Home) SetPassword(ctx context.Context, name, password string, code []byte) error {
	return s.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		if err := takeCode(ctx, tx, name, code); err != nil {
			return err
		}
		if err := one(tx.NewUpdate().Model((*userRow)(nil)).Set("password_hash = ?", password).Where("name = ?", name).Exec(ctx)); err != nil {
			return err
		}
		if err := startOver(ctx, tx, name); err != nil {
			return err
		}
		return noted(ctx, tx)
	})
}

// startOver takes out every way to come in in a browser, but the password.
func startOver(ctx context.Context, tx bun.Tx, user string) error {
	return errors.Join(endSessions(ctx, tx, user, nil), deletePasskeys(ctx, tx, user), deleteSecondStep(ctx, tx, user), deleteIdentities(ctx, tx, user))
}

// ChangePassword changes it from the one before, if that is still the one, and
// closes the browsers of the user, but the one that asked.
func (s *Home) ChangePassword(ctx context.Context, name, before, password string, session []byte) error {
	return s.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		if err := one(tx.NewUpdate().Model((*userRow)(nil)).Set("password_hash = ?", password).Where("name = ?", name).Where("password_hash = ?", before).Exec(ctx)); err != nil {
			return err
		}
		if err := endSessions(ctx, tx, name, session); err != nil {
			return err
		}
		if err := deleteCode(ctx, tx, name); err != nil {
			return err
		}
		return noted(ctx, tx)
	})
}

// Invite gives a user a code to choose a password. Who had one loses it, with all
// their browsers, keys and all the other ways to come in, and so does who came in
// with the company: without it, nothing would end their keys anymore. Who never had
// any of them only loses the key of the link that they were given before there were
// passwords: their terminals go on.
func (s *Home) Invite(ctx context.Context, name string, code []byte, until time.Time) error {
	return s.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		var u userRow
		if err := tx.NewSelect().Model(&u).Where("name = ?", name).Where("NOT owner").Scan(ctx); err != nil {
			return notFound(err)
		}
		company, err := tx.NewSelect().Model((*identityRow)(nil)).Where("? = ?", bun.Ident("user"), name).Count(ctx)
		if err != nil {
			return err
		}
		keys := tx.NewDelete().Model((*keyRow)(nil)).Where("? = ?", bun.Ident("user"), name)
		if u.PasswordHash == "" && company == 0 {
			keys = keys.Where("name = ?", firstKey)
		}
		if _, err := keys.Exec(ctx); err != nil {
			return err
		}
		if _, err := tx.NewUpdate().Model((*userRow)(nil)).Set("password_hash = ''").Where("name = ?", name).Exec(ctx); err != nil {
			return err
		}
		if err := startOver(ctx, tx, name); err != nil {
			return err
		}
		if err := setCode(ctx, tx, name, code, until); err != nil {
			return err
		}
		return noted(ctx, tx)
	})
}

// ForgetWaysIn takes out of a copy what opens a door for a short time: no code or
// browser of this home is worth anything in another one. The name of a server stays
// with it too: two of them would fight for it.
func (s *Home) ForgetWaysIn(ctx context.Context) error {
	return s.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		for _, model := range []any{(*codeRow)(nil), (*sessionRow)(nil), (*httpsRow)(nil)} {
			if _, err := tx.NewDelete().Model(model).Where("1 = 1").Exec(ctx); err != nil {
				return err
			}
		}
		return nil
	})
}
