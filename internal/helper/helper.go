// Package helper carries out a plan on the server it runs on.
package helper

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"maps"
	"os"
	"os/exec"
	"regexp"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unicode/utf8"

	"github.com/capikit/capiops/internal/data"
	"github.com/capikit/capiops/internal/proto"
	"github.com/sourcegraph/jsonrpc2"
)

const maxOutput = 256 << 10

type session struct {
	ctx   context.Context // of the step that runs now, which can have a limit
	line  context.Context // of the connection
	conn  *jsonrpc2.Conn
	base  string // a folder where programs can run
	kept  string // the one of the helper that stays, or empty when it does not
	dir   string // where scripts start; empty is where the helper is
	check bool

	marks map[int]mark      // what each step did
	saved map[string]string // by place
	debts map[string]bool   // begun and not settled
	old   map[int]bool      // changed in an earlier run, and not in this one
	ahead bool              // --check already saw something that would change
	trace *trace            // nil when nobody asked
	bad   bool              // a step failed: only the ones with always run
	after int               // how many of those there are after this step
	left  int               // items of the loop whose if said no

	limits  []*limit // of the step that runs now, and of the ones around it
	release func()   // of ctx
}

// mark is what matters for if_changed.
type mark int

const (
	nothing mark = iota
	perhaps      // --check cannot tell
	acted
)

type stream struct {
	io.Reader
	io.WriteCloser
}

// Serve does what it is asked until the input ends, which means that the
// controller is gone: whatever is still running is stopped. When the network is
// cut the input does not end, so a long silence means the same.
func Serve(in io.Reader, out io.WriteCloser, base, kept string) {
	ctx, cancel := context.WithCancel(context.Background())
	life := &life{Reader: in}
	in = life
	var wg sync.WaitGroup
	var busy atomic.Int64
	h := jsonrpc2.HandlerWithError(func(ctx context.Context, c *jsonrpc2.Conn, r *jsonrpc2.Request) (any, error) {
		if r.Method == proto.MethodAlive {
			life.expected.Store(true)
			return nil, nil
		}
		if r.Method != proto.MethodRun || r.Params == nil {
			return nil, &jsonrpc2.Error{Code: jsonrpc2.CodeMethodNotFound, Message: "unknown " + r.Method}
		}
		var plan proto.Plan
		if err := json.Unmarshal(*r.Params, &plan); err != nil {
			return nil, &jsonrpc2.Error{Code: jsonrpc2.CodeInvalidParams, Message: err.Error()}
		}
		s := &session{line: ctx, conn: c, base: base, kept: kept, check: plan.Check,
			marks: map[int]mark{}, saved: map[string]string{}, debts: map[string]bool{}, old: map[int]bool{}}
		if plan.Trace {
			s.trace = &trace{}
			s.line = context.WithValue(ctx, tracing{}, s.trace)
		}
		s.within()
		about := facts()
		for k, v := range about {
			s.saved["host."+k] = v
		}
		if err := c.Notify(ctx, proto.MethodFacts, about); err != nil {
			return nil, err
		}
		_, _, err := s.list(plan.Steps, nil)
		return struct{}{}, err
	})
	quiet := jsonrpc2.SetLogger(log.New(io.Discard, "", 0))
	conn := jsonrpc2.NewConn(ctx, jsonrpc2.NewPlainObjectStream(stream{in, out}), background{h, &wg, &busy}, quiet)
	select {
	case <-conn.DisconnectNotify():
		cancel()
		wg.Wait()
	case <-life.gone(ctx):
		cancel()
		// Not for long: what still wants to tell something waits for the network.
		for end := time.Now().Add(5 * time.Second); busy.Load() > 0 && (holding.Load() > 0 || time.Now().Before(end)); {
			time.Sleep(50 * time.Millisecond)
		}
	}
}

// life is the input, and knows when something came for the last time. All that
// comes counts, because a big file can be in front of the sign of life.
type life struct {
	io.Reader
	expected atomic.Bool // the controller is one that says that it is there
	came     atomic.Int64
}

func (l *life) Read(p []byte) (int, error) {
	n, err := l.Reader.Read(p)
	if n > 0 {
		l.came.Add(1)
	}
	return n, err
}

// silence is how long nothing can come.
var silence = proto.Gone

