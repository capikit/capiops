package core

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/capikit/capiops/internal/project"
	"github.com/capikit/capiops/internal/proto"
)

// gone says whether the process whose number is in a file does not exist.
func gone(t *testing.T, file string) {
	t.Helper()
	text, err := os.ReadFile(file)
	if err != nil {
		t.Error(err)
		return
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(text)))
	if err != nil || pid < 2 {
		t.Errorf("%s: %q", file, text)
		return
	}
	stat, _ := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat")
	if _, after, _ := strings.Cut(string(stat), ") "); syscall.Kill(pid, 0) == nil && !strings.HasPrefix(after, "Z") {
		_ = syscall.Kill(pid, syscall.SIGKILL)
		t.Errorf("%s: process %d is still there", filepath.Base(file), pid)
	}
}

const ofThis = "it did not end in 1s, the time_limit of this step"

// The child does not listen to the first signal, and the other one is in a
// group of its own, as with sudo and timeout. All of them go away.
func TestTimeLimitStopsAll(t *testing.T) {
	d := t.TempDir()
	start := time.Now()
	got := flow(t, false, "vars: {d: "+d+`}
steps:
  - name: stuck
    run: |
      echo before
      (trap "" TERM; echo $BASHPID > "${{ d }}/deaf"; while :; do sleep 0.1; done) &
      setsid sh -c 'echo $$ > "$0/apart"; exec sleep 300' "${{ d }}" &
      echo $$ > "${{ d }}/first"
      wait
    time_limit: 1s
  - {name: next, run: "touch ${{ d }}/no"}
  - {name: back, always: true, run: id}
`, "failed stuck ("+ofThis+", and was stopped)", "ran back")
	if took := time.Since(start); took > 15*time.Second {
		t.Errorf("it took %s", took)
	}
	if !strings.Contains(got[0].Output, "before") {
		t.Errorf("the output is lost: %q", got[0].Output)
	}
	gone(t, d+"/first")
	gone(t, d+"/deaf")
	gone(t, d+"/apart")
	if _, err := os.Stat(d + "/no"); err == nil {
		t.Error("the next one ran")
	}
}

// One that listens has the time to clean what it did, and still failed.
func TestTimeLimitAsksFirst(t *testing.T) {
	d := t.TempDir()
	flow(t, false, "vars: {d: "+d+`}
steps:
  - name: polite
    run: |
      trap 'echo > "${{ d }}/clean"; exit 0' TERM
      sleep 300 & wait
    time_limit: 1s
`, "failed polite ("+ofThis)
	if _, err := os.Stat(d + "/clean"); err != nil {
		t.Error(err)
	}
}

func TestTimeLimitOfEach(t *testing.T) {
	const stopped = ", and was stopped)"
	for name, x := range map[string]struct {
		task  string
		check bool
		want  []string
	}{
		"enough": {"steps: [{name: a, run: id, time_limit: 1m}, {name: b, run: id}]", false, []string{"ran a", "ran b"}},
		"if":     {"steps: [{name: a, run: id, if: sleep 300, time_limit: 1s}]", false, []string{"failed a (" + ofThis + stopped}},
		"wait":   {"steps: [{name: a, wait: {path: /no/such, timeout: 300}, time_limit: 1s}]", false, []string{"failed a (" + ofThis + stopped}},
		"check": {"steps: [{name: a, run: {script: sleep 300, read_only: true}, time_limit: 1s}, {name: b, run: id}]", true,
			[]string{"failed a (" + ofThis + stopped}},
		"here": {"steps: [{name: a, run: sleep 300, here: true, time_limit: 1s}, {name: b, run: id}, {name: c, always: true, run: id}]", false,
			[]string{"failed a (here, " + ofThis + stopped, "ran c"}},
		"here once": {"steps: [{name: a, run: sleep 300, here: once, time_limit: 1s}]", false, []string{"failed a (here, one time only, " + ofThis + stopped}},
		"late": {"steps: [{name: v, run: echo 300, save_as: v}, {name: a, wait: {path: '/no/${{ saved.v }}', timeout: 300}, time_limit: 1s}]", false,
			[]string{"ran v", "failed a (" + ofThis + stopped}},
		// The time is for all the items, and the ones that are left do not run,
		// not even when one that fails does not stop the others.
		"for": {"steps: [{name: a, for: 'n in [0.7, 0.8, 9, 0]', run: 'sleep ${{ n }}', always: true, time_limit: 1s}]", false,
			[]string{"ran a [0.7]", "failed a [0.8] (it did not end in 1s, the time_limit of this step with all its items, and was stopped)"}},
	} {
		t.Run(name, func(t *testing.T) { flow(t, x.check, x.task, x.want...) })
	}
}

