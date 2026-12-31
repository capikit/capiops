package store

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/capikit/capiops/internal/project"
	"github.com/uptrace/bun"
)

// Decision is where a request to run something is.
type Decision string

const (
	Waiting   Decision = "waiting"
	Approved  Decision = "approved"
	Refused   Decision = "refused"
	Withdrawn Decision = "withdrawn" // by who asked
	Expired   Decision = "expired"
	// Outdated is one that cannot be approved anymore, because something of it
	// is not as it was. Its note says what.
	Outdated Decision = "outdated"
)

// ApprovalTime is how long a request waits.
const ApprovalTime = 24 * time.Hour

type approvalRow struct {
	bun.BaseModel `bun:"table:approvals,alias:approvals"`
	ID            int64          `bun:",pk,autoincrement"`
	State         Decision       `bun:",notnull"`
	Asked         int64          `bun:",notnull"`
	ByUser        string         `bun:",notnull"`
	UserSince     int64          `bun:",notnull"`
	Role          string         `bun:",notnull"`
	Agent         bool           `bun:",notnull"`
	Reason        string         `bun:",notnull"`
	Task          string         `bun:",notnull"`
	Command       string         `bun:",notnull"`
	Schedule      string         `bun:",notnull"`
	Hosts         []string       `bun:",notnull,type:text"`
	Protected     []string       `bun:",notnull,type:text"`
	Vars          []string       `bun:",notnull,type:text"`
	Box           []byte         `bun:","`
	Sudo          bool           `bun:",notnull"`
	Trace         bool           `bun:",notnull"`
	Forks         int            `bun:",notnull"`
	SSHConfig     string         `bun:"ssh_config,notnull"`
	Files         []project.Used `bun:",notnull,type:text"`
	Decided       *int64         `bun:","`
	DecidedBy     string         `bun:",notnull"`
	Note          string         `bun:",notnull"`
	Run           int64          `bun:",notnull"`
}

// Approval is a request to run something on protected hosts, and its answer.
type Approval struct {
	ID    int64     `json:"id"`
	State Decision  `json:"state"`
	Asked time.Time `json:"asked"`
	Until time.Time `json:"until"` // after this, it is asked again
	By    string    `json:"by,omitempty"`
	// Agent says that an AI agent asked for it, for that person.
	Agent  bool   `json:"agent,omitempty"`
	Reason string `json:"reason,omitempty"` // of who asked
	Task   string `json:"task"`
	// Command is of exec.
	Command string `json:"command,omitempty"`
	// Schedule is the one that would run by itself, if the request is about one.
	Schedule  string   `json:"schedule,omitempty"`
	Hosts     []string `json:"hosts"`
	Protected []string `json:"protected"` // the ones of them that make it wait
	// Vars are only the names. The values are closed with the vault.
	Vars      []string `json:"vars,omitempty"`
	Sudo      bool     `json:"sudo,omitempty"`
	Trace     bool     `json:"trace,omitempty"`
	Forks     int      `json:"forks,omitempty"`
	SSHConfig string   `json:"ssh_config,omitempty"`
	// Files are the versions that were asked for. Any other is another request.
	Files     []project.Used `json:"files"`
	Decided   *time.Time     `json:"decided,omitempty"`
	DecidedBy string         `json:"decided_by,omitempty"` // the user, or nobody when it was the owner
	Note      string         `json:"note,omitempty"`       // why it was refused, or cannot be approved
	Run       int64          `json:"run,omitempty"`        // the execution, once approved

	Box       []byte `json:"-"` // the values of Vars. Gone as soon as there is an answer
	UserSince int64  `json:"-"` // when that user was made: another one can take the name
	Role      string `json:"-"` // that they had at the time. It never runs with more
}

// Who asked, to read.
func (a Approval) Who() string { return Change{By: a.By, Agent: a.Agent}.Who() }

// Decider is who answered, to read.
func (a Approval) Decider() string { return Change{By: a.DecidedBy}.Who() }

func approvalOf(r approvalRow) Approval {
	return Approval{ID: r.ID, State: r.State, Asked: time.UnixMilli(r.Asked), Until: time.UnixMilli(r.Asked).Add(ApprovalTime), By: r.ByUser, UserSince: r.UserSince, Role: r.Role,
		Agent: r.Agent, Reason: r.Reason, Task: r.Task, Command: r.Command, Schedule: r.Schedule, Hosts: r.Hosts, Protected: r.Protected,
		Vars: r.Vars, Box: r.Box, Sudo: r.Sudo, Trace: r.Trace, Forks: r.Forks, SSHConfig: r.SSHConfig, Files: r.Files,
		Decided: timeOf(r.Decided), DecidedBy: r.DecidedBy, Note: r.Note, Run: r.Run}
}