// gone ends when nothing came for that long. It counts by looking now and then,
// so the time when the host itself was stopped is not taken as a silence.
func (l *life) gone(ctx context.Context) <-chan struct{} {
	out := make(chan struct{})
	go func() {
		const looks = 24
		tick := time.NewTicker(silence / looks)
		defer tick.Stop()
		last, still := int64(0), 0
		for {
			select {
			case <-ctx.Done():
				return
			case <-tick.C:
			}
			if now := l.came.Load(); now != last || !l.expected.Load() {
				last, still = now, 0
				continue
			}
			if still++; still >= looks {
				close(out)
				return
			}
		}
	}()
	return out
}

// background leaves the reader free for the answers that the plan waits for.
type background struct {
	jsonrpc2.Handler
	wg   *sync.WaitGroup
	busy *atomic.Int64
}

func (b background) Handle(ctx context.Context, c *jsonrpc2.Conn, r *jsonrpc2.Request) {
	b.busy.Add(1)
	b.wg.Go(func() {
		defer b.busy.Add(-1)
		b.Handler.Handle(ctx, c, r)
	})
}

// list runs steps in order. After a failure, only the ones with always. The
// error is only for a broken connection. own is the limit of the loop whose
// items these are.
func (s *session) list(steps []proto.Step, own *limit) (did mark, ok bool, err error) {
	ok = true
	over := false // the time ended
	outside := s.after
	defer func() { s.after = outside }()
	for i, st := range steps {
		if (!ok || over) && !st.Always {
			continue
		}
		if own != nil && (own.again || !ok && s.passed() == own) {
			break // the time was for all the items
		}
		s.after = outside
		for _, next := range steps[i+1:] {
			if next.Always {
				s.after++
			}
		}
		if s.line.Err() != nil {
			return did, false, errors.New("connection closed")
		}
		if l := s.passed(); l != nil && ok && !over { // between two steps
			over = true
			res := proto.Result{ID: l.of.ID, Name: l.of.Name, Module: l.of.Module}
			res.Status, res.Detail = s.inTime(l.of, proto.Failed, "")
			if ok = res.Status != proto.Failed; ok {
				did = max(did, perhaps)
			}
			if err := s.tell(res); err != nil {
				return did, false, err
			}
			if !st.Always || own == l {
				continue
			}
		}
		if own != nil {
			own.item = st.ID
		}
		if s.passed() != nil {
			s.renew()
		}
		if l := s.passed(); l != nil {
			res := proto.Result{ID: st.ID, Name: st.Name, Module: st.Module, Status: proto.Failed,
				Detail: fmt.Sprintf("it did not run, because there was no time left: %s is the time_limit of %s", l.Text, l.whose(st))}
			if ok = false; s.tell(res) != nil {
				return did, false, errors.New("connection closed")
			}
			continue
		}
		got, good, err := s.one(st)
		if err != nil {
			return did, false, err
		}
		did = max(did, got)
		if !good {
			ok, s.bad = false, true
		}
		if !ok || over {
			continue // others that wait for the same step may not have run
		}
		for _, name := range st.Settles {
			if err := s.debt(name, false); err != nil {
				return did, false, err
			}
		}
	}
	return did, ok, nil
}

// tell sends the end of a step.
func (s *session) tell(res proto.Result) error {
	res.Trace = s.trace.take()
	s.bad = s.bad || res.Status == proto.Failed
	res.More = s.bad && s.after > 0
	return s.conn.Notify(s.line, proto.MethodResult, res)
}

// debt tells the controller at once, so not even a broken connection loses it.
func (s *session) debt(name string, owed bool) error {
	if s.check || name == "" || s.debts[name] == owed {
		return nil
	}
	s.debts[name] = owed
	return s.conn.Notify(s.line, proto.MethodDebt, proto.Debt{Name: name, Owed: owed})
}

