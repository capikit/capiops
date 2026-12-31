package store

import (
	"context"
	"fmt"
	"time"

	"github.com/capikit/capiops/internal/core"
	"github.com/capikit/capiops/internal/project"
	"github.com/uptrace/bun"
)

type State string

const (
	Running State = "running"
	Ended   State = "ended"
	// Lost is a run whose program died without saying how it ended.
	Lost State = "lost"
	// Missed is a time of a schedule when nothing ran. Its note says why.
	Missed State = "missed"

	// Beat is how often a run says that it is alive.
	Beat = 2 * time.Second
	dead = 8 * Beat
)

type runRow struct {
	bun.BaseModel `bun:"table:runs,alias:runs"`
	ID            int64          `bun:",pk,autoincrement"`
	Task          string         `bun:",notnull"`
	IsCheck       bool           `bun:",notnull"`
	Started       int64          `bun:",notnull"`
	Alive         int64          `bun:",notnull"`
	Ended         *int64         `bun:","`
	Cancel        bool           `bun:",notnull"`
	Hosts         []string       `bun:",notnull,type:text"`
	Summary       *core.Summary  `bun:",type:text"`
	Steps         int            `bun:",notnull"`
	Files         []project.Used `bun:",notnull,type:text"`
	Secrets       []string       `bun:",notnull,type:text"`
	ByUser        string         `bun:",notnull"`
	Agent         bool           `bun:",notnull"`
	Schedule      string         `bun:",notnull"`
	Note          string         `bun:",notnull"`
	Approval      int64          `bun:",notnull"`
	ApprovedBy    string         `bun:",notnull"`
	Command       string         `bun:",scanonly"`
}

type Run struct {
	ID      int64  `json:"id"`
	Task    string `json:"task"`
	Command string `json:"command,omitempty"` // of exec: how it starts, as the first answer tells
	By      string `json:"by,omitempty"`      // the user, or nobody when it was the owner
	Agent   bool   `json:"agent,omitempty"`   // an AI agent asked for it, for that one
	// Schedule is the one that started it, or that should have.
	Schedule string         `json:"schedule,omitempty"`
	Note     string         `json:"note,omitempty"` // of what was missed: why
	Check    bool           `json:"check"`
	State    State          `json:"state"`
	Started  time.Time      `json:"started"`
	Hosts    []string       `json:"hosts"`
	Steps    int            `json:"steps"`             // expected in each server
	Files    []project.Used `json:"files,omitempty"`   // the tasks and modules that it was made of
	Secrets  []string       `json:"secrets,omitempty"` // the names of the ones that it used
	Summary  *core.Summary  `json:"summary,omitempty"` // when it ended
	// Approval is the request that it waited for, when it needed one, and
	// ApprovedBy the user who said yes, or nobody when it was the owner.
	Approval   int64  `json:"approval,omitempty"`
	ApprovedBy string `json:"approved_by,omitempty"`
}

// Approver is who approved it, to read. Nothing when nobody had to.
func (r Run) Approver() string {
	if r.Approval == 0 {
		return ""
	}
	return Change{By: r.ApprovedBy}.Who()
}

// Who is the one that asked for it, to read. Nothing for the owner.
func (r Run) Who() string {
	switch {
	case r.Schedule != "":
		return "the schedule " + r.Schedule
	case r.Agent && r.By != "":
		return r.By + ", with an AI agent"
	case r.Agent:
		return "an AI agent"
	}
	return r.By
}

func runOf(r runRow) Run {
	out := Run{ID: r.ID, Task: r.Task, Command: r.Command, By: r.ByUser, Agent: r.Agent, Schedule: r.Schedule, Note: r.Note, Check: r.IsCheck, State: Running,
		Started: time.UnixMilli(r.Started), Hosts: r.Hosts, Steps: r.Steps, Files: r.Files, Secrets: r.Secrets, Summary: r.Summary, Approval: r.Approval, ApprovedBy: r.ApprovedBy}
	switch {
	case r.Note != "":
		out.State = Missed
	case r.Ended != nil:
		out.State = Ended
	case time.Since(time.UnixMilli(r.Alive)) > dead:
		out.State = Lost
	}
	return out
}

// StartRun also forgets the oldest runs, and leaves the last keep.
func (s *Store) StartRun(ctx context.Context, x Run, keep int) (int64, error) {
	return addRun(ctx, s.db, startOf(x), keep)
}

func startOf(x Run) *runRow {
	at := now()
	return &runRow{ByUser: x.By, Agent: x.Agent, Schedule: x.Schedule, Task: x.Task, IsCheck: x.Check, Started: at, Alive: at, Hosts: x.Hosts, Steps: x.Steps, Files: x.Files, Secrets: x.Secrets, Approval: x.Approval, ApprovedBy: x.ApprovedBy}
}

