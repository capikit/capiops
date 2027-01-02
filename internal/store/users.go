package store

import (
	"bytes"
	"context"
	"errors"
	"slices"
	"time"

	"github.com/uptrace/bun"
)

type userRow struct {
	bun.BaseModel `bun:"table:users,alias:users"`
	Name          string `bun:",pk"`
	Created       int64  `bun:",notnull"`
	// Owner is of one of them, at most: the database has an index for that.
	Owner    bool   `bun:",notnull"`
	FullName string `bun:",notnull"`
	Email    string `bun:",notnull"` // of only one of them, when there is one
	// PasswordHash is empty for who has none: they did not accept their invitation
	// yet. Nothing else depends on having one, so there can be other ways to sign in.
	PasswordHash string `bun:",notnull"`
	Seen         *int64 `bun:","`         // in a browser
	Used         *int64 `bun:",scanonly"` // of its keys
	Invited      *int64 `bun:",scanonly"` // until when their code is good
	Company      bool   `bun:",scanonly"`
}

type accessRow struct {
	bun.BaseModel `bun:"table:access,alias:access"`
	User          string   `bun:",pk"`
	Project       string   `bun:",pk"`
	Role          string   `bun:",notnull"`
	Places        []string `bun:",notnull,type:text"`
	Tasks         []string `bun:",notnull,type:text"`
	Vault         bool     `bun:",notnull"`
}

// Access is what a user can do in a project.
type Access struct {
	Project string   `json:"project"` // or all
	Role    string   `json:"role"`
	On      []string `json:"on,omitempty"` // where an operator can run
	// Tasks are the ones that an operator can run, or all. In a request, nil is
	// that nobody said it, and an empty list is a mistake: one is not the other.
	Tasks []string `json:"tasks,omitzero"`
	// Vault is for who is not an admin: they look after the secrets of the project,
	// and never see a value. In a request, nil is that nobody said it.
	Vault *bool `json:"vault,omitempty"`
}

// KeepsVault says whether they look after the secrets without being an admin.
func (a Access) KeepsVault() bool { return a.Vault != nil && *a.Vault }

// User is somebody, or a device, that uses the capiops of a server.
type User struct {
	// Name is who they are, and never changes. FullName is how the pages call them,
	// and Email is another way to sign in. Both can be empty.
	Name     string     `json:"name"`
	FullName string     `json:"full_name,omitempty"`
	Email    string     `json:"email,omitempty"`
	Access   []Access   `json:"access"`
	Created  time.Time  `json:"created"`
	Used     *time.Time `json:"used,omitempty"` // the last time, more or less
	// Owner is the first one, who does everything and has no access to list.
	Owner bool `json:"owner,omitempty"`
	// HasPassword is false until they accept an invitation, and Invited is until
	// when the one that they have is good.
	HasPassword bool       `json:"has_password"`
	Invited     *time.Time `json:"invited,omitempty"`
	// Company is for who comes in with the login of the company.
	Company bool `json:"company,omitempty"`
}

func userOf(r userRow, all []accessRow) User {
	used := r.Used
	if used == nil || r.Seen != nil && *r.Seen > *used {
		used = r.Seen
	}
	return User{Name: r.Name, FullName: r.FullName, Email: r.Email, Access: accessOf(all, r.Name), Created: time.UnixMilli(r.Created), Used: timeOf(used), Owner: r.Owner, HasPassword: r.PasswordHash != "", Invited: timeOf(r.Invited), Company: r.Company}
}

// User is one of them, without when they last came in.
func (s *Home) User(ctx context.Context, name string) (*User, error) {
	u, _, err := s.UserPassword(ctx, name)
	return u, err
}

// UserPassword also gives the hash of the password, empty when there is none.
func (s *Home) UserPassword(ctx context.Context, name string) (*User, string, error) {
	var r userRow
	if err := s.db.NewSelect().Model(&r).Where("name = ?", name).Scan(ctx); err != nil {
		return nil, "", notFound(err)
	}
	var all []accessRow
	err := s.db.NewSelect().Model(&all).Where("? = ?", bun.Ident("user"), name).Order("project").Scan(ctx)
	u := userOf(r, all)
	return &u, r.PasswordHash, err
}

func (s *Home) Users(ctx context.Context) ([]User, error) {
	var rows []userRow
	if err := s.db.NewSelect().Model(&rows).ColumnExpr("?TableAlias.*").
		ColumnExpr("(?) AS used", s.db.NewSelect().Model((*keyRow)(nil)).ColumnExpr("max(used)").Where("? = ?", bun.Ident("api_keys.user"), bun.Ident("users.name"))).
		ColumnExpr("(?) AS invited", s.db.NewSelect().Model((*codeRow)(nil)).ColumnExpr("max(expires)").Where("? = ?", bun.Ident("codes.user"), bun.Ident("users.name")).Where("expires > ?", now())).
		ColumnExpr("EXISTS (?) AS company", s.db.NewSelect().Model((*identityRow)(nil)).ColumnExpr("1").Where("? = ?", bun.Ident("identities.user"), bun.Ident("users.name"))).
		Order("name").Scan(ctx); err != nil {
		return nil, err
	}
	var all []accessRow
	if err := s.db.NewSelect().Model(&all).Order("project").Scan(ctx); err != nil {
		return nil, err
	}
	out := make([]User, len(rows))
	for i, r := range rows {
		out[i] = userOf(r, all)
	}
	return out, nil
}

