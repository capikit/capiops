package store

import (
	"context"
	"errors"
	"time"

	"github.com/uptrace/bun"
)

type scheduleRow struct {
	bun.BaseModel `bun:"table:schedules,alias:schedules"`
	ID            int64             `bun:",pk,autoincrement"`
	Name          string            `bun:",notnull"`
	Task          string            `bun:",notnull"`
	Hosts         []string          `bun:",notnull,type:text"`
	Vars          map[string]string `bun:",notnull,type:text"`
	Times         string            `bun:",notnull"`
	Paused        bool              `bun:",notnull"`
	Next          int64             `bun:",notnull"`
	Approval      int64             `bun:",notnull"`
}

// ErrScheduleTaken is for the name of one that exists.
var ErrScheduleTaken = errors.New("there is already a schedule with this name")

// Schedule runs a task by itself.
type Schedule struct {
	Name   string            `json:"name"`
	Task   string            `json:"task"`
	Hosts  []string          `json:"hosts,omitempty"`
	Vars   map[string]string `json:"vars,omitempty"`
	When   string            `json:"when"`
	Paused bool              `json:"paused"`
	// Next is the next time, if it is not paused.
	Next *time.Time `json:"next,omitempty"`
	// Last is the last execution, or the time that was missed.
	Last *Run `json:"last,omitempty"`
	// Approval is the last request to let it run on protected hosts, if there
	// was one.
	Approval *Approval `json:"approval,omitempty"`
}

func scheduleOf(r scheduleRow) Schedule {
	s := Schedule{Name: r.Name, Task: r.Task, Hosts: r.Hosts, Vars: r.Vars, When: r.Times, Paused: r.Paused}
	if !r.Paused {
		next := time.UnixMilli(r.Next)
		s.Next = &next
	}
	if r.Approval != 0 {
		s.Approval = &Approval{ID: r.Approval}
	}
	return s
}

func rowOfSchedule(s Schedule) *scheduleRow {
	r := &scheduleRow{Name: s.Name, Task: s.Task, Hosts: s.Hosts, Vars: s.Vars, Times: s.When, Paused: s.Paused}
	if r.Hosts == nil {
		r.Hosts = []string{}
	}
	if r.Vars == nil {
		r.Vars = map[string]string{}
	}
	if s.Next != nil {
		r.Next = s.Next.UnixMilli()
	}
	if s.Approval != nil {
		r.Approval = s.Approval.ID
	}
	return r
}

func (s *Store) AddSchedule(ctx context.Context, x Schedule) error {
	res, err := s.db.NewInsert().Model(rowOfSchedule(x)).On("CONFLICT (name) DO NOTHING").Returning("NULL").Exec(ctx)
	if err := one(res, err); errors.Is(err, ErrNotFound) {
		return ErrScheduleTaken
	} else {
		return err
	}
}

func (s *Store) EditSchedule(ctx context.Context, x Schedule) error {
	return one(s.db.NewUpdate().Model(rowOfSchedule(x)).ExcludeColumn("id", "name").Where("name = ?", x.Name).Exec(ctx))
}

func (s *Store) DeleteSchedule(ctx context.Context, name string) error {
	return one(s.db.NewDelete().Model((*scheduleRow)(nil)).Where("name = ?", name).Exec(ctx))
}

func (s *Store) Schedules(ctx context.Context) (_ []Schedule, err error) {
	var rows []scheduleRow
	if err := s.db.NewSelect().Model(&rows).OrderExpr("name").Scan(ctx); err != nil {
		return nil, err
	}
	out := make([]Schedule, len(rows))
	for i, r := range rows {
		out[i] = scheduleOf(r)
		var last []runRow
		if err := s.selectRuns(&last).Where("runs.schedule = ?", r.Name).OrderExpr("runs.id DESC").Limit(1).Scan(ctx); err != nil {
			return nil, err
		}
		if len(last) > 0 {
			run := runOf(last[0])
			out[i].Last = &run
		}
		if r.Approval != 0 {
			if out[i].Approval, err = s.Approval(ctx, r.Approval); err != nil && !errors.Is(err, ErrNotFound) {
				return nil, err
			}
		}
	}
	return out, nil
}

// Due are the ones whose time has come.
func (s *Store) Due(ctx context.Context, at time.Time) ([]Schedule, error) {
	var rows []scheduleRow
	if err := s.db.NewSelect().Model(&rows).Where("NOT paused").Where("next <= ?", at.UnixMilli()).OrderExpr("next, name").Scan(ctx); err != nil {
		return nil, err
	}
	out := make([]Schedule, len(rows))
	for i, r := range rows {
		out[i] = scheduleOf(r)
	}
	return out, nil
}

// Take gives one its next time, and says whether nobody did it before: two
// programs that see the same time do not both run it.
func (s *Store) Take(ctx context.Context, x Schedule, next time.Time) (bool, error) {
	err := one(s.db.NewUpdate().Model((*scheduleRow)(nil)).Set("next = ?", next.UnixMilli()).
		Where("name = ?", x.Name).Where("next = ?", x.Next.UnixMilli()).Where("NOT paused").Exec(ctx))
	if errors.Is(err, ErrNotFound) {
		return false, nil
	}
	return err == nil, err
}

// Busy says whether what a schedule started still runs.
func (s *Store) Busy(ctx context.Context, schedule string) (bool, error) {
	return s.db.NewSelect().Model((*runRow)(nil)).Where("schedule = ?", schedule).Where("ended IS NULL").
		Where("alive > ?", now()-dead.Milliseconds()).Exists(ctx)
}