func (s *session) one(st proto.Step) (did mark, ok bool, err error) {
	defer func() {
		s.marks[st.ID] = did
		s.ahead = s.ahead || s.check && did != nothing
		if st.Owed {
			s.old[st.ID] = did != acted
			s.marks[st.ID], s.debts[st.Owes] = acted, true
		}
	}()
	var own *limit
	if st.Limit != nil {
		defer s.begin(st, *st.Limit)()
		own = s.limits[len(s.limits)-1]
	}
	start := time.Now()
	res := proto.Result{ID: st.ID, Name: st.Name, Module: st.Module}
	stop, err := s.gate(st, &res)
	if err != nil {
		return nothing, false, err
	}
	if !stop && st.Here {
		// The controller does it and reports it, also when its time ends: here
		// nobody else counts, or there would be two answers.
		var got proto.HereResult
		if err := s.conn.Call(s.line, proto.MethodHere, proto.HereRequest{ID: st.ID, Saved: s.saved, Ahead: s.ahead, Bad: s.bad, After: s.after, Limit: s.timeLeft(st)}, &got); err != nil {
			return nothing, false, err
		}
		if got.Value != nil && st.Save != "" {
			s.saved[st.Save] = *got.Value
		} else if _, known := s.saved[st.Save]; st.Save != "" && !known && got.Status == proto.Skipped {
			s.saved[st.Save] = ""
		}
		switch got.Status {
		case proto.Changed, proto.Ran:
			return acted, true, s.debt(st.Owes, true)
		case proto.Unknown:
			return perhaps, true, nil
		}
		return nothing, got.Status != proto.Failed, nil
	}
	if !stop && st.Late {
		// The name and what it does only exist now.
		built, err := s.build(st)
		var refused *jsonrpc2.Error
		switch {
		case errors.As(err, &refused):
			res.Status, res.Detail, stop = proto.Failed, refused.Message, true
		case err != nil:
			return nothing, false, err
		case built.Waits != "":
			res.Status, res.Detail = s.wanting(built.Waits)
			stop = true
		default:
			built.Owes, built.IfChanged, built.Save, built.SaveName = st.Owes, st.IfChanged, st.Save, st.SaveName
			st, res.Name = built, built.Name
		}
	}
	if !stop && st.NeedsRoot != "" && os.Geteuid() != 0 {
		res.Status, res.Detail = proto.Failed, "the task "+st.NeedsRoot+" needs root: write `sudo: true` in the task that you run"
		return nothing, false, s.tell(res)
	}
	if !stop && st.Group != nil {
		before := s.left
		s.left = 0
		if len(st.Group) == 0 || !st.Group[0].Item {
			own = nil // it is a task
		}
		did, ok, err := s.list(st.Group, own) // which report by themselves
		left := s.left
		s.left = before
		if left > 0 && err == nil {
			res.Status, res.Detail = proto.Skipped, fmt.Sprintf("%d of %d did not meet the condition", left, len(st.Group))
			err = s.tell(res)
		}
		if err == nil && did == acted {
			err = s.debt(st.Owes, true)
		}
		if err == nil && ok && st.Save != "" && st.Return != nil {
			var bad string
			if bad, err = s.give(st); bad != "" && err == nil {
				res.Status, res.Detail, ok = proto.Failed, bad, false
				err = s.tell(res)
			}
		}
		return did, ok, err
	}
	switch {
	case stop:
	case st.Empty:
		res.Status, res.Detail = proto.Skipped, "the list is empty"
	default:
		if err := s.conn.Notify(s.line, proto.MethodBegan, proto.Began{Name: st.Name, Module: st.Module}); err != nil {
			return nothing, false, err
		}
		res.Status, res.Detail, res.Output = s.step(st)
		res.Status, res.Detail = s.inTime(st, res.Status, res.Detail)
		if slices.ContainsFunc(st.IfChanged, func(id int) bool { return s.old[id] }) {
			res.Detail = strings.TrimPrefix(res.Detail+", pending from an earlier run", ", ")
		}
	}
	if _, known := s.saved[st.Save]; st.Save != "" && !known && res.Status == proto.Skipped {
		s.saved[st.Save] = ""
	}
	if st.Item && res.Status == proto.Skipped && res.Detail == notMet {
		s.left++ // a list can have hundreds
		return nothing, true, nil
	}
	res.Took = time.Since(start)
	switch res.Status {
	case proto.Changed, proto.Ran:
		did = acted
		if err := s.debt(st.Owes, true); err != nil {
			return did, false, err
		}
	case proto.Unknown:
		did = perhaps
	}
	return did, res.Status != proto.Failed, s.tell(res)
}

// give saves what a task returns, for the steps after it. bad is what is wrong
// with one of its values.
func (s *session) give(st proto.Step) (bad string, err error) {
	value := st.Return.Value
	if value == nil {
		built, err := s.build(proto.Step{ID: st.Return.ID})
		var refused *jsonrpc2.Error
		if errors.As(err, &refused) {
			return refused.Message, nil
		}
		if err != nil || built.Waits != "" {
			return "", err
		}
		value = built.Return.Value
	}
	s.saved[st.Save] = *value
	return "", nil
}

