package app

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/capikit/capiops/internal/config"
	"github.com/capikit/capiops/internal/project"
	"github.com/capikit/capiops/internal/store"
	"github.com/capikit/capiops/internal/vault"
)

// On the hosts of the setting `approval`, what is not a --check runs only after
// another person says yes. Start and runSchedule are the only ways to the hosts,
// and both look here, so it is worth the same for everybody and from anywhere.

// mostWaiting is how many requests of one person can wait at the same time.
const mostWaiting = 50

// WaitsError says that nothing ran, because it waits for another person.
type WaitsError struct {
	ID    int64
	Hosts []string // the protected ones
	what  string
}

func (e WaitsError) Error() string {
	is := "a protected host"
	if len(e.Hosts) > 1 {
		is = "protected hosts"
	}
	hosts := e.Hosts
	if len(hosts) > 5 {
		hosts = append(slices.Clone(hosts[:5]), fmt.Sprintf("%d more", len(e.Hosts)-5))
	}
	return fmt.Sprintf("%s waits for approval, as the request %d, because it reaches %s: %s", e.what, e.ID, is, strings.Join(hosts, ", "))
}

// guard is what is protected in a project at a moment.
type guard struct {
	hosts map[string]*project.Host
	all   bool // a name of the setting is lost, so nobody knows which ones are
}

// guards says whether this home is of a server. Only there are other people to
// ask. It is also when somebody works on its files, beside the program.
func (h *Home) guards(ctx context.Context) (bool, error) {
	if h.Central {
		return true, nil
	}
	st, err := h.Vault.Status(ctx)
	return st.Alone, err
}

// runsHere says whether a task can run on the computer of capiops itself. In a
// server that is where everything of everybody is, so who looks after it has to
// allow it first.
func (h *Home) runsHere(ctx context.Context) error {
	server, err := h.guards(ctx)
	if err != nil || !server {
		return err
	}
	conf, err := config.Load(config.Home, h.Conf)
	if err != nil {
		return Invalid(err)
	}
	if !conf.GetBool(config.RunHere) {
		return Invalid(errors.New("`hosts: here` is off in this server, because the task would run on the server of capiops itself. Who looks after it can allow that with `cops config edit run_here true`"))
	}
	return nil
}

// guardOf reads the setting.
func (a *App) guardOf(ctx context.Context, p *project.Project) (guard, error) {
	if yes, err := a.home.guards(ctx); err != nil || !yes {
		return guard{}, err
	}
	conf, err := config.Load(config.Project, a.Dir)
	if err != nil {
		return guard{}, Invalid(err)
	}
	return guardFor(p, config.List(conf, config.Approval)), nil
}

func guardFor(p *project.Project, names []string) guard {
	g := guard{hosts: map[string]*project.Host{}}
	for _, name := range names {
		found, err := p.Select([]string{name})
		if err != nil {
			g.all = true
		}
		if name == "all" && p.IsHere(project.Here) { // who protects everything means this too
			this, _ := p.Select([]string{project.Here})
			found = append(found, this...)
		}
		for _, h := range found {
			g.hosts[h.Name] = h
		}
	}
	return g
}

// has also knows a host by its address, as the same one can be there twice.
func (g guard) has(h *project.Host) bool {
	if g.all || g.hosts[h.Name] != nil {
		return true
	}
	for _, x := range g.hosts {
		if samePlace(x, h) {
			return true
		}
	}
	return false
}

func samePlace(a, b *project.Host) bool {
	return strings.EqualFold(a.Address, b.Address) && cmp.Or(a.Port, 22) == cmp.Or(b.Port, 22)
}

func (g guard) of(hosts []*project.Host) (out []string) {
	for _, h := range hosts {
		if g.has(h) {
			out = append(out, h.Name)
		}
	}
	return out
}

func (g guard) String() string {
	if g.all {
		return "every host, because the setting has a name that is not in " + project.HostsFile
	}
	return strings.Join(slices.Sorted(maps.Keys(g.hosts)), ", ")
}

