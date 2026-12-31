package app

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/capikit/capiops/internal/config"
	"github.com/capikit/capiops/internal/core"
	"github.com/capikit/capiops/internal/project"
	"github.com/capikit/capiops/internal/proto"
	"github.com/capikit/capiops/internal/store"
	"go.yaml.in/yaml/v3"
)

// RunRequest asks for a task or for one command.
type RunRequest struct {
	Task         string            `json:"task,omitempty"`
	Command      string            `json:"command,omitempty"`
	Hosts        []string          `json:"hosts,omitempty"`
	Failed       bool              `json:"failed,omitempty"` // only where the task failed the last time
	Vars         map[string]string `json:"vars,omitempty"`
	Check        bool              `json:"check,omitempty"`
	Trace        bool              `json:"trace,omitempty"` // tell what is done behind each step
	Sudo         bool              `json:"sudo,omitempty"`
	SudoPassword string            `json:"sudo_password,omitempty"`
	Forks        int               `json:"forks,omitempty"`
	SSHConfig    string            `json:"ssh_config,omitempty"`
	Agent        bool              `json:"agent,omitempty"` // an AI agent asks, for the history to say so
	By           Caller            `json:"-"`               // the API says it, and never the request
	schedule     string            // that started it
}

// Event is what happened, with its place in the run.
type Event struct {
	ID int64 `json:"id"`
	core.Event
	// NoOutput says that there was an output, and it is not here.
	NoOutput bool `json:"no_output,omitempty"`
	// Sealed says that this output is kept, and shows with the vault open.
	Sealed bool `json:"sealed,omitempty"`
}

// Began is the step that a host is at. It is told to who follows the run, and it
// is not part of what happened.
type Began struct {
	Host string `json:"host"`
	proto.Began
	Before int           `json:"before"` // the steps that it ended before this one
	For    time.Duration `json:"for_ns"` // since it began, as the clocks can differ

	at time.Time
}

// ErrNothing is for a task that did not fail the last time.
var ErrNothing = errors.New("nothing to repeat")

// lastFailed are the hosts where a task failed the last time, and the ones that
// it did not reach because of that. It never gives an empty list without an
// error: that would be all the hosts of the task.
func (a *App) lastFailed(ctx context.Context, p *project.Project, r RunRequest) ([]string, error) {
	switch {
	case r.Task == "":
		return nil, Invalid(errors.New("only a task can be repeated where it failed, and not a command"))
	case len(r.Hosts) > 0:
		return nil, Invalid(errors.New("give the hosts, or ask for the ones that failed, but not both"))
	}
	last, err := a.Store.LastRun(ctx, r.Task)
	if errors.Is(err, store.ErrNotFound) {
		return nil, Invalid(fmt.Errorf("the history has no execution of %s that has ended, so there is nothing to repeat", r.Task))
	}
	if err != nil {
		return nil, err
	}
	if last.Summary == nil {
		return nil, Invalid(fmt.Errorf("execution %d, the last one of %s, stopped without notice, so nobody knows where it failed. Say where to run it with --on", last.ID, r.Task))
	}
	var hosts, gone []string
	for _, h := range last.Summary.Hosts {
		if !h.Failed && !h.NotRun {
			continue
		}
		hosts = append(hosts, h.Host)
		if p.Hosts[h.Host] == nil { // the name can be of a group now
			gone = append(gone, h.Host)
		}
	}
	if len(gone) > 0 {
		return nil, Invalid(fmt.Errorf("execution %d of %s has to be repeated on %s, which is not a host of %s anymore. Say where to run it with --on", last.ID, r.Task, strings.Join(gone, ", "), project.HostsFile))
	}
	if len(hosts) == 0 {
		return nil, fmt.Errorf("%w: execution %d, the last one of %s, ended well on all its hosts", ErrNothing, last.ID, r.Task)
	}
	return hosts, nil
}