// tooEarly is for what fails in --check and may work when applying: it can need
// what an earlier step installs.
const tooEarly = "cannot be known before the steps above are applied"

func unknown(name string) string { return "needs " + name + ", which is only known when applying" }

// NeverSaved is for a step with always whose value comes from one that did not run.
func NeverSaved(name string) string {
	return "needs " + name + ", and the step that saves it did not run"
}

// wanting is the end of a step without a value that it needs.
func (s *session) wanting(name string) (proto.Status, string) {
	if s.check {
		return proto.Unknown, unknown(name)
	}
	return proto.Failed, NeverSaved(name)
}

// gate looks at if_changed and if. stop means that res already has the end.
func (s *session) gate(st proto.Step, res *proto.Result) (stop bool, err error) {
	end := func(status proto.Status, detail string) (bool, error) {
		res.Status, res.Detail = status, detail
		return true, nil
	}
	before := nothing
	for _, id := range st.IfChanged {
		before = max(before, s.marks[id])
	}
	if len(st.IfChanged) > 0 && before == nothing {
		return end(proto.Skipped, st.Follows+" did not change")
	}
	if st.If != "" {
		if name := s.missing(st, st.IfFields); name != "" {
			return end(s.wanting(name))
		}
		out := &tail{}
		env, err := s.env(st, st.IfFields)
		if err != nil {
			return end(proto.Failed, "the condition could not be checked: "+err.Error())
		}
		err = s.script(st.If, env, true, out, out)
		if s.line.Err() != nil {
			return true, s.line.Err()
		}
		if status, why := s.inTime(st, proto.OK, ""); status != proto.OK {
			return end(status, why)
		}
		var code exitError
		if err != nil && !errors.As(err, &code) {
			return end(proto.Failed, err.Error())
		}
		lines := strings.Split(out.String(), "\n")
		said := shellPrefix.ReplaceAllString(lines[len(lines)-1], "")
		switch {
		case s.ahead && (code == 126 || code == 127):
			return end(proto.Unknown, tooEarly)
		case code < 0 || code == 126 || code == 127: // it is not a "no": it did not even run
			return end(proto.Failed, "the condition could not be checked: "+cmp.Or(said, code.Error()))
		case code > 1 && said != "":
			return end(proto.Skipped, "the condition was not met: "+said)
		case code > 0:
			return end(proto.Skipped, notMet)
		}
	}
	if before == perhaps {
		return end(proto.Unknown, "only if "+st.Follows+" changes something")
	}
	return false, nil
}

const notMet = "the condition was not met"

var shellPrefix = regexp.MustCompile(`^(ba)?sh: (\S+ )?\d+: `)

func (s *session) build(st proto.Step) (out proto.Step, err error) {
	s.trace.add("asked your computer for the rest of the step, which needs a saved value")
	return out, s.conn.Call(s.line, proto.MethodBuild, proto.BuildRequest{ID: st.ID, Saved: s.saved}, &out)
}

// missing is the first of these saved values that is not known, in --check.
func (s *session) missing(st proto.Step, fields []proto.Field) string {
	for _, f := range fields {
		if _, ok := s.saved[f.Place]; !ok {
			return f.From
		}
	}
	return ""
}

var wholeNumber = regexp.MustCompile(`^-?\d+$`)

// env is what a script receives.
func (s *session) env(st proto.Step, fields []proto.Field) (map[string]string, error) {
	out := maps.Clone(st.Env)
	if out == nil {
		out = map[string]string{}
	}
	for _, f := range fields {
		v, name := s.saved[f.Place], f.From
		if f.Path != "" && v != "" { // empty: its step was skipped
			name += "." + f.Path
			all, ok := data.Parse(v)
			if !ok {
				return nil, fmt.Errorf("${{ %s }}: %s", name, data.Has(f.From, nil))
			}
			part, err := data.Get(all, f.Path)
			if data.Lacks(err) && len(f.Calls) > 0 && f.Calls[0].Name == "default" {
				part, err = nil, nil
			}
			if err != nil {
				return nil, fmt.Errorf("${{ %s }}: %w", name, err)
			}
			v = data.Text(part)
		}
		v, err := data.Apply(v, f.Calls)
		if err != nil {
			return nil, fmt.Errorf("${{ %s }}: %w", name, err)
		}
		if f.Number && !wholeNumber.MatchString(v) {
			return nil, data.NotNumber(name)
		}
		if len(v) > data.MaxInShell {
			return nil, data.TooBig(name, v)
		}
		out[f.Name] = v
	}
	return out, nil
}

