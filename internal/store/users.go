package store

import (
	"context"
	"slices"
	"time"

	"github.com/uptrace/bun"
)

type userRow struct {
	bun.BaseModel `bun:"table:users,alias:users"`
	Name          string `bun:",pk"`
	Created       int64  `bun:",notnull"`
	Used          *int64 `bun:",scanonly"` // of its keys
}

type accessRow struct {
	bun.BaseModel `bun:"table:access,alias:access"`
	User          string   `bun:",pk"`
	Project       string   `bun:",pk"`
	Role          string   `bun:",notnull"`
	Places        []string `bun:",notnull,type:text"`
	Tasks         []string `bun:",notnull,type:text"`
}

// Access is what a user can do in a project.
type Access struct {
	Project string   `json:"project"` // or all
	Role    string   `json:"role"`
	On      []string `json:"on,omitempty"` // where an operator can run
	// Tasks are the ones that an operator can run, or all. In a request, nil is
	// that nobody said it, and an empty list is a mistake: one is not the other.
	Tasks []string `json:"tasks,omitzero"`
}

// User is somebody, or a device, that uses the capiops of a server.
type User struct {
	Name    string     `json:"name"`
	Access  []Access   `json:"access"`
	Created time.Time  `json:"created"`
	Used    *time.Time `json:"used,omitempty"` // the last time, more or less
}

func (s *Home) Users(ctx context.Context) ([]User, error) {
	var rows []userRow
	if err := s.db.NewSelect().Model(&rows).ColumnExpr("?TableAlias.*").
		ColumnExpr("(?) AS used", s.db.NewSelect().Model((*keyRow)(nil)).ColumnExpr("max(used)").Where("? = ?", bun.Ident("api_keys.user"), bun.Ident("users.name"))).Order("name").Scan(ctx); err != nil {
		return nil, err
	}
	var all []accessRow
	if err := s.db.NewSelect().Model(&all).Order("project").Scan(ctx); err != nil {
		return nil, err
	}
	out := make([]User, len(rows))
	for i, r := range rows {
		out[i] = User{Name: r.Name, Access: accessOf(all, r.Name), Created: time.UnixMilli(r.Created), Used: timeOf(r.Used)}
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
		if _, err := tx.NewInsert().Model(&accessRow{User: u.Name, Project: a.Project, Role: a.Role, Places: append([]string{}, a.On...), Tasks: append([]string{}, a.Tasks...)}).Exec(ctx); err != nil {
			return err
		}
	}
	return nil
}

// AddUser also adds their first key, and says whether the name was free.
func (s *Home) AddUser(ctx context.Context, u User, k Key, hash []byte) (added bool, err error) {
	err = s.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		r, err := tx.NewInsert().Model(&userRow{Name: u.Name, Created: now()}).On("CONFLICT (name) DO NOTHING").Exec(ctx)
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
		if _, err = tx.NewInsert().Model(rowOf(k, hash)).Exec(ctx); err != nil {
			return err
		}
		return noted(ctx, tx)
	})
	return added && err == nil, err
}

// EditUser changes all of what a user can do.
func (s *Home) EditUser(ctx context.Context, u User) error {
	return s.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		n, err := tx.NewSelect().Model((*userRow)(nil)).Where("name = ?", u.Name).Count(ctx)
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

// DeleteUser also deletes their keys.
func (s *Home) DeleteUser(ctx context.Context, name string) error {
	return s.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		if err := one(tx.NewDelete().Model(&userRow{Name: name}).WherePK().Exec(ctx)); err != nil {
			return err
		}
		return noted(ctx, tx)
	})
}

// Adopt brings who can come in, the key of the vault and the audit from another
// home. It is for one that has none of that yet.
func (s *Home) Adopt(ctx context.Context, from *Home) error {
	return s.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		var (
			vault  []vaultRow
			users  []userRow
			access []accessRow
			keys   []keyRow
			audit  []auditRow
		)
		for _, rows := range []any{&vault, &users, &access, &keys, &audit} {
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
		if err := add(len(users), &users); err != nil {
			return err
		}
		if err := add(len(access), &access); err != nil {
			return err
		}
		// The owner of a new server already has a key to come in, that stays.
		var here []keyRow
		if err := tx.NewSelect().Model(&here).Scan(ctx); err != nil {
			return err
		}
		keys = slices.DeleteFunc(keys, func(k keyRow) bool {
			// An agent comes in again: what renews its key is only of the old server.
			return k.Agent || slices.ContainsFunc(here, func(h keyRow) bool { return h.User == k.User && h.Name == k.Name })
		})
		for i := range keys {
			keys[i].ID = 0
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