func accessOf(all []accessRow, user string) []Access {
	out := []Access{}
	for _, a := range all {
		if a.User == user {
			one := Access{Project: a.Project, Role: a.Role, On: a.Places}
			if len(a.Tasks) > 0 {
				one.Tasks = a.Tasks
			}
			if a.Vault {
				one.Vault = &a.Vault
			}
			out = append(out, one)
		}
	}
	return out
}

// Access is of one user.
func (s *Home) Access(ctx context.Context, user string) ([]Access, error) {
	var all []accessRow
	err := s.db.NewSelect().Model(&all).Where("? = ?", bun.Ident("user"), user).Order("project").Scan(ctx)
	return accessOf(all, user), err
}

func setAccess(ctx context.Context, tx bun.Tx, u User) error {
	if _, err := tx.NewDelete().Model((*accessRow)(nil)).Where("? = ?", bun.Ident("user"), u.Name).Exec(ctx); err != nil {
		return err
	}
	for _, a := range u.Access {
		if _, err := tx.NewInsert().Model(&accessRow{User: u.Name, Project: a.Project, Role: a.Role, Places: append([]string{}, a.On...), Tasks: append([]string{}, a.Tasks...), Vault: a.KeepsVault()}).Exec(ctx); err != nil {
			return err
		}
	}
	return nil
}

// AddUser also keeps their invitation, and says whether the name was free.
func (s *Home) AddUser(ctx context.Context, u User, code []byte, until time.Time) (added bool, err error) {
	err = s.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		if err := emailIsFree(ctx, tx, u.Email, u.Name); err != nil {
			return err
		}
		r, err := tx.NewInsert().Model(&userRow{Name: u.Name, FullName: u.FullName, Email: u.Email, Created: now()}).On("CONFLICT (name) DO NOTHING").Exec(ctx)
		if err != nil {
			return err
		}
		if n, err := r.RowsAffected(); err != nil || n == 0 {
			return err
		}
		added = true
		if err := setAccess(ctx, tx, u); err != nil {
			return err
		}
		if err := setCode(ctx, tx, u.Name, code, until); err != nil {
			return err
		}
		return noted(ctx, tx)
	})
	return added && err == nil, err
}

// EditUser changes all of what a user can do. The owner is not one of them here:
// there is nothing to change.
func (s *Home) EditUser(ctx context.Context, u User) error {
	return s.editUser(ctx, u, func(context.Context, bun.Tx) error { return nil })
}

// FollowCompany is EditUser by what the company says, with the settings that it was
// asked with.
func (s *Home) FollowCompany(ctx context.Context, u User, settings string) error {
	return s.editUser(ctx, u, func(ctx context.Context, tx bun.Tx) error { return sameCompany(ctx, tx, settings) })
}

func (s *Home) editUser(ctx context.Context, u User, good func(ctx context.Context, tx bun.Tx) error) error {
	return s.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		if err := good(ctx, tx); err != nil {
			return err
		}
		n, err := tx.NewSelect().Model((*userRow)(nil)).Where("name = ?", u.Name).Where("NOT owner").Count(ctx)
		if err != nil {
			return err
		}
		if n == 0 {
			return ErrNotFound
		}
		if err := setAccess(ctx, tx, u); err != nil {
			return err
		}
		return noted(ctx, tx)
	})
}

// DeleteUser also deletes their keys, their browsers and their invitation. It
// never deletes the owner.
func (s *Home) DeleteUser(ctx context.Context, name string) error {
	return s.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		if err := one(tx.NewDelete().Model(&userRow{Name: name}).WherePK().Where("NOT owner").Exec(ctx)); err != nil {
			return err
		}
		return noted(ctx, tx)
	})
}