func (s *session) step(st proto.Step) (proto.Status, string, string) {
	var (
		changed bool
		detail  string
		output  string
		err     error
	)
	switch {
	case st.Run != nil:
		if st.Run.Creates != "" {
			if _, e := os.Stat(st.Run.Creates); e == nil {
				return proto.OK, st.Run.Creates + " already exists", ""
			}
		}
		if s.check && st.Run.Creates != "" {
			return proto.Changed, "would create " + st.Run.Creates, ""
		}
		if s.check && !st.Run.ReadOnly {
			return proto.Unknown, "", strings.TrimSpace(cmp.Or(st.Run.Shown, st.Run.Script))
		}
		if name := s.missing(st, st.Run.Fields); name != "" {
			status, why := s.wanting(name)
			return status, why, ""
		}
		if detail, output, err = s.run(st); err == nil && st.Run.ReadOnly {
			return proto.OK, detail, output
		}
		if err != nil && s.ahead {
			if code := exitError(0); errors.As(err, &code) && code == 127 {
				output = "" // "command not found" looks like a mistake, and it is not one yet
			}
			return proto.Unknown, tooEarly, output
		}
		if err == nil && st.Run.Creates == "" {
			return proto.Ran, detail, output
		}
		changed = true
	case st.HTTP != nil:
		if s.check && !st.HTTP.ReadOnly {
			return proto.Unknown, "", ""
		}
		detail, output, err = s.http(st)
		switch {
		case err == nil && !st.HTTP.ReadOnly:
			return proto.Ran, detail, output
		case err != nil && s.ahead:
			return proto.Unknown, tooEarly, output
		}
	case st.Copy != nil:
		changed, detail, err = s.copy(*st.Copy)
	case st.Package != nil:
		changed, detail, output, err = s.pkg(*st.Package)
	case st.Service != nil:
		changed, detail, output, err = s.service(*st.Service)
	case st.Path != nil:
		changed, detail, err = s.path(*st.Path)
	case st.Link != nil:
		changed, detail, err = s.link(*st.Link)
	case st.Lines != nil:
		changed, detail, err = s.lines(*st.Lines)
	case st.Download != nil:
		changed, detail, output, err = s.download(*st.Download)
	case st.Archive != nil:
		changed, detail, err = s.archive(*st.Archive)
	case st.Git != nil:
		changed, detail, output, err = s.git(*st.Git)
	case st.User != nil:
		changed, detail, output, err = s.user(*st.User)
	case st.UserGroup != nil:
		changed, detail, output, err = s.userGroup(*st.UserGroup)
	case st.Hostname != nil:
		changed, detail, output, err = s.hostname(*st.Hostname)
	case st.Wait != nil:
		if s.check {
			return proto.Unknown, "it only waits when applying", ""
		}
		detail, output, err = s.wait(*st.Wait)
	case st.Exec != nil:
		if s.check && !st.Exec.Check {
			return proto.Unknown, "the module can only tell by running", ""
		}
		if st.Exec.Env == nil {
			st.Exec.Env = map[string]string{}
		}
		for name, v := range s.saved {
			if fact, ok := strings.CutPrefix(name, "host."); ok {
				if _, mine := st.Exec.Env["host_"+fact]; !mine {
					st.Exec.Env["host_"+fact] = v
				}
			}
		}
		changed, detail, output, err = s.program(st)
	default:
		err = fmt.Errorf("unknown step: %s", st.Module)
	}
	if err != nil {
		return proto.Failed, err.Error(), output
	}
	if changed {
		return proto.Changed, detail, output
	}
	return proto.OK, detail, output
}

// maxSaved is for a big answer: the one of GitHub about a release has 300 KB.
const maxSaved = 5 << 20

// run is the module run. An output that is saved is not shown: it can be the
// password that the next step needs.
func (s *session) run(st proto.Step) (detail, output string, err error) {
	out := &tail{}
	env, err := s.env(st, st.Run.Fields)
	if err != nil {
		return "", "", err
	}
	if st.Save == "" {
		err := s.script(st.Run.Script, env, false, out, out)
		return "", out.String(), err
	}
	var value bytes.Buffer
	if err := s.script(st.Run.Script, env, true, &value, out); err != nil {
		_, _ = out.Write(value.Bytes())
		return "", out.String(), err
	}
	detail, err = s.keep(st, strings.TrimRight(value.String(), "\n"))
	return detail, out.String(), err
}

