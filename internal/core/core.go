// Package core is the one place that runs things on servers. The terminal uses
// it, and the interface and the API will use the same calls.
package core

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/capikit/capiops/internal/helper"
	"github.com/capikit/capiops/internal/project"
	"github.com/capikit/capiops/internal/proto"
	"github.com/capikit/capiops/internal/remote"
	"github.com/capikit/capiops/internal/secret"
	"github.com/sourcegraph/jsonrpc2"
)

const DefaultForks = 50

type Request struct {
	Task   *project.Task
	Hosts  []string // instead of the ones the task names
	Vars   project.Vars
	Check  bool
	Trace  bool // tell what is done behind each step
	Forks  int
	Secret project.Secrets
	// Shown says whether what a secret gave can be seen, as a user or a public key.
	// Nil is that nothing can.
	Shown func(ref string) bool
	// Credential opens the one that a host names in `access`.
	Credential Credentials
	Remote     remote.Options

	// A step that changed something, in a run that stopped before the steps that
	// wait for it, leaves a debt for the next run. Both can be nil.
	Debts   func(host string) ([]string, error)
	OnDebt  func(host string, d proto.Debt)
	OnFacts func(host string, facts map[string]string) // what was read from it; can be nil
	// OnHost is for the step `host`, that changes the hosts of the project.
	OnHost helper.HostKeeper
}

// Event is one thing that happened on one server.
type Event struct {
	Host   string        `json:"host"`
	Result *proto.Result `json:"result,omitempty"` // a step ended
	Error  string        `json:"error,omitempty"`  // the server could not be used, or the connection broke
	// Stopped is that it was told to stop before the end. Error says so too.
	Stopped bool     `json:"stopped,omitempty"`
	Trace   []string `json:"trace,omitempty"` // what was done behind this step
	Way     []string `json:"way,omitempty"`   // how the connection went, in the first event
}

// interrupted is what is told of a host that was stopped before the end.
const interrupted = "interrupted"

// ErrClosed is the cause of the end of a run that nobody asked to stop: capiops
// itself was closed, as when its server starts again. There, it failed.
var ErrClosed = errors.New("capiops was closed before the end")

type HostSummary struct {
	Host    string        `json:"host"`
	OK      int           `json:"ok"`
	Changed int           `json:"changed"`
	Ran     int           `json:"ran"`
	Skipped int           `json:"skipped"`
	Failed  bool          `json:"failed"`
	Stopped bool          `json:"stopped,omitempty"` // told to stop before the end, which is not a failure
	NotRun  bool          `json:"not_run,omitempty"` // a host of an earlier batch did not end well
	Error   string        `json:"error,omitempty"`
	Unmet   bool          `json:"unmet,omitempty"` // it failed before the first step, as when it cannot connect
	Took    time.Duration `json:"took_ns"`
}

type Summary struct {
	Task    string        `json:"task"`
	Check   bool          `json:"check"`
	Started time.Time     `json:"started"`
	Took    time.Duration `json:"took_ns"`
	Hosts   []HostSummary `json:"hosts"`
	Unsaved int           `json:"unsaved,omitempty"` // results that are not in the history, as with a full disk
}

// Unfinished is whether something is left to do there: it failed, it was
// stopped, or it was not its turn yet.
func (h HostSummary) Unfinished() bool { return h.Failed || h.Stopped || h.NotRun }

func (s *Summary) many(is func(HostSummary) bool) int {
	n := 0
	for _, h := range s.Hosts {
		if is(h) {
			n++
		}
	}
	return n
}

// NotRun is how many hosts were left as they were, because another one did not
// end well.
func (s *Summary) NotRun() int { return s.many(func(h HostSummary) bool { return h.NotRun }) }

func (s *Summary) Failed() int { return s.many(func(h HostSummary) bool { return h.Failed }) }

// Stopped is how many hosts were told to stop before the end.
func (s *Summary) Stopped() int { return s.many(func(h HostSummary) bool { return h.Stopped }) }

// Well is whether it got to the end in all the hosts.
func (s *Summary) Well() bool { return s.many(HostSummary.Unfinished) == 0 }

// Job is a task ready to run: every mistake that can be found without the
// servers was already looked for.
type Job struct {
	Task  string
	Check bool
	Hosts []string
	Here  bool // one of them is this computer
	Steps int  // in each server, with the ones inside modules

	// OnBegan is told when a host begins a step, and how many it ended before.
	// It can be nil, and it can be called by many hosts at once.
	OnBegan func(host string, step proto.Began, before int)

	forks   int
	turns   []int // how many hosts in each batch
	hosts   []*project.Host
	plans   []*project.Built
	access  []remote.Options
	hide    *hidden
	onDebt  func(host string, d proto.Debt)
	onFacts func(host string, facts map[string]string)
	onHost  helper.HostKeeper
	dir     string
	trace   bool
	project *project.Project

	mu   sync.Mutex
	once map[string]*shared
}

