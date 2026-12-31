package store

import (
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/capikit/capiops/internal/project"
)

func TestApprovals(t *testing.T) {
	s, ctx := at(t, filepath.Join(t.TempDir(), "project.db")), t.Context()
	in := Approval{By: "ana", UserSince: 7, Role: "operator", Agent: true, Task: "site", Hosts: []string{"a", "b"}, Protected: []string{"b"}, Vars: []string{"x"}, Files: []project.Used{{File: "f", Mark: "m"}}}
	add := func(keep int) int64 {
		t.Helper()
		id, err := s.AddApproval(ctx, in, keep)
		if err == nil {
			err = s.SetBox(ctx, id, []byte("closed"))
		}
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	get := func(id int64) *Approval {
		t.Helper()
		x, err := s.Approval(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		return x
	}
	first := add(100)
	if x := get(first); x.State != Waiting || string(x.Box) != "closed" || x.Role != "operator" || x.UserSince != 7 || x.Files[0].Mark != "m" || x.Decided != nil {
		t.Errorf("%+v", x)
	}
	// Whatever fails in it, nothing of it stays.
	if _, err := s.db.Exec("ALTER TABLE runs RENAME TO other"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.StartApproved(ctx, first, Run{Task: "site"}, 100); err == nil || errors.Is(err, ErrDecided) {
		t.Error(err)
	}
	if x := get(first); x.State != Waiting || x.Box == nil {
		t.Errorf("%+v", x)
	}
	if _, err := s.db.Exec("ALTER TABLE other RENAME TO runs"); err != nil {
		t.Fatal(err)
	}
	run, err := s.StartApproved(ctx, first, Run{Task: "site", Hosts: in.Hosts, ApprovedBy: "bia"}, 100)
	if err != nil {
		t.Fatal(err)
	}
	if x := get(first); x.State != Approved || x.Box != nil || x.Run != run || x.Decider() != "bia" {
		t.Errorf("%+v", x)
	}
	if r, err := s.Run(ctx, run); err != nil || r.Approval != first || r.Approver() != "bia" {
		t.Errorf("%+v %v", r, err)
	}
	if _, err := s.StartApproved(ctx, first, Run{Task: "site"}, 100); !errors.Is(err, ErrDecided) {
		t.Error("it ran twice:", err)
	}
	if err := s.Decide(ctx, first, Refused, "", ""); !errors.Is(err, ErrDecided) {
		t.Error(err)
	}

	second := add(100)
	if n, err := s.Waits(ctx); err != nil || n != 1 {
		t.Error(n, err)
	}
	if err := s.Expire(ctx, time.Now().Add(ApprovalTime-time.Minute)); err != nil || get(second).State != Waiting {
		t.Error("too soon", err)
	}
	if err := s.Expire(ctx, time.Now().Add(ApprovalTime+time.Minute)); err != nil {
		t.Fatal(err)
	}
	if x := get(second); x.State != Expired || x.Box != nil || !x.Decided.Equal(x.Until) {
		t.Errorf("%+v", x)
	}

	// The old ones go, and never one that waits.
	waits := add(100)
	last := add(1)
	if _, err := s.Approval(ctx, second); !errors.Is(err, ErrNotFound) {
		t.Error(err)
	}
	if get(waits).State != Waiting || get(last).State != Waiting {
		t.Error("one that waits is gone")
	}
	if err := s.VoidApprovals(ctx, "why"); err != nil || get(last).State != Outdated || get(last).Box != nil || get(last).Note != "why" {
		t.Error(err, get(last))
	}
}