// keep is save_as.
func (s *session) keep(st proto.Step, text string) (detail string, err error) {
	switch {
	case len(text) > maxSaved:
		return "", fmt.Errorf("the output has more than %d MB, the most that save_as keeps", maxSaved>>20)
	case !utf8.ValidString(text) || strings.ContainsRune(text, 0):
		return "", errors.New("the output is not text, so save_as cannot keep it")
	}
	s.saved[st.Save] = text
	if text == "" {
		return "saved in " + st.SaveName + ", empty", nil
	}
	return "saved in " + st.SaveName, nil
}

// honest makes a missing program an error even in the middle of a pipe, where
// the shell would only look at the last one.
const honest = `for c in "${PIPESTATUS[@]}"; do case $c in 126|127) exit $c;; esac; done`

// honestEnd is the same after the last command. It still ends as that one did:
// a "no" of `! x` or of `x && y` does not stop the shell by itself.
const honestEnd = `_capiops_end=("$?" "${PIPESTATUS[@]}"); for c in "${_capiops_end[@]:1}"; do case $c in 126|127) exit $c;; esac; done; exit "${_capiops_end[0]}"`

// script uses bash, or sh where there is no bash. It stops at the first command
// that fails, and dies with the connection. strict is for when the answer
// decides something: a program that does not exist is an error, not an empty text.
func (s *session) script(script string, env map[string]string, strict bool, out, errs io.Writer) error {
	shell, written := "sh", script
	if _, err := exec.LookPath("bash"); err == nil {
		shell = "bash"
		if strict {
			script = "trap '" + honest + "' ERR\n" + script + "\n" + honestEnd
		}
	}
	return execute(context.WithValue(context.WithValue(s.ctx, inDir{}, s.dir), asWritten{}, written), env, nil, out, errs, shell, "-e", "-c", script)
}

// inDir is where a program starts.
type inDir struct{}

// asUser is who runs it, when it is not this same user.
type asUser struct{}

func command(ctx context.Context, env map[string]string, name string, args ...string) (string, error) {
	out := &tail{}
	err := execute(ctx, env, nil, out, out, name, args...)
	return out.String(), err
}

func execute(ctx context.Context, env map[string]string, in io.Reader, out, errs io.Writer, name string, args ...string) (failed error) {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir, _ = ctx.Value(inDir{}).(string)
	for _, v := range os.Environ() {
		if !strings.HasPrefix(v, "CAPIOPS_") { // the master password can be there
			cmd.Env = append(cmd.Env, v)
		}
	}
	for k, v := range env {
		cmd.Env = append(cmd.Env, k+"="+v)
	}
	// Its own process group, so that stopping it also stops what it started.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.SysProcAttr.Credential, _ = ctx.Value(asUser{}).(*syscall.Credential)
	cmd.Cancel = func() error { return stopAll(ctx, cmd.Process.Pid) }
	cmd.WaitDelay = 2 * time.Second
	cmd.Stdin, cmd.Stdout, cmd.Stderr = in, out, errs
	start := time.Now()
	err := cmd.Run()
	refused(ctx, err)
	defer func() { traced(ctx).ran(ctx, start, env, name, args, failed) }()
	var exit *exec.ExitError
	switch {
	case errors.Is(err, exec.ErrWaitDelay):
		return nil // it ended well and left something running in the background
	case errors.As(err, &exit):
		return exitError(exit.ExitCode())
	}
	return err
}

type exitError int

func (e exitError) Error() string { return exitText(int(e)) }

func exitText(code int) string { return fmt.Sprintf("exited with code %d", code) }

// tail keeps the end of an output, where the errors usually are.
type tail struct {
	mu  sync.Mutex
	buf bytes.Buffer
	cut bool
}

func (t *tail) Write(p []byte) (int, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.buf.Write(p)
	if extra := t.buf.Len() - maxOutput; extra > maxOutput {
		t.buf.Next(extra)
		t.cut = true
	}
	return len(p), nil
}

func (t *tail) String() string {
	t.mu.Lock()
	defer t.mu.Unlock()
	b := t.buf.Bytes()
	if len(b) > maxOutput {
		b, t.cut = b[len(b)-maxOutput:], true
	}
	text := strings.TrimRight(strings.ToValidUTF8(string(b), "?"), "\n")
	if t.cut {
		text = "[beginning cut]\n" + text
	}
	return text
}