// Plan checks a request without connecting to anything.
func (a *App) Plan(ctx context.Context, r RunRequest) (*core.Job, error) {
	p, err := a.Project()
	if err != nil {
		return nil, Invalid(err)
	}
	conf, err := config.Load(config.Project, a.Dir)
	if err != nil {
		return nil, Invalid(err)
	}
	var t *project.Task
	switch {
	case (r.Task == "") == (r.Command == ""):
		return nil, Invalid(errors.New("give a task or a command"))
	case r.Task != "":
		if t, err = p.Task(r.Task); err != nil {
			return nil, Invalid(err)
		}
	default:
		t = &project.Task{Name: "exec", Steps: []project.Step{{
			Module: "run", Line: 1, Args: yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: r.Command},
		}}}
	}
	for k := range r.Vars {
		if err := project.CheckName(k); err != nil {
			return nil, Invalid(err)
		}
	}
	if r.Failed {
		if r.Hosts, err = a.lastFailed(ctx, p, r); err != nil {
			return nil, err
		}
	}
	if err := r.By.may(p, t, r); err != nil {
		return nil, err
	}
	p.Confined = !r.By.Role.Includes(Admin)
	with, err := a.sshOptions()
	if err != nil {
		return nil, err
	}
	with.SSHConfig = cmp.Or(r.SSHConfig, with.SSHConfig)
	with.Sudo, with.SudoPassword = r.Sudo || r.SudoPassword != "", r.SudoPassword
	keep := context.WithoutCancel(ctx) // a step can need a secret much later
	job, err := core.Prepare(p, core.Request{
		Debts: func(host string) ([]string, error) { return a.Store.Debts(ctx, t.Name, host) },
		OnDebt: func(host string, d proto.Debt) {
			complain(a.Store.SetDebt(keep, t.Name, host, d.Name, d.Owed))
		},
		OnFacts: func(host string, facts map[string]string) { complain(a.Store.SetFacts(keep, host, facts)) },
		Task:    t, Hosts: r.Hosts, Vars: r.Vars, Check: r.Check, Trace: r.Trace,
		Forks:  cmp.Or(r.Forks, conf.GetInt(config.Forks)),
		Secret: a.secret(keep),
		Remote: with,
	})
	if err != nil {
		return nil, Invalid(err)
	}
	return job, nil
}

// Start begins a run and returns its number. It goes on after this returns.
func (a *App) Start(ctx context.Context, r RunRequest) (int64, error) {
	job, err := a.Plan(ctx, r)
	if err != nil {
		return 0, err
	}
	sealed, err := a.canSeal(ctx)
	if err != nil {
		return 0, err
	}
	conf, err := config.Load(config.Project, a.Dir)
	if err != nil {
		return 0, Invalid(err)
	}
	made := job.Files()
	id, err := a.Store.StartRun(ctx, store.Run{By: r.By.Name, Agent: r.Agent, Schedule: r.schedule, Task: job.Task, Check: job.Check, Hosts: job.Hosts, Steps: job.Steps, Files: made}, conf.GetInt(config.KeepRuns))
	if err != nil {
		return 0, err
	}
	a.home.going.Add(1)
	a.runs.Go(func() {
		defer a.home.going.Add(-1)
		a.run(id, job, len(made), sealed)
	})
	return id, nil
}

func (a *App) run(id int64, job *core.Job, made int, sealed bool) {
	ctx, cancel := context.WithCancel(a.ctx)
	defer cancel()
	go func() {
		beat := time.NewTicker(store.Beat / 8)
		defer beat.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-beat.C:
				if stop, err := a.Store.Alive(ctx, id); err == nil && stop {
					cancel()
				}
			}
		}
	}()

	// What is saved about a run does not stop with it.
	keep := context.WithoutCancel(ctx)
	job.OnBegan = func(host string, step proto.Began, before int) {
		a.mu.Lock()
		defer a.mu.Unlock()
		if a.began[id] == nil {
			a.began[id] = map[string]Began{}
		}
		a.began[id][host] = Began{Host: host, Began: step, Before: before, at: time.Now()}
	}
	defer func() {
		a.mu.Lock()
		defer a.mu.Unlock()
		delete(a.began, id)
	}()
	var mine []int64
	sum := job.Run(ctx, func(e core.Event) {
		event, err := a.save(keep, id, e, sealed)
		complain(err)
		mine = append(mine, event)
	})
	for _, h := range sum.Hosts {
		if !h.Failed && !h.NotRun && !job.Check {
			complain(a.Store.ClearDebts(keep, job.Task, h.Host))
		}
	}
	a.end(func() error {
		if now := job.Files(); len(now) != made {
			if err := a.Store.SetRunFiles(keep, id, now); err != nil {
				return err
			}
		}
		return a.Store.EndRun(keep, id, sum)
	})
	if !sealed || job.Traced() {
		// Long enough for who is watching to read the end.
		time.AfterFunc(10*time.Minute, func() {
			a.mu.Lock()
			defer a.mu.Unlock()
			for _, e := range mine {
				delete(a.outputs, e)
				delete(a.traces, e)
			}
		})
	}
}