// The limit of a task is for all its steps together. The ones with always still
// run, and they have the same time once more, but not again.
func TestTimeLimitOfTask(t *testing.T) {
	const ofIn = "it did not end in 1s, the time_limit of the step \"in\""
	for name, x := range map[string]struct {
		in   string
		want []string
	}{
		"together": {"[{name: a, run: sleep 0.7}, {name: b, run: sleep 0.7}, {name: c, run: id}, {name: back, always: true, run: sleep 0.5}]",
			[]string{"ran in › a", "failed in › b (" + ofIn, "ran in › back", "ran last"}},
		"here": {"[{name: a, here: true, run: sleep 300}]", []string{"failed in › a (here, " + ofIn, "ran last"}},
		"not without end": {"[{name: a, run: sleep 300}, {name: back, always: true, run: sleep 300}, {name: more, always: true, run: id}]",
			[]string{"failed in › a (" + ofIn, "failed in › back (" + ofIn, "failed in › more (it did not run, because there was no time left", "ran last"}},
		"its own is shorter": {"[{name: a, run: sleep 300, time_limit: 1s}]", []string{"failed in › a (it did not end in 1s, the time_limit of ", "ran last"}},
	} {
		t.Run(name, func(t *testing.T) {
			_, got := runWith(t, t.Context(), Request{}, map[string]string{
				"tasks/in.yaml": "steps: " + x.in,
				"tasks/t.yaml":  "hosts: a\nsteps:\n  - {task: in, time_limit: 1s}\n  - {name: no, run: id}\n  - {name: last, always: true, run: id}",
			})
			same(t, got, x.want...)
		})
	}
}

// A program of the project is stopped too.
func TestTimeLimitOfModule(t *testing.T) {
	d := t.TempDir()
	_, got := runWith(t, t.Context(), Request{}, map[string]string{
		"modules/slow/module.yaml": "module: slow\nrun: slow.sh\n",
		"modules/slow/slow.sh":     "#!/bin/sh\ntrap '' TERM\necho $$ > " + d + "/pid\nwhile :; do sleep 0.1; done\n",
		"tasks/t.yaml":             "hosts: a\nsteps:\n  - {name: m, module.slow: {}, time_limit: 1s}",
	})
	same(t, got, "failed m ("+ofThis)
	gone(t, d+"/pid")
}

// A host that waits for the one step of all does not wait longer than its time.
func TestTimeLimitWaitsForOther(t *testing.T) {
	first := &shared{done: make(chan struct{}), host: "other"}
	plan := onceStep(t)
	j := &Job{once: map[string]*shared{plan.Once(1): first}}
	res, _ := j.here(t.Context(), "a", plan, proto.HereRequest{ID: 1})
	if res.Status != proto.Failed || !strings.Contains(res.Detail, ofThis) {
		t.Errorf("%+v", res)
	}
}

func onceStep(t *testing.T) *project.Built {
	t.Helper()
	dir := t.TempDir()
	if err := os.Mkdir(dir+"/tasks", 0o755); err != nil {
		t.Fatal(err)
	}
	write(t, dir+"/"+project.HostsFile, "hosts: {a: }")
	write(t, dir+"/tasks/t.yaml", "- {name: t, hosts: a, steps: [{run: id, here: once, time_limit: 1s}]}")
	p, err := project.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	task, err := p.Task("t")
	if err != nil {
		t.Fatal(err)
	}
	built, err := p.Build(task, p.Hosts["a"], nil, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	return built
}
