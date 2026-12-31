package helper

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/capikit/capiops/internal/proto"
)

// grace is how long a program has to end by itself, after it was asked to.
var grace = 5 * time.Second

// holding is how many works must end before the helper does, also when the
// controller is gone: each of them has its own end.
var holding atomic.Int64

// limit is the time_limit of a step that is running. It is the cause of the end
// of the context of all that the step does. It only measures how long: the clock
// of the host can be wrong, or change in the middle.
type limit struct {
	proto.Limit
	of    proto.Step
	until time.Time
	gone  <-chan struct{} // nobody waits any more
	item  int             // the one of the loop that runs now
	again bool            // the steps with always got their time

	cut   atomic.Bool // a program was stopped because of it
	stays atomic.Bool // and it did not go away
}

func (l *limit) Error() string { return OutOfTime(l.Limit) }

// OutOfTime is what is told of a step that did not end in time.
func OutOfTime(l proto.Limit) string { return late(l) + ", and was stopped" }

func late(l proto.Limit) string {
	return fmt.Sprintf("it did not end in %s, the time_limit of %s", l.Text, l.Of)
}

// said is the same, for one of the steps that the limit is for.
func (l *limit) said(st proto.Step) string {
	about := l.Limit
	about.Of = l.whose(st)
	if l.stays.Load() {
		return late(about) + ". It was told to stop, but some of it is still running"
	}
	return OutOfTime(about)
}

func (l *limit) whose(st proto.Step) string {
	switch {
	case l.Of != "": // the host said it
		return l.Of
	case l.of.ID == st.ID:
		return "this step"
	case l.item == st.ID:
		return "this step with all its items"
	}
	return fmt.Sprintf("the step %q", l.of.Name)
}

// begin starts the time of a step, and what it gives ends it.
func (s *session) begin(st proto.Step, most proto.Limit) (end func()) {
	before := s.limits
	s.limits = append(before[:len(before):len(before)], &limit{Limit: most, of: st, until: time.Now().Add(most.Time), gone: s.line.Done()})
	s.within()
	return func() {
		s.limits = before
		s.within()
	}
}

// within makes the context of what runs now: the first limit to end counts.
func (s *session) within() {
	if s.release != nil {
		s.release()
	}
	s.ctx, s.release = s.line, nil
	if l := s.tightest(); l != nil {
		s.ctx, s.release = context.WithDeadlineCause(s.line, l.until, l)
	}
}

func (s *session) tightest() (first *limit) {
	for _, l := range s.limits {
		if first == nil || l.until.Before(first.until) {
			first = l
		}
	}
	return first
}

// passed is the limit that ended, or nil.
func (s *session) passed() *limit {
	if s.ctx.Err() == nil {
		return nil
	}
	l, _ := context.Cause(s.ctx).(*limit)
	return l
}

// renew gives the time once more, for the steps with always: they put something
// back, so they run also when it was the time that ended, but not without end.
func (s *session) renew() {
	for _, l := range s.limits {
		if !l.again && !time.Now().Before(l.until) {
			l.again, l.until = true, time.Now().Add(l.Time)
		}
	}
	s.within()
}

// inTime corrects the end of a step that was stopped by its limit.
func (s *session) inTime(st proto.Step, status proto.Status, detail string) (proto.Status, string) {
	l := s.passed()
	if l == nil || status != proto.Failed && !l.cut.Load() {
		return status, detail
	}
	detail = l.said(st)
	l.cut.Store(false)
	l.stays.Store(false)
	if s.ahead {
		return proto.Unknown, tooEarly
	}
	return proto.Failed, detail
}

// timeLeft is what the controller has to know to do a step with the same limit.
func (s *session) timeLeft(st proto.Step) *proto.Limit {
	l := s.tightest()
	if l == nil {
		return nil
	}
	return &proto.Limit{Text: l.Text, Time: time.Until(l.until), Of: l.whose(st)}
}

// lasts marks what does not end with the connection.
type lasts struct{}

// lasting is for what must not be left halfway when the connection drops. The
// limit of the step still counts, and the helper stays until then.
func (s *session) lasting() (ctx context.Context, done func()) {
	ctx = context.WithValue(context.WithoutCancel(s.ctx), lasts{}, true)
	l := s.tightest()
	if l == nil {
		return ctx, func() {}
	}
	holding.Add(1)
	ctx, cancel := context.WithDeadlineCause(ctx, l.until, l)
	return ctx, func() { cancel(); holding.Add(-1) }
}

// stopAll ends a program and all that it started. When it is because of the time,
// they are asked first, and killed only after a while.
func stopAll(ctx context.Context, leader int) error {
	l, ok := context.Cause(ctx).(*limit)
	if !ok {
		return syscall.Kill(-leader, syscall.SIGKILL)
	}
	holding.Add(1)
	defer holding.Add(-1)
	l.cut.Store(true)
	all := family{leader: leader, known: map[int]string{}}
	all.signal(syscall.SIGTERM)
	hurry := l.gone
	if ctx.Value(lasts{}) != nil {
		hurry = nil
	}
	const look = 50 * time.Millisecond
	end := time.After(grace)
wait:
	for all.alive() {
		select {
		case <-end:
			break wait
		case <-hurry:
			break wait
		case <-time.After(look):
		}
	}
	for tries := time.Second / look; all.alive(); tries-- {
		if tries == 0 {
			l.stays.Store(true)
			break
		}
		all.signal(syscall.SIGKILL)
		time.Sleep(look)
	}
	return nil
}

// family is a program and what it started. Most of it is in one group, but sudo,
// timeout and setsid make another one.
type family struct {
	leader int
	known  map[int]string // when each one started: a number is used again
}

// look finds who is still there. What ended and nobody asked about does not count.
func (f family) look() (now []int) {
	type process struct {
		parent, group int
		start         string
	}
	all := map[int]process{}
	stats, _ := filepath.Glob("/proc/[0-9]*/stat")
	for _, name := range stats {
		text, err := os.ReadFile(name)
		if err != nil {
			continue
		}
		// The name of the program is between ( ), and can have anything.
		at := strings.LastIndex(string(text), ")")
		v := strings.Fields(string(text)[at+1:])
		if len(v) < 20 || v[0] == "Z" || v[0] == "X" {
			continue
		}
		pid, _ := strconv.Atoi(filepath.Base(filepath.Dir(name)))
		parent, _ := strconv.Atoi(v[1])
		group, _ := strconv.Atoi(v[2])
		all[pid] = process{parent, group, v[19]}
	}
	for more := true; more; {
		more = false
		for pid, p := range all {
			if f.known[pid] == p.start {
				continue
			}
			_, child := f.known[p.parent]
			if _, there := all[p.parent]; p.group == f.leader || child && there && f.known[p.parent] == all[p.parent].start {
				f.known[pid], more = p.start, true
			}
		}
	}
	for pid, start := range f.known {
		if p, ok := all[pid]; ok && p.start == start {
			now = append(now, pid)
		}
	}
	return now
}

func (f family) alive() bool { return len(f.look()) > 0 }

func (f family) signal(sig syscall.Signal) {
	each := f.look()
	_ = syscall.Kill(-f.leader, sig)
	for _, pid := range each {
		if group, err := syscall.Getpgid(pid); err == nil && group != f.leader {
			_ = syscall.Kill(pid, sig)
		}
	}
}

// refused says whether a program did not even start, because the time had ended.
func refused(ctx context.Context, err error) {
	if l, ok := context.Cause(ctx).(*limit); ok && errors.Is(err, context.DeadlineExceeded) {
		l.cut.Store(true)
	}
}