// shared is a step that is done here only once, for all the hosts.
type shared struct {
	done  chan struct{}
	host  string
	res   proto.Result
	value *string
}

func Prepare(p *project.Project, r Request) (*Job, error) {
	targets := r.Hosts
	if len(targets) == 0 {
		targets = r.Task.Hosts
	}
	if len(targets) == 0 {
		return nil, errors.New("the task does not say on which hosts it runs: use `hosts:` or --on")
	}
	hosts, err := p.Select(targets)
	if err != nil {
		return nil, err
	}
	hide := &hidden{}
	secret, credential := hide.watch(r.Secret, r.Shown), hide.credentials(r.Credential)
	access := make([]remote.Options, len(hosts))
	plans := make([]*project.Built, len(hosts))
	for i, h := range hosts {
		if plans[i], err = p.Build(r.Task, h, r.Vars, secret, r.Check); err != nil {
			return nil, fmt.Errorf("%s, host %s: %w", r.Task.Name, h.Name, err)
		}
		if r.Debts != nil {
			owed, err := r.Debts(h.Name)
			if err != nil {
				return nil, err
			}
			plans[i].Remember(owed)
		}
	}
	forks := r.Forks
	if forks < 1 {
		forks = DefaultForks
	}
	r.Remote.Sudo = r.Remote.Sudo || r.Task.Sudo
	r.Remote.Dir = p.Dir
	hide.add(r.Remote.SudoPassword)
	for i, h := range hosts {
		if access[i], err = Access(h, r.Remote, secret, credential); err != nil {
			return nil, fmt.Errorf("host %s: %w", h.Name, err)
		}
	}

	turns := []int{len(hosts)}
	if !r.Check { // looking breaks nothing, so it is at all of them
		if turns, err = r.Task.Turns(len(hosts)); err != nil {
			return nil, err
		}
	}
	j := &Job{turns: turns, Task: r.Task.Name, Check: r.Check, forks: forks, hosts: hosts, plans: plans, access: access, hide: hide, onDebt: r.OnDebt, onFacts: r.OnFacts, onHost: r.OnHost, dir: p.Dir, trace: r.Trace, project: p, once: map[string]*shared{}}
	for _, h := range hosts {
		j.Hosts = append(j.Hosts, h.Name)
		j.Here = j.Here || h.Here
	}
	for _, b := range plans { // the lists of `for` can be different
		j.Steps = max(j.Steps, count(b.Plan.Steps))
	}
	return j, nil
}

// brief cuts a long command, but not its end, which has the result. It comes
// after the secrets are hidden: half of a secret would not be found.
func brief(text string) string {
	const start, end = 4000, 200
	if len(text) <= start+end {
		return text
	}
	return strings.ToValidUTF8(text[:start], "") + " … " + strings.ToValidUTF8(text[len(text)-end:], "")
}

// doing is what a module says of itself, in one short line. As brief, it comes
// after the secrets are hidden.
func doing(text string, percent *int) string {
	text, _, _ = strings.Cut(text, "\n")
	if r := []rune(text); len(r) > 200 {
		text = string(r[:200])
	}
	if percent != nil {
		text = fmt.Sprintf("%s %d%%", text, min(max(*percent, 0), 100))
	}
	return strings.TrimSpace(text)
}

// Files are the tasks and the modules that it is made of. A step that waits for
// a value of the host can still add one during the run.
func (j *Job) Files() []project.Used { return j.project.Used() }

// Exactly is all that decides what it does, for somebody to approve it.
func (j *Job) Exactly() []project.Used { return j.project.Exactly(j.hosts) }

// Pin makes it fail, instead of using a file that changed after now.
func (j *Job) Pin() { j.project.Pin() }

// Traced says whether the events have what is done behind the steps.
func (j *Job) Traced() bool { return j.trace }

func count(steps []proto.Step) int {
	n := 0
	for _, s := range steps {
		if s.Group != nil {
			n += count(s.Group)
		} else {
			n++
		}
	}
	return n
}

