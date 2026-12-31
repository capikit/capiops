package helper

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/capikit/capiops/internal/proto"
)

// A package manager is not stopped by the end of the connection, and it is by the
// time that somebody wrote.
func TestTimeLimitOfPackage(t *testing.T) {
	for name, limit := range map[string]*proto.Limit{"without": nil, "with": {Text: "1s", Time: time.Second}} {
		t.Run(name, func(t *testing.T) {
			bin := t.TempDir()
			put := func(name, text string) {
				if err := os.WriteFile(filepath.Join(bin, name), []byte("#!/bin/sh\n"+text), 0o755); err != nil {
					t.Fatal(err)
				}
			}
			put("dpkg-query", "exit 1\n")
			put("apt-get", "sleep 3\ntouch "+bin+"/ended\n")
			t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
			line, cut := context.WithCancel(t.Context())
			s := &session{line: line}
			s.within()
			st := proto.Step{ID: 1, Module: "package", Package: &proto.Package{Names: []string{"x"}, State: "installed"}}
			if limit != nil {
				defer s.begin(st, *limit)()
			}
			time.AfterFunc(300*time.Millisecond, cut)
			status, detail, _ := s.step(st)
			_, err := os.Stat(bin + "/ended")
			if ended := err == nil; ended != (limit == nil) {
				t.Errorf("it got to the end: %v (%s %s)", ended, status, detail)
			}
			if holding.Load() != 0 {
				t.Error("the helper would stay for ever")
			}
		})
	}
}

// It is the first of the limits that counts, and each one is told by its name.
func TestLimitInside(t *testing.T) {
	s := &session{line: t.Context()}
	s.within()
	outer, inner := proto.Step{ID: 1, Name: "all"}, proto.Step{ID: 2, Name: "one"}
	defer s.begin(outer, proto.Limit{Text: "50ms", Time: 50 * time.Millisecond})()
	end := s.begin(inner, proto.Limit{Text: "1h", Time: time.Hour})
	if left := s.timeLeft(inner); left.Time > 50*time.Millisecond || left.Of != `the step "all"` {
		t.Errorf("%+v", left)
	}
	status, detail, _ := s.step(proto.Step{ID: 2, Run: &proto.Run{Script: "sleep 9"}})
	status, detail = s.inTime(inner, status, detail)
	if status != proto.Failed || !strings.Contains(detail, `50ms, the time_limit of the step "all"`) {
		t.Errorf("%s: %s", status, detail)
	}
	end()
	if s.passed() == nil {
		t.Error("the one around ended too")
	}
	if s.renew(); s.passed() != nil {
		t.Error("it has the time once more")
	}
	time.Sleep(60 * time.Millisecond)
	if s.renew(); s.passed() == nil {
		t.Error("only once")
	}
}
