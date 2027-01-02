package store

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/uptrace/bun"
)

type companyRow struct {
	bun.BaseModel `bun:"table:company,alias:company"`
	ID            int    `bun:",pk"`
	Settings      string `bun:",notnull"`
	OIDCSecret    []byte `bun:"oidc_secret"`
	LDAPPassword  []byte `bun:"ldap_password"`
}

// identityRow is who a person of the company is here.
type identityRow struct {
	bun.BaseModel `bun:"table:identities,alias:identities"`
	Provider      string `bun:",pk"`
	Subject       string `bun:",pk"`
	User          string `bun:",notnull"`
	Made          bool   `bun:",notnull"`
	Groups        string `bun:",notnull"` // in JSON
	Seen          int64  `bun:",notnull"`
	Known         []byte `bun:",notnull"`
	Created       int64  `bun:",notnull"`
}

// Company is the login of a company. The secrets are closed by the vault.
type Company struct {
	Settings                 string // in JSON
	OIDCSecret, LDAPPassword []byte
}

// Identity is one person of the company. Subject never changes there, as a name
// does. Made is for who came in the first time this way, and did not exist here.
type Identity struct {
	Provider, Subject, User string
	Made                    bool
	// Groups and Seen are of the last time that the company said who they are.
	Groups []string
	Seen   time.Time
	// Known is a random secret, for the browsers where they came in before.
	Known []byte
	// Settings are the ones of the company that said it. They are not kept: when an
	// admin changed them meanwhile, what it said is not good anymore.
	Settings string
}

// ErrCompanyChanged is for who was coming in while an admin changed how.
var ErrCompanyChanged = errors.New("the login of the company changed meanwhile")

func sameCompany(ctx context.Context, tx bun.Tx, settings string) error {
	n, err := tx.NewSelect().Model((*companyRow)(nil)).Where("settings = ?", settings).Count(ctx)
	if err == nil && n == 0 {
		err = ErrCompanyChanged
	}
	return err
}

func (r identityRow) public() (i Identity, err error) {
	i = Identity{Provider: r.Provider, Subject: r.Subject, User: r.User, Made: r.Made, Seen: time.UnixMilli(r.Seen), Known: r.Known}
	return i, json.Unmarshal([]byte(r.Groups), &i.Groups)
}

// Follow is what a change in the login of the company does to who came in with it.
type Follow struct {
	User   User
	Access bool // it is another one
	Out    bool // they have no way to come in anymore
}

// Company is empty when there is none.
func (s *Home) Company(ctx context.Context) (Company, error) {
	var r companyRow
	err := notFound(s.db.NewSelect().Model(&r).Where("id = 1").Scan(ctx))
	if errors.Is(err, ErrNotFound) {
		err = nil
	}
	return Company{r.Settings, r.OIDCSecret, r.LDAPPassword}, err
}

// SetCompany takes the place of the one before. With no settings, there is none.
// Who came in with it stays: it can come back.
func (s *Home) SetCompany(ctx context.Context, c Company, after []Follow) error {
	return s.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		if _, err := tx.NewDelete().Model((*companyRow)(nil)).Where("1 = 1").Exec(ctx); err != nil {
			return err
		}
		if c.Settings != "" {
			if _, err := tx.NewInsert().Model(&companyRow{ID: 1, Settings: c.Settings, OIDCSecret: c.OIDCSecret, LDAPPassword: c.LDAPPassword}).Exec(ctx); err != nil {
				return err
			}
		}
		for _, f := range after {
			if f.Access {
				if err := setAccess(ctx, tx, f.User); err != nil {
					return err
				}
			}
			if f.Out {
				_, err := tx.NewUpdate().Model((*identityRow)(nil)).Set("seen = 0").Where("? = ?", bun.Ident("user"), f.User.Name).Exec(ctx)
				if err := errors.Join(err, endSessions(ctx, tx, f.User.Name, nil)); err != nil {
					return err
				}
			}
		}
		return noted(ctx, tx)
	})
}

func (s *Home) Identity(ctx context.Context, provider, subject string) (Identity, error) {
	var r identityRow
	err := s.db.NewSelect().Model(&r).Where("provider = ?", provider).Where("subject = ?", subject).Scan(ctx)
	if err != nil {
		return Identity{}, notFound(err)
	}
	return r.public()
}