// Protected are the names of the hosts where a run waits.
func (a *App) Protected(ctx context.Context, p *project.Project) (map[string]bool, error) {
	g, err := a.guardOf(ctx, p)
	out := map[string]bool{}
	for name, h := range p.Hosts {
		if g.has(h) {
			out[name] = true
		}
	}
	return out, err
}

// guarding does something that can change what is protected, and writes in the
// audit when it did. Whoever is an admin can do it, and nobody does it unseen.
func (a *App) guarding(ctx context.Context, do func() error) error {
	now := func() string {
		p, err := a.Project()
		if err != nil {
			return ""
		}
		g, err := a.guardOf(ctx, p)
		if err != nil {
			return ""
		}
		return g.String()
	}
	before := now()
	if err := do(); err != nil && !errors.Is(err, ErrUnrecorded) {
		return err
	} else if after := now(); after != before {
		return cmp.Or(err, a.changed(ctx, store.Change{Action: "approval hosts", Before: before, After: after}))
	} else {
		return err
	}
}

var errAgentGuard = denied("an AI agent does not change which hosts are protected: a person does it, in the browser or in the terminal")

// agentGuard refuses a text of hosts.yaml or config.yaml, written by an agent,
// that would leave a host without its protection.
func (a *App) agentGuard(ctx context.Context, name, text string) error {
	if !askerOf(ctx).Agent || !project.IsHosts(a.Dir, name) && name != config.File {
		return nil
	}
	p, err := a.Project()
	if err != nil {
		return Invalid(err)
	}
	g, err := a.guardOf(ctx, p)
	if err != nil {
		return err
	}
	conf, err := config.Load(config.Project, a.Dir)
	if err != nil {
		return Invalid(err)
	}
	names := config.List(conf, config.Approval)
	if name == config.File {
		moved := !slices.Equal(config.List(conf, config.HostDirs), config.ListIn([]byte(text), config.HostDirs))
		if !slices.Equal(names, config.ListIn([]byte(text), config.Approval)) || moved && (g.all || len(g.hosts) > 0) {
			return errAgentGuard
		}
		return nil
	}
	next, err := project.ParseHosts(a.Dir, name, []byte(text))
	if err != nil {
		return nil // it is refused for that
	}
	after := guardFor(next, names)
	if after.all && !g.all {
		return errAgentGuard
	}
	for name, h := range g.hosts {
		if now := after.hosts[name]; now == nil || !samePlace(now, h) {
			return errAgentGuard
		}
	}
	return nil
}

func askerOf(ctx context.Context) Asker {
	who, _ := ctx.Value(askerKey{}).(Asker)
	return who
}

