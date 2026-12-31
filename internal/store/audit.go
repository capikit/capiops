package store

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/uptrace/bun"
)

type auditRow struct {
	bun.BaseModel `bun:"table:audit,alias:audit"`
	ID            int64  `bun:",pk,autoincrement"`
	Happened      int64  `bun:",notnull"`
	ByUser        string `bun:",notnull"`
	Agent         bool   `bun:",notnull"`
	Address       string `bun:",notnull"`
	Project       string `bun:",notnull"`
	Action        string `bun:",notnull"`
	Target        string `bun:",notnull"`
	Before        string `bun:",notnull"`
	After         string `bun:",notnull"`
	Detail        string `bun:",notnull"`
}

// Change is one line of the audit: who changed what. It never has a password,
// a key, a token or the text of a file.
type Change struct {
	ID int64     `json:"id"`
	At time.Time `json:"at"`
	By string    `json:"by"` // the user, or nobody when it was the owner in the terminal of the server
	// Agent says that an AI agent did it, for that one.
	Agent bool `json:"agent,omitempty"`
	// Address is where it came from, when it was by the network.
	Address string `json:"address,omitempty"`
	Project string `json:"project,omitempty"` // empty when it is of all of them
	Action  string `json:"action"`            // as in the terminal: user create
	Target  string `json:"target,omitempty"`
	// Before and After are values, or the fingerprints of a file.
	Before string `json:"before,omitempty"`
	After  string `json:"after,omitempty"`
	Detail string `json:"detail,omitempty"`
}

// Who is the one that did it, to read. A user that is called owner is not the
// owner: a name has no spaces.
func (c Change) Who() string {
	who := c.By
	if who == "" {
		who = "the owner"
	}
	if c.Agent {
		who += ", with an AI agent"
	}
	return who
}

func changeOf(r auditRow) Change {
	return Change{ID: r.ID, At: time.UnixMilli(r.Happened), By: r.ByUser, Agent: r.Agent, Address: r.Address, Project: r.Project,
		Action: r.Action, Target: r.Target, Before: r.Before, After: r.After, Detail: r.Detail}
}

type noteKey struct{}

// note is a change that waits for the transaction that makes it.
type note struct {
	change *Change
	keep   time.Duration
	done   bool
}

// WithChange calls do, whose change of this database is only kept together with
// its line in the audit: both of them, or none. do can still complete the line
// before it calls the store.
func (s *Home) WithChange(ctx context.Context, c *Change, keep time.Duration, do func(context.Context) error) error {
	n := &note{change: c, keep: keep}
	if err := do(context.WithValue(ctx, noteKey{}, n)); err != nil || n.done {
		return err
	}
	return errors.New("capiops made this change without its line in the audit: " + c.Action)
}

// noted writes the change that waits in ctx, if there is one. Every function
// that WithChange is used with calls it at the end of its transaction.
func noted(ctx context.Context, tx bun.IDB) error {
	n, _ := ctx.Value(noteKey{}).(*note)
	if n == nil || n.done {
		return nil
	}
	if err := addChange(ctx, tx, *n.change, n.keep); err != nil {
		return fmt.Errorf("nothing was changed, because it could not be written in the audit: %w", err)
	}
	n.done = true
	return nil
}

// AddChange writes one line, and forgets the ones that are older than keep. With
// 0, all of them stay.
func (s *Home) AddChange(ctx context.Context, c Change, keep time.Duration) error {
	return s.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error { return addChange(ctx, tx, c, keep) })
}

func addChange(ctx context.Context, db bun.IDB, c Change, keep time.Duration) error {
	at := now()
	r := &auditRow{Happened: at, ByUser: c.By, Agent: c.Agent, Address: c.Address, Project: c.Project,
		Action: c.Action, Target: c.Target, Before: c.Before, After: c.After, Detail: c.Detail}
	if _, err := db.NewInsert().Model(r).Exec(ctx); err != nil || keep <= 0 {
		return err
	}
	_, err := db.NewDelete().Model((*auditRow)(nil)).Where("happened < ?", at-keep.Milliseconds()).Exec(ctx)
	return err
}

// WhichChanges chooses some of the audit. The zero value is all of it.
type WhichChanges struct {
	Project string
	// In are the only projects that can be seen. Nil is everything, also what is
	// of no project.
	In    []string
	User  string // or owner, with or without their name. A user can be called that too: both come
	Since time.Time
	Until time.Time // without it
}

// Changes are the last ones, the newest first.
func (s *Home) Changes(ctx context.Context, which WhichChanges, limit int) ([]Change, error) {
	var rows []auditRow
	q := s.db.NewSelect().Model(&rows).OrderExpr("happened DESC, id DESC").Limit(int64(limit))
	if which.Project != "" {
		q = q.Where("project = ?", which.Project)
	}
	if which.In != nil {
		q = q.Where("project <> ''").Where("project IN (?)", bun.List(which.In))
	}
	switch which.User {
	case "":
	case "owner":
		q = q.Where("by_user IN ('', 'owner') OR by_user IN (?)", s.db.NewSelect().Model((*userRow)(nil)).Column("name").Where("owner"))
	default:
		q = q.Where("by_user = ?", which.User)
	}
	if !which.Since.IsZero() {
		q = q.Where("happened >= ?", which.Since.UnixMilli())
	}
	if !which.Until.IsZero() {
		q = q.Where("happened < ?", which.Until.UnixMilli())
	}
	if err := q.Scan(ctx); err != nil {
		return nil, err
	}
	out := make([]Change, len(rows))
	for i, r := range rows {
		out[i] = changeOf(r)
	}
	return out, nil
}