// again is how long until another try to save the end of a run.
var again = 5 * time.Second

// end saves how a run ended. While it cannot, as with a full disk, it goes on
// trying, or a run that ended well would be a lost one in the history.
func (a *App) end(save func() error) {
	err := save()
	complain(err)
	for err != nil && !errors.Is(err, store.ErrNotFound) && a.ctx.Err() == nil {
		select {
		case <-a.ctx.Done():
		case <-time.After(again):
		}
		err = save()
	}
}

func complain(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "warning: could not save the execution:", err)
	}
}

func (a *App) save(ctx context.Context, run int64, e core.Event, sealed bool) (int64, error) {
	var output string
	out := Event{Event: e}
	out.Trace, out.Way = nil, nil
	if e.Result != nil {
		res := *e.Result
		output, res.Output = res.Output, ""
		out.Result, out.NoOutput = &res, output != ""
	}
	data, err := json.Marshal(out)
	if err != nil {
		return 0, err
	}
	var box []byte
	if output != "" && sealed {
		if box, err = a.Vault.Seal(ctx, []byte(output), fmt.Sprintf("output:%d", run)); err != nil {
			return 0, err
		}
	}
	if (output != "" && !sealed) || e.Trace != nil || e.Way != nil {
		// Held while saving: a reader may see the event at once.
		a.mu.Lock()
		defer a.mu.Unlock()
	}
	id, err := a.Store.AddEvent(ctx, run, data, box)
	if err == nil && output != "" && !sealed {
		a.outputs[id] = output
	}
	if err == nil && (e.Trace != nil || e.Way != nil) {
		a.traces[id] = [2][]string{e.Way, e.Trace}
	}
	return id, err
}

// Events returns what happened after an event, up to a number of them.
func (a *App) Events(ctx context.Context, run, after int64) ([]Event, error) {
	rows, err := a.Store.Events(ctx, run, after)
	if err != nil {
		return nil, err
	}
	out := make([]Event, 0, len(rows))
	for _, row := range rows {
		var e Event
		if err := json.Unmarshal(row.Data, &e); err != nil {
			return nil, err
		}
		e.ID = row.ID
		a.mu.Lock()
		e.Way, e.Trace = a.traces[e.ID][0], a.traces[e.ID][1]
		a.mu.Unlock()
		if e.NoOutput {
			if text, ok := a.output(ctx, run, row); ok {
				e.Result.Output, e.NoOutput = text, false
			} else {
				e.Sealed = row.Sealed != nil
			}
		}
		out = append(out, e)
	}
	return out, nil
}

func (a *App) output(ctx context.Context, run int64, row store.Event) (string, bool) {
	if row.Sealed != nil {
		b, err := a.Vault.Unseal(ctx, row.Sealed, fmt.Sprintf("output:%d", run))
		return string(b), err == nil
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	text, ok := a.outputs[row.ID]
	return text, ok
}

// Follow calls on for each event from after on, as they happen, until the run
// ends. began is told the step that each host is at, if this program is the one
// that runs it: the run can belong to another.
func (a *App) Follow(ctx context.Context, id, after int64, on func(Event) error, began func(Began) error) (*store.Run, error) {
	told := map[string]time.Time{}
	tick := time.NewTicker(50 * time.Millisecond)
	defer tick.Stop()
	for {
		// The state first: events saved before the end are then all there.
		run, err := a.Store.Run(ctx, id)
		if err != nil {
			return nil, err
		}
		events, err := a.Events(ctx, id, after)
		if err != nil {
			return nil, err
		}
		for _, e := range events {
			if err := on(e); err != nil {
				return nil, err
			}
			after = e.ID
		}
		if len(events) > 0 {
			continue
		}
		if run.State != store.Running {
			return run, nil
		}
		for _, b := range a.at(id) {
			if told[b.Host].Equal(b.at) {
				continue
			}
			told[b.Host] = b.at
			b.For = time.Since(b.at)
			if err := began(b); err != nil {
				return nil, err
			}
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-tick.C:
		}
	}
}

func (a *App) at(run int64) []Began {
	a.mu.Lock()
	defer a.mu.Unlock()
	return slices.Collect(maps.Values(a.began[run]))
}
