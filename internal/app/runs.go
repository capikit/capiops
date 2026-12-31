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
	Failed       bool              `json:"failed,omitempty"` // only where the task did not get to the end the last time
	Vars         map[string]string `json:"vars,omitempty"`
	Check        bool              `json:"check,omitempty"`
	Trace        bool              `json:"trace,omitempty"` // tell what is done behind each step
	Sudo         bool              `json:"sudo,omitempty"`
	SudoPassword string            `json:"sudo_password,omitempty"`
	Forks        int               `json:"forks,omitempty"`
	SSHConfig    string            `json:"ssh_config,omitempty"`
	Agent        bool              `json:"agent,omitempty"`  // an AI agent asks, for the history to say so
	Reason       string            `json:"reason,omitempty"` // for who approves it, on a protected host
	By           Caller            `json:"-"`                // the API says it, and never the request
	schedule     string            // that started it
	when         string            // of the schedule
	blind        bool              // runs no program of the project, as for an agent
}

// Planned is a run that is ready.
type Planned struct {
	*core.Job
	// Waits are the protected hosts that it reaches. With one, another person
	// has to approve it, if it is not a --check.
	Waits []string
	marks []project.Used // what an approval is about
	used  *opened        // the secrets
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

	at    time.Time // the last thing that was told of it
	since time.Time
}

// ErrNothing is for a task that got to the end everywhere the last time.
var ErrNothing = errors.New("nothing to repeat")