// Identities are the ones of a user, or of all with an empty name.
func (s *Home) Identities(ctx context.Context, user string) (out []Identity, err error) {
	var rows []identityRow
	q := s.db.NewSelect().Model(&rows).Order("user", "provider")
	if user != "" {
		q = q.Where("? = ?", bun.Ident("user"), user)
	}
	if err := q.Scan(ctx); err != nil {
		return nil, err
	}
	for _, r := range rows {
		i, err := r.public()
		if err != nil {
			return nil, err
		}
		out = append(out, i)
	}
	return out, nil
}

func addIdentity(ctx context.Context, tx bun.Tx, i Identity) error {
	groups, err := json.Marshal(i.Groups)
	if err != nil {
		return err
	}
	_, err = tx.NewInsert().Model(&identityRow{Provider: i.Provider, Subject: i.Subject, User: i.User, Made: i.Made, Groups: string(groups), Seen: now(), Known: i.Known, Created: now()}).Exec(ctx)
	return err
}

// AddCompanyUser is for who came in the first time. Nobody that exists is changed:
// it is ErrName when the name is of another person.
func (s *Home) AddCompanyUser(ctx context.Context, u User, i Identity) error {
	return s.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		if err := sameCompany(ctx, tx, i.Settings); err != nil {
			return err
		}
		if err := emailIsFree(ctx, tx, u.Email, u.Name); errors.Is(err, ErrEmail) {
			u.Email = "" // the company does not take it from who has it here
		} else if err != nil {
			return err
		}
		r, err := tx.NewInsert().Model(&userRow{Name: u.Name, FullName: u.FullName, Email: u.Email, Created: now()}).On("CONFLICT (name) DO NOTHING").Exec(ctx)
		if err != nil {
			return err
		}
		if n, err := r.RowsAffected(); err != nil {
			return err
		} else if n == 0 {
			return ErrName
		}
		if err := errors.Join(setAccess(ctx, tx, u), addIdentity(ctx, tx, i)); err != nil {
			return err
		}
		return noted(ctx, tx)
	})
}

// Connect is for a user that exists, who proved it with their password. They have
// one identity of each provider.
func (s *Home) Connect(ctx context.Context, i Identity, password string) error {
	return s.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		if err := errors.Join(sameCompany(ctx, tx, i.Settings), hasPassword(ctx, tx, i.User, password)); err != nil {
			return err
		}
		if _, err := tx.NewDelete().Model((*identityRow)(nil)).Where("? = ?", bun.Ident("user"), i.User).Where("provider = ?", i.Provider).Exec(ctx); err != nil {
			return err
		}
		if err := addIdentity(ctx, tx, i); err != nil {
			return err
		}
		return noted(ctx, tx)
	})
}

// Disconnect is only for who has a password too, or nobody could come in.
func (s *Home) Disconnect(ctx context.Context, user string) error {
	return s.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		if n, err := tx.NewSelect().Model((*userRow)(nil)).Where("name = ?", user).Where("password_hash <> ''").Count(ctx); err != nil {
			return err
		} else if n == 0 {
			return ErrNotFound
		}
		if err := deleteIdentities(ctx, tx, user); err != nil {
			return err
		}
		return noted(ctx, tx)
	})
}

func deleteIdentities(ctx context.Context, tx bun.Tx, user string) error {
	_, err := tx.NewDelete().Model((*identityRow)(nil)).Where("? = ?", bun.Ident("user"), user).Exec(ctx)
	return err
}

// Sealed are the secrets of a server, outside of its projects.
type Sealed struct {
	Second  map[string][]byte // of each user
	HTTPS   *HTTPS
	Company *Company
}

func (x Sealed) put(ctx context.Context, tx bun.Tx, company bool) error {
	for user, secret := range x.Second {
		if _, err := tx.NewUpdate().Model((*stepRow)(nil)).Set("secret = ?", secret).Where("? = ?", bun.Ident("user"), user).Exec(ctx); err != nil {
			return err
		}
	}
	if h := x.HTTPS; h != nil {
		if _, err := tx.NewUpdate().Model((*httpsRow)(nil)).Set("token = ?", h.Token).Set("account = ?", h.Account).Set("certificate = ?", h.Certificate).Where("1 = 1").Exec(ctx); err != nil {
			return err
		}
	}
	if c := x.Company; c != nil && company {
		if _, err := tx.NewUpdate().Model((*companyRow)(nil)).Set("oidc_secret = ?", c.OIDCSecret).Set("ldap_password = ?", c.LDAPPassword).Where("1 = 1").Exec(ctx); err != nil {
			return err
		}
	}
	return nil
}