// ask saves a request with everything that it is about, and gives a WaitsError
// with its number.
func (a *App) ask(ctx context.Context, r RunRequest, job *Planned) error {
	if !a.home.Central {
		return denied("this has to be asked to the server, and not to its files, because it reaches protected hosts: %s. Sign in with `cops login ADDRESS`, or use the browser", strings.Join(job.Waits, ", "))
	}
	if r.SudoPassword != "" {
		return Invalid(errors.New("this has to wait for the approval of a person, and a password is never kept with a request. Save it in the vault, with `cops vault set NAME`, write `sudo_password: ${{ vault.NAME }}` in the host, and ask again without the password"))
	}
	if err := a.Store.Expire(ctx, time.Now()); err != nil {
		return err
	}
	_, since, err := a.home.person(ctx, r.By.Name)
	if err != nil {
		return err
	}
	x := store.Approval{
		By: r.By.Name, UserSince: since, Role: string(r.By.Role), Agent: r.Agent || askerOf(ctx).Agent, Reason: oneLine(strings.TrimSpace(r.Reason)), Task: job.Task, Command: r.Command, Schedule: r.schedule,
		Hosts: job.Hosts, Protected: job.Waits, Vars: slices.Sorted(maps.Keys(r.Vars)), Sudo: r.Sudo, Trace: r.Trace, Forks: r.Forks, SSHConfig: r.SSHConfig, Files: job.marks,
	}
	waits := WaitsError{Hosts: job.Waits, what: "it"}
	if r.schedule != "" {
		waits.what = "the schedule " + r.schedule
	}
	// One that insists gets the same number, so nobody approves it twice.
	mine, err := a.Store.Approvals(ctx, store.WhichApprovals{State: store.Waiting, By: &x.By}, mostWaiting)
	if err != nil {
		return err
	}
	for _, y := range mine {
		if vars, err := a.varsOf(ctx, y); err == nil && maps.Equal(vars, r.Vars) && sameRequest(x, y) {
			waits.ID = y.ID
			return waits
		}
	}
	if len(mine) >= mostWaiting {
		return Invalid(fmt.Errorf("%d requests of yours wait for approval already. Take back the ones that do not matter anymore", len(mine)))
	}
	// Closed before it is saved: with a closed vault, nothing is.
	if len(r.Vars) > 0 && r.schedule == "" {
		if _, err := a.Vault.Seal(ctx, nil, "approval"); err != nil {
			return err
		}
	}
	conf, err := config.Load(config.Project, a.Dir)
	if err != nil {
		return Invalid(err)
	}
	if waits.ID, err = a.Store.AddApproval(ctx, x, conf.GetInt(config.KeepRuns)); err != nil {
		return err
	}
	x.ID = waits.ID
	if len(r.Vars) > 0 && r.schedule == "" { // the one of a schedule is in it
		text, err := json.Marshal(r.Vars)
		if err != nil {
			return err
		}
		box, err := a.Vault.Seal(ctx, text, aboutBox(x.ID))
		if err == nil {
			err = a.Store.SetBox(ctx, x.ID, box)
		}
		if err != nil {
			return errors.Join(err, a.Store.Decide(ctx, x.ID, store.Outdated, x.By, "its variables could not be saved"))
		}
	}
	if err := a.changed(ctx, store.Change{Action: "approval ask", Target: strconv.FormatInt(x.ID, 10), Detail: about(x)}); err != nil {
		return err
	}
	return waits
}

func aboutBox(id int64) string { return fmt.Sprintf("approval:%d", id) }

// varsOf opens the values that came with a request.
func (a *App) varsOf(ctx context.Context, x store.Approval) (vars map[string]string, err error) {
	if x.Schedule != "" || len(x.Vars) == 0 {
		return nil, nil
	}
	text, err := a.Vault.Unseal(ctx, x.Box, aboutBox(x.ID))
	if err != nil {
		return nil, err
	}
	return vars, json.Unmarshal(text, &vars)
}

func sameRequest(a, b store.Approval) bool {
	return a.UserSince == b.UserSince && a.Role == b.Role && a.Agent == b.Agent && a.Task == b.Task && a.Command == b.Command && a.Schedule == b.Schedule && a.Sudo == b.Sudo && a.Trace == b.Trace &&
		a.Forks == b.Forks && a.SSHConfig == b.SSHConfig && slices.Equal(a.Hosts, b.Hosts) && slices.Equal(a.Files, b.Files)
}

// about is a request in one line, for the audit. A command can have anything in
// it, so it is only in the request.
func about(x store.Approval) string {
	out := x.Task
	if x.Schedule != "" {
		out = "the schedule " + x.Schedule
	}
	out += " on " + strings.Join(x.Hosts, ", ")
	if len(x.Vars) > 0 {
		out += ", with the variables " + strings.Join(x.Vars, ", ")
	}
	return out
}