// Run works on all the servers at the same time. on is never called by two
// servers at once.
func (j *Job) Run(ctx context.Context, on func(Event)) *Summary {
	sum := &Summary{Task: j.Task, Check: j.Check, Started: time.Now(), Hosts: make([]HostSummary, len(j.hosts))}
	var (
		wg   sync.WaitGroup
		mu   sync.Mutex
		slot = make(chan struct{}, j.forks)
	)
	hide := j.hide
	one := func(i int, h *project.Host) {
		wg.Go(func() {
			slot <- struct{}{}
			defer func() { <-slot }()
			hs := &sum.Hosts[i]
			hs.Host = h.Name
			start := time.Now()
			ended, cut := 0, false
			var behind []string // the connection, until there is a result to go with
			access := j.access[i]
			if j.trace {
				j.plans[i].Plan.Trace = true
				access.Trace = func(format string, args ...any) { behind = append(behind, hide.in(fmt.Sprintf(format, args...))) }
			}
			err := runHost(ctx, h, j.plans[i], access, func(res *proto.Result) {
				told := res.Trace
				for i := range told {
					told[i] = brief(hide.in(told[i]))
				}
				way := behind
				res.Trace, behind = nil, nil
				res.Name, res.Detail, res.Output = hide.in(res.Name), hide.in(res.Detail), hide.in(res.Output)
				// What fails after the order to stop fails because of it.
				if res.Status == proto.Failed && ctx.Err() != nil {
					cut = true
				} else {
					hs.count(res)
				}
				ended++
				mu.Lock()
				defer mu.Unlock()
				on(Event{Host: h.Name, Result: res, Trace: told, Way: way})
			}, func(step proto.Began) {
				if j.OnBegan != nil {
					step.Name = brief(hide.in(step.Name))
					step.Doing, step.Percent = doing(hide.in(step.Doing), step.Percent), nil
					j.OnBegan(h.Name, step, ended)
				}
			}, func(d proto.Debt) {
				if j.onDebt != nil {
					j.onDebt(h.Name, d)
				}
			}, func(facts map[string]string) {
				if j.onFacts != nil {
					j.onFacts(h.Name, facts)
				}
			}, func(ask proto.HereRequest) (proto.Result, *string) {
				res, value := j.here(ctx, h.Name, j.plans[i], ask)
				res.More = ask.After > 0 && (ask.Bad || res.Status == proto.Failed)
				return res, value
			})
			hs.Took = time.Since(start)
			if ctx.Err() != nil && (err != nil || cut) {
				asked, why := true, interrupted
				if errors.Is(context.Cause(ctx), ErrClosed) {
					asked, why = false, ErrClosed.Error()
				}
				if !hs.Failed { // before the order
					hs.Stopped, hs.Failed, hs.Error = asked, !asked, why
				}
				mu.Lock()
				defer mu.Unlock()
				on(Event{Host: h.Name, Error: why, Stopped: asked, Way: behind})
				return
			}
			if err != nil {
				hs.Failed, hs.Unmet, hs.Error = true, ended == 0, hide.in(err.Error())
				mu.Lock()
				defer mu.Unlock()
				on(Event{Host: h.Name, Error: hs.Error, Way: behind})
			}
		})
	}
	next := 0
	for _, n := range j.turns {
		stop := sum.Failed()+sum.Stopped() > 0
		for i := next; i < next+n; i++ {
			if stop {
				sum.Hosts[i] = HostSummary{Host: j.hosts[i].Name, NotRun: true}
				continue
			}
			one(i, j.hosts[i])
		}
		wg.Wait()
		next += n
	}
	sum.Took = time.Since(sum.Started)
	return sum
}

// Credential is what `access` names: an SSH key, or a password, with its user.
type Credential struct {
	User     string
	Password string
	Key      *secret.Key
	// Revision is another after what is secret in it was replaced.
	Revision string
	// Hide are the texts that are never shown.
	Hide []string
}

// Credentials opens one by its name.
type Credentials func(name string) (Credential, error)

// Access is how to get into one host: what the run asks, with the passwords or
// the credential of the host open.
func Access(h *project.Host, o remote.Options, secret project.Secrets, credential Credentials) (remote.Options, error) {
	get := func(ref project.SecretRef, into *string) error {
		if ref == "" || *into != "" {
			return nil
		}
		v, err := secret.Get(string(ref))
		*into = v
		return err
	}
	if h.Here { // the passwords of the hosts are not of this computer
		return o, nil
	}
	if o.Sudo {
		if err := get(h.SudoPassword, &o.SudoPassword); err != nil {
			return o, err
		}
	}
	if h.Credential != "" {
		if credential == nil {
			return o, errors.New("the vault cannot be used here")
		}
		c, err := credential(string(h.Credential))
		if err != nil {
			return o, err
		}
		o.User, o.Key, o.Revision, o.Only = c.User, c.Key, c.Revision, true
		o.Password = c.Password
		return o, nil
	}
	return o, errors.Join(get(h.Access.Password, &o.Password), get(h.KeyPassword, &o.KeyPassword))
}