// AddApproval saves a request, and forgets the oldest ones that have an answer.
// The one that a schedule depends on stays.
func (s *Store) AddApproval(ctx context.Context, a Approval, keep int) (int64, error) {
	r := &approvalRow{State: Waiting, Asked: now(), ByUser: a.By, UserSince: a.UserSince, Role: a.Role, Agent: a.Agent, Reason: a.Reason, Task: a.Task, Command: a.Command, Schedule: a.Schedule,
		Hosts: a.Hosts, Protected: a.Protected, Vars: append([]string{}, a.Vars...), Sudo: a.Sudo, Trace: a.Trace, Forks: a.Forks, SSHConfig: a.SSHConfig, Files: a.Files}
	err := s.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		if _, err := tx.NewInsert().Model(r).Exec(ctx); err != nil {
			return err
		}
		if a.Schedule != "" {
			if _, err := tx.NewUpdate().Model((*scheduleRow)(nil)).Set("approval = ?", r.ID).Where("name = ?", a.Schedule).Exec(ctx); err != nil {
				return err
			}
		}
		_, err := tx.NewDelete().Model((*approvalRow)(nil)).Where("id <= ?", r.ID-int64(keep)).Where("state <> ?", Waiting).
			Where("id NOT IN (SELECT approval FROM schedules)").Exec(ctx)
		return err
	})
	return r.ID, err
}

// SetBox keeps the values of a request, that are closed with its number.
func (s *Store) SetBox(ctx context.Context, id int64, box []byte) error {
	return one(s.db.NewUpdate().Model((*approvalRow)(nil)).Set("box = ?", box).Where("id = ?", id).Where("state = ?", Waiting).Exec(ctx))
}

// Expire ends the requests that nobody answered in time.
func (s *Store) Expire(ctx context.Context, at time.Time) error {
	_, err := s.db.NewUpdate().Model((*approvalRow)(nil)).Set("state = ?", Expired).Set("box = NULL").Set("decided = asked + ?", ApprovalTime.Milliseconds()).
		Where("state = ?", Waiting).Where("asked <= ?", at.Add(-ApprovalTime).UnixMilli()).Exec(ctx)
	return err
}

// WhichApprovals chooses some. The zero value is all of them.
type WhichApprovals struct {
	State Decision
	By    *string // only asked by this one, who has no name when it is the owner
}

// Approvals are the last ones, the newest first.
func (s *Store) Approvals(ctx context.Context, which WhichApprovals, limit int) ([]Approval, error) {
	var rows []approvalRow
	q := s.db.NewSelect().Model(&rows).OrderExpr("id DESC").Limit(int64(limit))
	if which.State != "" {
		q = q.Where("state = ?", which.State)
	}
	if which.By != nil {
		q = q.Where("by_user = ?", *which.By)
	}
	if err := q.Scan(ctx); err != nil {
		return nil, err
	}
	out := make([]Approval, len(rows))
	for i, r := range rows {
		out[i] = approvalOf(r)
	}
	return out, nil
}

// Waits is how many requests have no answer yet.
func (s *Store) Waits(ctx context.Context) (int64, error) {
	return s.db.NewSelect().Model((*approvalRow)(nil)).Where("state = ?", Waiting).Where("asked > ?", time.Now().Add(-ApprovalTime).UnixMilli()).Count(ctx)
}

func (s *Store) Approval(ctx context.Context, id int64) (*Approval, error) {
	var r approvalRow
	if err := s.db.NewSelect().Model(&r).Where("id = ?", id).Scan(ctx); err != nil {
		return nil, fmt.Errorf("the request %d: %w", id, notFound(err))
	}
	out := approvalOf(r)
	return &out, nil
}

// ErrDecided is for a request that has its answer already.
var ErrDecided = errors.New("it does not wait for approval anymore")

// Decide answers a request that still waits, once.
func (s *Store) Decide(ctx context.Context, id int64, state Decision, by, note string) error {
	return decide(ctx, s.db, id, state, by, note)
}

func decide(ctx context.Context, db bun.IDB, id int64, state Decision, by, note string) error {
	at := now()
	err := one(db.NewUpdate().Model((*approvalRow)(nil)).Set("state = ?", state).Set("decided = ?", at).Set("decided_by = ?", by).Set("note = ?", note).Set("box = NULL").
		Where("id = ?", id).Where("state = ?", Waiting).Where("asked > ?", at-ApprovalTime.Milliseconds()).Exec(ctx))
	if errors.Is(err, ErrNotFound) {
		return ErrDecided
	}
	return err
}

// StartApproved is StartRun for a request that waits, with its answer: both, or
// none. So it runs once, whoever else approves it at the same time.
func (s *Store) StartApproved(ctx context.Context, request int64, x Run, keep int) (id int64, err error) {
	x.Approval = request
	err = s.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		if err := decide(ctx, tx, request, Approved, x.ApprovedBy, ""); err != nil {
			return err
		}
		if id, err = addRun(ctx, tx, startOf(x), keep); err != nil {
			return err
		}
		return one(tx.NewUpdate().Model((*approvalRow)(nil)).Set("run = ?", id).Where("id = ?", request).Exec(ctx))
	})
	return id, err
}

// VoidApprovals ends all that waits, and says why.
func (s *Store) VoidApprovals(ctx context.Context, why string) error {
	_, err := s.db.NewUpdate().Model((*approvalRow)(nil)).Set("state = ?", Outdated).Set("decided = ?", now()).Set("note = ?", why).Set("box = NULL").
		Where("state = ?", Waiting).Exec(ctx)
	return err
}