// marks are what a request is bound to. Any difference makes it another one.
func (a *App) marks(r RunRequest, sshConfig string, job *Planned) []project.Used {
	out := job.Exactly()
	if sshConfig != "" {
		out = append(out, project.Used{File: "the ssh_config", Mark: sshConfig})
	}
	if r.schedule != "" {
		vars := map[string]string{} // none is the same as nil
		maps.Copy(vars, r.Vars)
		text, _ := json.Marshal([]any{r.Task, r.when, append([]string{}, r.Hosts...), vars})
		sum := sha256.Sum256(text)
		out = append(out, project.Used{File: "the schedule", Mark: hex.EncodeToString(sum[:])})
	}
	return out
}

// differences are the names of what is not the same.
func differences(asked, now []project.Used) string {
	var out []string
	for _, pair := range [][2][]project.Used{{asked, now}, {now, asked}} {
		for _, x := range pair[0] {
			if !slices.Contains(pair[1], x) && !slices.Contains(out, x.File) {
				out = append(out, x.File)
			}
		}
	}
	return strings.Join(out, ", ")
}

// person is who has a name now, with what they can do. Without one, it is the
// owner in the terminal of the server.
func (h *Home) person(ctx context.Context, name string) (Who, int64, error) {
	if name == "" {
		return Owner, 0, nil
	}
	all, err := h.Store.Users(ctx)
	if err != nil {
		return Who{}, 0, err
	}
	for _, u := range all {
		if u.Name == name {
			return whoIs(u), u.Created.UnixMilli(), nil
		}
	}
	return Who{}, 0, store.ErrNotFound
}

// Approvals are the last requests, the newest first.
func (a *App) Approvals(ctx context.Context, state store.Decision, limit int) ([]store.Approval, error) {
	switch state {
	case "", store.Waiting, store.Approved, store.Refused, store.Withdrawn, store.Expired, store.Outdated:
	default:
		return nil, Invalid(fmt.Errorf("unknown state %q: use waiting, approved, refused, withdrawn, expired or outdated", state))
	}
	if err := a.Store.Expire(ctx, time.Now()); err != nil {
		return nil, err
	}
	return a.Store.Approvals(ctx, store.WhichApprovals{State: state}, limit)
}

func (a *App) Approval(ctx context.Context, id int64) (*store.Approval, error) {
	if err := a.Store.Expire(ctx, time.Now()); err != nil {
		return nil, err
	}
	return a.Store.Approval(ctx, id)
}

// ErrOutdated is for a request that is not about what is there now.
var ErrOutdated = errors.New("it has to be asked again")

// waiting gives a request that nobody answered yet.
func (a *App) waiting(ctx context.Context, id int64) (*store.Approval, error) {
	x, err := a.Approval(ctx, id)
	if err != nil {
		return nil, err
	}
	switch x.State {
	case store.Waiting:
		return x, nil
	case store.Expired:
		return nil, fmt.Errorf("%w: the request %d waited for a day, and %w", store.ErrDecided, id, ErrOutdated)
	case store.Outdated:
		return nil, fmt.Errorf("%w: the request %d is outdated, and %w", store.ErrDecided, id, ErrOutdated)
	}
	return nil, fmt.Errorf("%w: the request %d was %s by %s", store.ErrDecided, id, x.State, x.Decider())
}