// lastFailed are the hosts where a task did not get to the end the last time: it
// failed or was stopped there, or it did not reach them because of that. It never gives an empty list without an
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
		if !h.Unfinished() {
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
func (a *App) Plan(ctx context.Context, r RunRequest) (*Planned, error) {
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
	waits, err := a.waitsFor(ctx, p, t, r)
	if err != nil {
		return nil, err
	}
	// An agent that writes a task could run anything by saying that it only looks.
	p.Blind = len(waits) > 0 && !p.Confined && (r.Agent || r.blind || askerOf(ctx).Agent)
	with, err := a.sshOptions()
	if err != nil {
		return nil, err
	}
	with.SSHConfig = cmp.Or(r.SSHConfig, with.SSHConfig)
	with.Sudo, with.SudoPassword = r.Sudo || r.SudoPassword != "", r.SudoPassword
	keep := context.WithoutCancel(ctx) // a step can need a secret much later
	used := &opened{}
	job, err := core.Prepare(p, core.Request{
		Debts: func(host string) ([]string, error) { return a.Store.Debts(ctx, t.Name, host) },
		OnDebt: func(host string, d proto.Debt) {
			complain(a.Store.SetDebt(keep, t.Name, host, d.Name, d.Owed))
		},
		OnFacts: func(host string, facts map[string]string) { complain(a.Store.SetFacts(keep, host, facts)) },
		OnHost: func(_ context.Context, h proto.Host, check bool) (bool, string, error) {
			by := askerOf(ctx)
			by.Agent = by.Agent || r.Agent
			return a.keepHost(Asking(keep, by), h, check)
		},
		Task: t, Hosts: r.Hosts, Vars: r.Vars, Check: r.Check, Trace: r.Trace,
		Forks:  cmp.Or(r.Forks, conf.GetInt(config.Forks)),
		Secret: a.secret(keep, used), Shown: a.shown(keep), Credential: a.credential(keep, used),
		Remote: with,
	})
	if err != nil {
		return nil, Invalid(err)
	}
	if job.Here {
		if err := a.home.runsHere(ctx); err != nil {
			return nil, err
		}
	}
	out := &Planned{Job: job, Waits: waits, used: used}
	out.marks = a.marks(r, with.SSHConfig, out)
	return out, nil
}

// waitsFor are the protected hosts that a request reaches.
func (a *App) waitsFor(ctx context.Context, p *project.Project, t *project.Task, r RunRequest) ([]string, error) {
	g, err := a.guardOf(ctx, p)
	if err != nil || !g.all && len(g.hosts) == 0 {
		return nil, err
	}
	targets := r.Hosts
	if len(targets) == 0 {
		targets = t.Hosts
	}
	if len(targets) == 0 {
		return nil, nil // Prepare says what is missing
	}
	hosts, err := p.Select(targets)
	if err != nil {
		return nil, Invalid(err)
	}
	return g.of(hosts), nil
}

// Start begins a run and returns its number. It goes on after this returns. On
// a protected host, it is a WaitsError instead.
func (a *App) Start(ctx context.Context, r RunRequest) (int64, error) {
	job, err := a.Plan(ctx, r)
	if err != nil {
		return 0, err
	}
	if len(job.Waits) > 0 && !r.Check {
		return 0, a.ask(ctx, r, job)
	}
	return a.begin(ctx, job, store.Run{By: r.By.Name, Agent: r.Agent}, r)
}

// begin runs what was planned. When who has to approve it did, x says so.
func (a *App) begin(ctx context.Context, job *Planned, x store.Run, r RunRequest) (int64, error) {
	sealed, err := a.canSeal(ctx)
	if err != nil {
		return 0, err
	}
	conf, err := config.Load(config.Project, a.Dir)
	if err != nil {
		return 0, Invalid(err)
	}
	made := job.Files()
	x.Schedule, x.Task, x.Check, x.Hosts, x.Steps, x.Files = r.schedule, job.Task, job.Check, job.Hosts, job.Steps, made
	x.Secrets = job.used.all()
	var id int64
	if keep := conf.GetInt(config.KeepRuns); x.Approval != 0 && x.Schedule == "" {
		id, err = a.Store.StartApproved(ctx, x.Approval, x, keep)
	} else {
		id, err = a.Store.StartRun(ctx, x, keep)
	}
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

func (a *App) run(id int64, job *Planned, made int, sealed bool) {
	ctx, cancel := context.WithCancel(a.ctx)
	defer cancel()
	a.mu.Lock()
	a.stops[id] = cancel
	a.mu.Unlock()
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
		b := Began{Host: host, Began: step, Before: before, at: time.Now()}
		b.since = b.at
		if was, ok := a.began[id][host]; ok && step.Doing != "" && was.Before == before {
			b.since = was.since // it is the same step
		}
		a.began[id][host] = b
	}
	defer func() {
		a.mu.Lock()
		defer a.mu.Unlock()
		delete(a.began, id)
	}()
	var mine []int64
	unsaved := 0
	sum := job.Run(ctx, func(e core.Event) {
		event, err := a.save(keep, id, e, sealed)
		if err != nil {
			complain(err)
			unsaved++
			return
		}
		mine = append(mine, event)
	})
	sum.Unsaved = unsaved
	a.mu.Lock()
	delete(a.stops, id)
	a.mu.Unlock()
	for _, h := range sum.Hosts {
		if !h.Unfinished() && !job.Check {
			complain(a.Store.ClearDebts(keep, job.Task, h.Host))
		}
	}
	secrets := job.used.all()
	complain(a.Store.UseSecrets(keep, secrets))
	a.end(func() error {
		if len(secrets) > 0 {
			if err := a.Store.SetRunSecrets(keep, id, secrets); err != nil {
				return err
			}
		}
		if now := job.Files(); len(now) != made {
			if err := a.Store.SetRunFiles(keep, id, now); err != nil {
				return err
			}
		}
		return a.Store.EndRun(keep, id, sum)
	})
	a.news.Add(1)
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
	a.news.Add(1)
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
// that runs it: the run can belong to another. still is asked all the time, and
// before each event: with an error, nothing more comes.
func (a *App) Follow(ctx context.Context, id, after int64, on func(Event) error, began func(Began) error, still func() error) (*store.Run, error) {
	told := map[string]time.Time{}
	const often = 50 * time.Millisecond
	tick := time.NewTicker(often)
	defer tick.Stop()
	var (
		seen int64
		read time.Time // the last time in the database
		wait time.Duration
	)
	for {
		if err := still(); err != nil {
			return nil, err
		}
		// What this program saves is known at once. For a run of another one, the
		// database is read less and less while there is nothing new.
		news, idle := a.news.Load(), time.Since(read)
		if idle < wait && (news == seen || idle < often) {
			if err := a.tellBegan(id, told, began); err != nil {
				return nil, err
			}
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-tick.C:
			}
			continue
		}
		seen, read = news, time.Now()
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
			if err := still(); err != nil {
				return nil, err
			}
			if err := on(e); err != nil {
				return nil, err
			}
			after = e.ID
		}
		if len(events) > 0 {
			wait = 0
			continue
		}
		if run.State != store.Running {
			return run, nil
		}
		wait = min(max(2*wait, often), time.Second)
	}
}

// tellBegan tells the steps that began since the last time.
func (a *App) tellBegan(id int64, told map[string]time.Time, began func(Began) error) error {
	for _, b := range a.at(id) {
		if told[b.Host].Equal(b.at) {
			continue
		}
		told[b.Host] = b.at
		b.For = time.Since(b.since)
		if err := began(b); err != nil {
			return err
		}
	}
	return nil
}

func (a *App) at(run int64) []Began {
	a.mu.Lock()
	defer a.mu.Unlock()
	return slices.Collect(maps.Values(a.began[run]))
}