// Adopt brings who can come in, the key of the vault and the audit from another
// home. It is for one that has none of that yet, but for its owner, who stays the
// owner. The one of the other home is then an admin of everything, as any other
// user. If they have the same name, they are the same person.
//
// Another user that has the name of the owner here does not come: their keys would
// be worth as much as the ones of the owner.
//
// Sealed is what was closed here and stays, closed again by the vault that comes.
func (s *Home) Adopt(ctx context.Context, from *Home, sealed Sealed) error {
	return s.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		var (
			vault  []vaultRow
			users  []userRow
			access []accessRow
			keys   []keyRow
			audit  []auditRow
			passes []passkeyRow
			steps  []stepRow
			codes  []reserveRow
			firm   []companyRow
			people []identityRow
		)
		if err := from.db.NewSelect().Model(&users).Scan(ctx); err != nil {
			return err
		}
		for _, rows := range []any{&vault, &access, &keys, &audit, &passes, &steps, &codes, &firm, &people} {
			if err := from.db.NewSelect().Model(rows).Scan(ctx); err != nil {
				return err
			}
		}
		add := func(n int, rows any) error {
			if n == 0 {
				return nil
			}
			_, err := tx.NewInsert().Model(rows).Exec(ctx)
			return err
		}
		if len(vault) > 0 { // a new server has one already, with nothing in it
			if _, err := tx.NewDelete().Model((*vaultRow)(nil)).Where("1 = 1").Exec(ctx); err != nil {
				return err
			}
		}
		if err := add(len(vault), &vault); err != nil {
			return err
		}
		owner, err := ownerIn(ctx, tx)
		if err != nil {
			return err
		}
		stays := owner
		other := "" // a user of there that is not the owner of here
		if owner != "" {
			for i := range users {
				if users[i].Name == owner && !users[i].Owner {
					other = owner
				}
				if users[i].Owner && users[i].Name != owner {
					access = append(access, accessRow{User: users[i].Name, Project: "all", Role: "admin", Places: []string{}, Tasks: []string{}})
				}
				users[i].Owner = false
			}
			users = slices.DeleteFunc(users, func(u userRow) bool { return u.Name == owner })
			access = slices.DeleteFunc(access, func(a accessRow) bool { return a.User == owner })
		}
		if stays != "" {
			me, err := emailIn(ctx, tx, stays)
			if err != nil {
				return err
			}
			for i := range users {
				if users[i].Email == me {
					users[i].Email = ""
				}
			}
		}
		if err := add(len(users), &users); err != nil {
			return err
		}
		if err := add(len(access), &access); err != nil {
			return err
		}
		if owner == "" { // it can have come now
			if owner, err = ownerIn(ctx, tx); err != nil {
				return err
			}
		}
		if owner != "" {
			if err := errors.Join(deleteCode(ctx, tx, ""), ownKeys(ctx, tx, owner)); err != nil {
				return err
			}
		}
		var here []keyRow
		if err := tx.NewSelect().Model(&here).Scan(ctx); err != nil {
			return err
		}
		keys = slices.DeleteFunc(keys, func(k keyRow) bool {
			// An agent comes in again: what renews its key is only of the old server.
			return k.Agent || other != "" && k.User == other || k.User == "" && k.Name == firstKey
		})
		for i := range keys {
			keys[i].ID = 0
			if keys[i].User == "" { // of before the owner had a name
				keys[i].User = owner
			}
		}
		keys = slices.DeleteFunc(keys, func(k keyRow) bool {
			return slices.ContainsFunc(here, func(h keyRow) bool { return h.User == k.User && h.Name == k.Name })
		})
		var mine [][]byte
		if err := tx.NewSelect().Model((*passkeyRow)(nil)).Column("id").Scan(ctx, &mine); err != nil {
			return err
		}
		passes = slices.DeleteFunc(passes, func(p passkeyRow) bool {
			return other != "" && p.User == other || slices.ContainsFunc(mine, func(id []byte) bool { return bytes.Equal(id, p.ID) })
		})
		if err := add(len(passes), &passes); err != nil {
			return err
		}
		// Who is here already has what they chose here.
		steps = slices.DeleteFunc(steps, func(x stepRow) bool { return stays != "" && x.User == stays })
		codes = slices.DeleteFunc(codes, func(x reserveRow) bool { return stays != "" && x.User == stays })
		if err := add(len(steps), &steps); err != nil {
			return err
		}
		if err := add(len(codes), &codes); err != nil {
			return err
		}
		if len(firm) > 0 {
			if _, err := tx.NewDelete().Model((*companyRow)(nil)).Where("1 = 1").Exec(ctx); err != nil {
				return err
			}
		}
		if err := add(len(firm), &firm); err != nil {
			return err
		}
		var known []identityRow
		if err := tx.NewSelect().Model(&known).Scan(ctx); err != nil {
			return err
		}
		people = slices.DeleteFunc(people, func(p identityRow) bool {
			return other != "" && p.User == other || slices.ContainsFunc(known, func(k identityRow) bool { return k.Provider == p.Provider && k.Subject == p.Subject })
		})
		if err := add(len(people), &people); err != nil {
			return err
		}
		if err := sealed.put(ctx, tx, len(firm) == 0); err != nil {
			return err
		}
		for i := range audit {
			audit[i].ID = 0 // what was done here already stays
		}
		for some := range slices.Chunk(audit, 500) {
			if err := add(len(some), &some); err != nil {
				return err
			}
		}
		return add(len(keys), &keys)
	})
}