// again plans what a request is about, as it would run now, by who asked and
// with what they can do now. When it is not the same anymore, the request ends.
func (a *App) again(ctx context.Context, by Caller, x *store.Approval) (*Planned, RunRequest, error) {
	none := RunRequest{}
	if a.home.out.has(outUser(x.By)) { // the database still has them, until it can be saved
		return nil, none, stillWaits(denied("the access of %s was taken back, and that is not saved yet. Do it once more, and then ask again", x.By))
	}
	who, since, err := a.home.person(ctx, x.By)
	gone := errors.Is(err, store.ErrNotFound) || err == nil && since != x.UserSince
	if err != nil && !gone {
		return nil, none, err
	}
	if gone {
		return nil, none, a.outdate(ctx, by, x, x.Who()+" is not a user anymore")
	}
	r := RunRequest{Task: x.Task, Command: x.Command, Hosts: x.Hosts, Sudo: x.Sudo, Trace: x.Trace, Forks: x.Forks, SSHConfig: x.SSHConfig, Agent: x.Agent}
	if x.Command != "" {
		r.Task = ""
	}
	who.Most = Role(x.Role)
	caller := who.In(a.Name)
	if x.Schedule != "" {
		if !caller.Role.Includes(Admin) {
			return nil, none, a.outdate(ctx, by, x, x.Who()+" is not an admin of the project anymore")
		}
		s, err := a.scheduleOf(ctx, x.Schedule)
		if errors.Is(err, store.ErrNotFound) || err == nil && (s.Approval == nil || s.Approval.ID != x.ID) {
			return nil, none, a.outdate(ctx, by, x, "the schedule is not the same anymore")
		}
		if err != nil {
			return nil, none, err
		}
		r, caller = scheduled(*s), Caller{Role: Admin}
	} else if r.Vars, err = a.varsOf(ctx, *x); err != nil {
		return nil, none, stillWaits(err)
	}
	r.By = caller
	job, err := a.Plan(ctx, r)
	if errors.Is(err, ErrDenied) {
		return nil, none, a.outdate(ctx, by, x, x.Who()+" cannot run it anymore: "+strings.TrimPrefix(err.Error(), ErrDenied.Error()+": "))
	}
	if closed(err) {
		return nil, none, stillWaits(err)
	}
	if project.NoModule(err) {
		return nil, none, a.outdate(ctx, by, x, "changed after the request: "+err.Error())
	}
	if err != nil { // a file with a mistake, or that is not there
		return nil, none, Invalid(fmt.Errorf("it cannot run as it is now, so it was not approved: %w", err))
	}
	if what := differences(x.Files, job.marks); what != "" {
		return nil, none, a.outdate(ctx, by, x, "changed after the request: "+what)
	}
	job.Pin()
	return job, r, nil
}

func stillWaits(err error) error {
	return fmt.Errorf("the request still waits, and nothing ran: %w", err)
}

func closed(err error) bool {
	return errors.Is(err, vault.ErrLocked) || errors.Is(err, vault.ErrServer) || errors.Is(err, vault.ErrKey) || errors.Is(err, vault.ErrNoVault)
}

// outdate ends a request that cannot be approved as it was asked.
func (a *App) outdate(ctx context.Context, by Caller, x *store.Approval, why string) error {
	if err := a.Store.Decide(ctx, x.ID, store.Outdated, by.Name, oneLine(why)); err != nil {
		return err
	}
	err := a.changed(ctx, store.Change{Action: "approval outdated", Target: strconv.FormatInt(x.ID, 10), Detail: about(*x) + ": " + why})
	return errors.Join(fmt.Errorf("nothing ran, and %w: %s", ErrOutdated, why), err)
}

// decides says whether somebody can approve a request. Who asked never does,
// with two exceptions: the owner, who has the server, and the person whose AI
// agent asked. No agent approves, whoever it works for.
func decides(ctx context.Context, by Caller, x *store.Approval) error {
	switch {
	case askerOf(ctx).Agent:
		return denied("an AI agent does not approve or refuse anything: a person does it, in the browser or in the terminal")
	case !by.Role.Includes(Admin):
		return denied("only an admin of the project approves")
	case by.ReadOnly:
		return denied("a read-only key approves nothing")
	case by.Name != "" && !by.Owner && by.Name == x.By && !x.Agent:
		return denied("who asked does not approve it: another admin of the project has to")
	}
	return nil
}