func (h *HostSummary) count(r *proto.Result) {
	switch r.Status {
	case proto.OK:
		h.OK++
	case proto.Changed:
		h.Changed++
	case proto.Ran, proto.Unknown:
		h.Ran++
	case proto.Skipped:
		h.Skipped++
	case proto.Failed:
		if !h.Failed { // the first one is the reason
			h.Failed, h.Error = true, r.Name+": "+r.Detail
		}
	}
}

func runHost(ctx context.Context, h *project.Host, b *project.Built, o remote.Options, on func(*proto.Result), onBegan func(proto.Began), onDebt func(proto.Debt), onFacts func(map[string]string), here func(proto.HereRequest) (proto.Result, *string)) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	c, err := remote.Open(ctx, h, o)
	if err != nil {
		return err
	}
	// Once it is over, nothing else may be reported.
	var (
		mu   sync.Mutex
		over bool
	)
	answer := jsonrpc2.HandlerWithError(func(_ context.Context, _ *jsonrpc2.Conn, r *jsonrpc2.Request) (any, error) {
		if r.Params == nil {
			return nil, &jsonrpc2.Error{Code: jsonrpc2.CodeInvalidRequest, Message: "no parameters"}
		}
		switch r.Method {
		case proto.MethodResult:
			var res proto.Result
			if err := json.Unmarshal(*r.Params, &res); err != nil {
				return nil, err
			}
			mu.Lock()
			defer mu.Unlock()
			if !over {
				on(&res)
			}
			return nil, nil
		case proto.MethodBegan:
			var step proto.Began
			if err := json.Unmarshal(*r.Params, &step); err != nil {
				return nil, err
			}
			onBegan(step)
			return nil, nil
		case proto.MethodDebt:
			var d proto.Debt
			if err := json.Unmarshal(*r.Params, &d); err != nil {
				return nil, err
			}
			onDebt(d)
			return nil, nil
		case proto.MethodFacts:
			var facts map[string]string
			if err := json.Unmarshal(*r.Params, &facts); err != nil {
				return nil, err
			}
			onFacts(facts)
			return nil, nil
		case proto.MethodHere:
			var ask proto.HereRequest
			if err := json.Unmarshal(*r.Params, &ask); err != nil {
				return nil, err
			}
			stub := b.Stub(ask.ID)
			onBegan(proto.Began{Name: stub.Name, Module: stub.Module})
			res, value := here(ask)
			mu.Lock()
			defer mu.Unlock()
			if !over {
				on(&res)
			}
			// The host gets only what it needs to go on.
			return proto.HereResult{Status: res.Status, Value: value}, nil
		case proto.MethodBuild:
			var want proto.BuildRequest
			if err := json.Unmarshal(*r.Params, &want); err != nil {
				return nil, err
			}
			st, err := b.Late(want.ID, want.Saved)
			return st, err
		case proto.MethodFile:
			var want proto.FileRequest
			if err := json.Unmarshal(*r.Params, &want); err != nil {
				return nil, err
			}
			// Only what this plan uses: a server cannot ask for anything else.
			file, ok := b.Files[want.SHA256]
			if !ok {
				return nil, &jsonrpc2.Error{Code: jsonrpc2.CodeInvalidParams, Message: "that file is not part of this plan"}
			}
			piece, err := file.Piece(want.From)
			if err != nil {
				return nil, err
			}
			return piece, nil
		}
		return nil, &jsonrpc2.Error{Code: jsonrpc2.CodeMethodNotFound, Message: "unknown " + r.Method}
	})
	rpc := jsonrpc2.NewConn(ctx, jsonrpc2.NewPlainObjectStream(stream{c, c.WriteCloser}), answer,
		jsonrpc2.SetLogger(log.New(io.Discard, "", 0)))
	done := make(chan struct{})
	go sayAlive(ctx, rpc, done)
	err = rpc.Call(ctx, proto.MethodRun, b.Plan, &struct{}{})
	close(done)
	mu.Lock()
	over = true
	mu.Unlock()
	_ = rpc.Close()
	if err == nil {
		return c.Wait()
	}
	_ = c.Close()
	if said := c.Stderr(); said != "" {
		return fmt.Errorf("the connection dropped: %s", said)
	}
	return errors.New("the connection dropped")
}

// sayAlive tells the host, until the end, that somebody is here.
func sayAlive(ctx context.Context, rpc *jsonrpc2.Conn, done <-chan struct{}) {
	tick := time.NewTicker(proto.Alive)
	defer tick.Stop()
	for {
		if rpc.Notify(ctx, proto.MethodAlive, struct{}{}) != nil {
			return
		}
		select {
		case <-done:
			return
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}

type stream struct {
	io.Reader
	io.WriteCloser
}