// MissRun writes down a time when a schedule did not run, and why.
func (s *Store) MissRun(ctx context.Context, x Schedule, note string, keep int) error {
	at, hosts := x.Next.UnixMilli(), x.Hosts
	if hosts == nil {
		hosts = []string{}
	}
	_, err := addRun(ctx, s.db, &runRow{Schedule: x.Name, Note: note, Task: x.Task, Started: at, Alive: at, Ended: &at, Hosts: hosts}, keep)
	return err
}

func addRun(ctx context.Context, db bun.IDB, r *runRow, keep int) (int64, error) {
	if r.Files == nil {
		r.Files = []project.Used{}
	}
	if r.Secrets == nil {
		r.Secrets = []string{}
	}
	if _, err := db.NewInsert().Model(r).Exec(ctx); err != nil {
		return 0, err
	}
	_, err := db.NewDelete().Model((*runRow)(nil)).Where("id <= ?", r.ID-int64(keep)).Where("ended IS NOT NULL OR alive < ?", lostBefore()).Exec(ctx)
	return r.ID, err
}

// Alive renews a run and says whether somebody asked it to stop.
func (s *Store) Alive(ctx context.Context, id int64) (cancel bool, err error) {
	_, err = s.db.NewUpdate().Model((*runRow)(nil)).Set("alive = ?", now()).Where("id = ?", id).Returning("cancel").Exec(ctx, &cancel)
	return cancel, err
}

func (s *Store) CancelRun(ctx context.Context, id int64) error {
	return one(s.db.NewUpdate().Model((*runRow)(nil)).Set("cancel = 1").Where("id = ?", id).Exec(ctx))
}

func (s *Store) EndRun(ctx context.Context, id int64, sum *core.Summary) error {
	at := now()
	_, err := s.db.NewUpdate().Model(&runRow{ID: id, Ended: &at, Summary: sum}).Column("ended", "summary").WherePK().Exec(ctx)
	return err
}

// SetRunFiles is for what a run only read after it began.
func (s *Store) SetRunFiles(ctx context.Context, id int64, all []project.Used) error {
	return one(s.db.NewUpdate().Model(&runRow{ID: id, Files: all}).Column("files").WherePK().Exec(ctx))
}

// SetRunSecrets is when a run ends: only then all that it used is known.
func (s *Store) SetRunSecrets(ctx context.Context, id int64, names []string) error {
	return one(s.db.NewUpdate().Model(&runRow{ID: id, Secrets: names}).Column("secrets").WherePK().Exec(ctx))
}

// selectRuns also gives what a command was, which only its events have.
func (s *Store) selectRuns(into any) *bun.SelectQuery {
	command := s.db.NewSelect().Model((*eventRow)(nil)).ColumnExpr("json_extract(data, '$.result.name')").
		Where("run = runs.id").Where("json_extract(data, '$.result.name') <> ''").Order("id").Limit(1)
	return s.db.NewSelect().Model(into).ColumnExpr("runs.*").
		ColumnExpr("CASE task WHEN 'exec' THEN coalesce((?), '') ELSE '' END AS command", command)
}

// Which executions. The zero value is all of them.
type Which struct {
	Task   string
	Failed bool // in at least one host, or lost. One that was only stopped did not fail
}

func (s *Store) Runs(ctx context.Context, which Which, limit int) ([]Run, error) {
	var rows []runRow
	q := s.selectRuns(&rows).OrderExpr("runs.id DESC").Limit(int64(limit))
	if which.Task != "" {
		q = q.Where("task = ?", which.Task)
	}
	if which.Failed {
		q = q.Where("(ended IS NULL AND alive < ?) OR EXISTS (SELECT 1 FROM json_each(summary, '$.hosts') WHERE json_extract(value, '$.failed'))", lostBefore())
	}
	if err := q.Scan(ctx); err != nil {
		return nil, err
	}
	out := make([]Run, len(rows))
	for i, r := range rows {
		out[i] = runOf(r)
	}
	return out, nil
}

// lostBefore is when a run that is still there said for the last time that it was alive.
func lostBefore() int64 { return now() - dead.Milliseconds() }

// LastRun is the last time that a task ran and is over, for real: not to check,
// and not a time of a schedule that was missed. It can be lost.
func (s *Store) LastRun(ctx context.Context, task string) (*Run, error) {
	var r runRow
	err := s.selectRuns(&r).Where("task = ?", task).Where("NOT is_check").Where("note = ''").
		Where("ended IS NOT NULL OR alive < ?", lostBefore()).OrderExpr("runs.id DESC").Limit(1).Scan(ctx)
	if err != nil {
		return nil, notFound(err)
	}
	out := runOf(r)
	return &out, nil
}

func (s *Store) Run(ctx context.Context, id int64) (*Run, error) {
	var r runRow
	if err := s.selectRuns(&r).Where("runs.id = ?", id).Scan(ctx); err != nil {
		return nil, fmt.Errorf("the execution %d: %w", id, notFound(err))
	}
	out := runOf(r)
	return &out, nil
}