// Approve runs what was asked for, and gives the number of its execution. For a
// schedule there is none: it runs at its time.
func (a *App) Approve(ctx context.Context, by Caller, id int64) (int64, error) {
	x, err := a.waiting(ctx, id)
	if err != nil {
		return 0, err
	}
	if err := decides(ctx, by, x); err != nil {
		return 0, err
	}
	job, r, err := a.again(ctx, by, x)
	if err != nil {
		return 0, err
	}
	run := int64(0)
	if x.Schedule != "" {
		err = a.Store.Decide(ctx, id, store.Approved, by.Name, "")
	} else {
		run, err = a.begin(ctx, job, store.Run{By: x.By, Agent: x.Agent, Approval: id, ApprovedBy: by.Name}, r)
	}
	if errors.Is(err, store.ErrDecided) { // by somebody else, just now
		_, err = a.waiting(ctx, id)
		err = cmp.Or(err, store.ErrDecided)
	}
	if err != nil {
		return 0, err
	}
	detail := about(*x) + ", asked by " + x.Who()
	if run != 0 {
		detail += ", execution " + strconv.FormatInt(run, 10)
	}
	return run, a.changed(ctx, store.Change{Action: "approval approve", Target: strconv.FormatInt(id, 10), Detail: detail})
}

// Refuse ends a request. Who asked takes it back in the same way.
func (a *App) Refuse(ctx context.Context, by Caller, id int64, why string) error {
	x, err := a.waiting(ctx, id)
	if err != nil {
		return err
	}
	state, action := store.Refused, "approval refuse"
	if by.Name == x.By {
		state, action = store.Withdrawn, "approval withdraw"
	}
	if askerOf(ctx).Agent {
		return decides(ctx, by, x)
	}
	if state == store.Refused && !by.Role.Includes(Admin) {
		return denied("only an admin of the project, or who asked, refuses it")
	}
	why = oneLine(strings.TrimSpace(why))
	if err := a.Store.Decide(ctx, id, state, by.Name, why); err != nil {
		return err
	}
	detail := about(*x) + ", asked by " + x.Who()
	if why != "" {
		detail += ": " + why
	}
	return a.changed(ctx, store.Change{Action: action, Target: strconv.FormatInt(id, 10), Detail: detail})
}

// CheckApproval shows what a request would change, with a --check by who is
// going to answer it. The request still waits.
func (a *App) CheckApproval(ctx context.Context, by Caller, id int64) (int64, error) {
	x, err := a.waiting(ctx, id)
	if err != nil {
		return 0, err
	}
	if !by.Role.Includes(Admin) {
		return 0, denied("only an admin of the project looks at what the request of somebody would change")
	}
	_, r, err := a.again(ctx, by, x)
	if err != nil {
		return 0, err
	}
	// With what who asked can do, so that it is what would run.
	r.By.Name, r.Agent, r.Check, r.schedule, r.blind = by.Name, askerOf(ctx).Agent, true, "", x.Agent
	return a.Start(ctx, r)
}

// approved says whether the last request about a schedule lets it run as it is
// now and, if not, why.
func (a *App) approved(ctx context.Context, x store.Schedule, job *Planned) (*store.Approval, string, error) {
	const again = ". To ask for it, save the schedule again: cops schedule edit "
	if x.Approval == nil {
		return nil, "it reaches protected hosts, and nobody approved it" + again + x.Name + " --resume", nil
	}
	y, err := a.Store.Approval(ctx, x.Approval.ID)
	if err != nil {
		return nil, "", err
	}
	switch y.State {
	case store.Approved:
	case store.Waiting:
		return nil, fmt.Sprintf("it still waits for approval, as the request %d", y.ID), nil
	default:
		return nil, fmt.Sprintf("the request %d to approve it was not approved (%s)", y.ID, y.State) + again + x.Name + " --resume", nil
	}
	if what := differences(y.Files, job.marks); what != "" {
		return nil, "changed after it was approved: " + what + again + x.Name + " --resume", nil
	}
	job.Pin()
	return y, "", nil
}

// expire ends the requests of all projects that waited too long.
func (a *App) expire(ctx context.Context, now time.Time, log *slog.Logger) {
	if err := a.Store.Expire(ctx, now); err != nil {
		log.Error("could not end the old requests for approval", "project", a.Name, "error", err)
	}
}
