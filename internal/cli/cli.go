// Package cli is the terminal side of Capiops. It only reads options, calls
// the API and shows what comes back.
package cli

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"syscall"
	"unicode"

	"github.com/capikit/capiops/internal/api"
	"github.com/capikit/capiops/internal/app"
	"github.com/capikit/capiops/internal/official"
	"github.com/capikit/capiops/internal/project"
	"github.com/capikit/capiops/internal/remote"
	"github.com/capikit/capiops/internal/store"
	"github.com/spf13/cobra"
)

var version = "dev"

// The source that it was built from, and the day of it in UTC. The Makefile says
// both, and they are empty in a build without it.
var commit, day string

// errFailed means the problem is already on the screen.
var errFailed = errors.New("failed")

func Main() int {
	if code, asked := remote.Askpass(); asked {
		return code
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	err := root().ExecuteContext(ctx)
	if err == nil {
		return 0
	}
	if errors.Is(err, errWaits) { // it was said already
		return codeWaits
	}
	var code exitError
	if errors.As(err, &code) {
		return int(code)
	}
	if !errors.Is(err, errFailed) {
		aside().fail(err)
	}
	return 1
}

type options struct {
	project string // -p
	context string // which capiops
	on      []string
	failed  bool // only where it failed
	vars    []string
	check   bool
	sudo    bool
	askSudo bool
	verbose int
	output  output // -o
	forks   int
	sshConf string
	reason  string // for who approves it
	wait    bool   // for that person

	quiet        bool   // completing with Tab: nobody can answer
	said         bool   // where the change goes
	asked        bool   // the arguments came from questions
	sudoPassword string // asked once
}

func root() *cobra.Command {
	o := &options{}
	project.KnowOfficial(func(name string) bool {
		dir, _, err := homeDirs()
		if err != nil {
			return false
		}
		l, _ := official.Kept(dir)
		_, ok := l.Find(name)
		return ok
	})
	c := tree(o)
	c.PersistentFlags().StringVarP(&o.project, "project", "p", "", "the `name` of the project (default: the one of this directory)")
	c.PersistentFlags().StringVar(&o.context, "context", "", "the `name` of a login, or local, only for this command (see cops use)")
	c.CompletionOptions.SetDefaultShellCompDirective(noFiles)
	_ = c.RegisterFlagCompletionFunc("project", o.projectNames())
	_ = c.RegisterFlagCompletionFunc("context", o.contextNames())
	o.formats(c)
	texts(c)
	return c
}

// envHome is one directory for everything that is not of a project, instead of
// the usual ones.
const envHome = "CAPIOPS_HOME"

// homeDirs says where the projects are, and the settings of all of them: what the
// environment says, the home that this directory is in, or the ones that Linux
// has for the data and the settings of a program.
func homeDirs() (dir, conf string, err error) {
	if dir := os.Getenv(envHome); dir != "" {
		dir, err := filepath.Abs(dir)
		return dir, dir, err
	}
	usual, usualConf, noUser := usualDirs()
	here, err := os.Getwd()
	if err != nil {
		return "", "", err
	}
	for d := here; d != filepath.Dir(d); d = filepath.Dir(d) {
		if app.IsHome(d) && !same(d, usual) {
			return d, d, nil
		}
	}
	if noUser != nil {
		return "", "", fmt.Errorf("%w: say where the projects are with %s", noUser, envHome)
	}
	return usual, usualConf, nil
}

// usualDirs are the ones that Linux has for the data and the settings.
func usualDirs() (dir, conf string, err error) {
	user, err := os.UserHomeDir()
	of := func(variable, usual string) string {
		if at := os.Getenv(variable); filepath.IsAbs(at) {
			return filepath.Join(at, "capiops")
		}
		return filepath.Join(user, usual, "capiops")
	}
	return of("XDG_DATA_HOME", ".local/share"), of("XDG_CONFIG_HOME", ".config"), err
}

func same(a, b string) bool {
	x, err := os.Stat(a)
	y, other := os.Stat(b)
	return err == nil && other == nil && os.SameFile(x, y)
}

var errNoHome = errors.New("there is no project yet. Create one with `cops init NAME`")

// notInList is a project that came from another place, or whose list was lost.
func notInList(dir string) error {
	return fmt.Errorf("the project in %s is not in your list yet. To add it, run `cops init` in that directory", tilde(dir))
}

// noneYet is why there is no project to use, with nothing in the list.
func noneYet() error {
	if here, err := os.Getwd(); err == nil {
		if dir, err := project.Find(here); err == nil {
			return notInList(dir)
		}
	}
	return errNoHome
}

// openHome only makes one for the commands that start something.
func openHome(create bool) (*app.Home, error) {
	dir, conf, err := homeDirs()
	if err != nil {
		return nil, err
	}
	if !create && !app.IsHome(dir) {
		return nil, noneYet()
	}
	h, err := app.OpenHome(dir, conf)
	if err == nil {
		h.Version = version
	}
	return h, err
}

// choose says which project a command is about.
func (o *options) choose(h *app.Home) (string, error) {
	all, err := h.Projects()
	if err != nil {
		return "", err
	}
	if o.project != "" {
		if !slices.Contains(all, o.project) {
			return "", fmt.Errorf("there is no project %q. There is: %s", o.project, cmp.Or(strings.Join(all, ", "), "none"))
		}
		return o.project, nil
	}
	here, err := os.Getwd()
	if err != nil {
		return "", err
	}
	if name, err := h.Around(here); err != nil || name != "" {
		return name, err
	}
	for _, name := range all {
		var gone *app.GoneError
		if _, err := h.Where(name); errors.As(err, &gone) && same(gone.Dir, here) {
			return "", fmt.Errorf("the files of the project %q are not here anymore. To make it again, run `cops init --name %s` in this directory", name, name)
		}
	}
	if dir, err := project.Find(here); err == nil {
		// Another project would be a surprise: it can have other servers.
		return "", notInList(dir)
	}
	if len(all) == 0 {
		return "", errNoHome
	}
	// Never a guess, not even with only one: it would be a surprise.
	return "", fmt.Errorf("%w. Go into the directory of one, or add %s", project.ErrNoProject, sayProject(all))
}

// sayProject is what to type to say one of these projects.
func sayProject(names []string) string {
	if len(names) == 1 {
		return "--project " + names[0]
	}
	return "--project NAME, with one of these: " + strings.Join(names, ", ")
}

// pick is choose, also for a server. There is no directory there, so the project
// is the one that was said or chosen.
func (o *options) pick(ctx context.Context, c *client) (string, error) {
	if c.at == nil {
		return o.choose(c.h)
	}
	if o.project != "" {
		return o.project, nil
	}
	if c.at.Project != "" {
		return c.at.Project, nil
	}
	all, err := c.projects(ctx)
	if err != nil {
		return "", err
	}
	if len(all) == 0 {
		return "", fmt.Errorf("%w: %s has no project for you yet. To start one there: `cops init NAME`", errWhich, c.at.Name)
	}
	names := make([]string, 0, len(all))
	for _, p := range all {
		names = append(names, p.Name)
	}
	if len(names) == 1 {
		return "", fmt.Errorf("%w. To choose the one of %s, run `cops use %s`, or add %s", errWhich, c.at.Name, names[0], sayProject(names))
	}
	return "", fmt.Errorf("%w. Choose one of %s with `cops use NAME`, or add %s", errWhich, c.at.Name, sayProject(names))
}

var errWhich = errors.New("no project was chosen")

// here is for what only works with the projects of this computer.
func (o *options) here(open func(action) func(*cobra.Command, []string) error, do action) func(*cobra.Command, []string) error {
	return func(cmd *cobra.Command, args []string) error {
		at, err := o.login()
		if err != nil {
			return err
		}
		if at != nil {
			return fmt.Errorf("`%s` works only with the projects of this computer. Go into the directory of one, or add --context local. In %s, nothing of the server comes to this computer", cmd.CommandPath(), at.Name)
		}
		return open(do)(cmd, args)
	}
}

// announce says once where a change goes.
func (o *options) announce(at *login, project string) {
	if o.said || o.quiet {
		return
	}
	o.said = true
	if project != "" {
		project = ", project " + project
	}
	s := aside()
	s.text("%s", s.paint(faint, "→ "+at.Name+project))
}

// explain turns what only the network can answer into what to do.
func (x *login) explain(err error) error {
	if isCode(err, "unauthorized") {
		return fmt.Errorf("%s does not accept this key anymore. Sign in again: `cops login %s`", x.Name, x.Server)
	}
	return err
}

// there is for what only a server has: more people, and more terminals.
func (o *options) there(open func(action) func(*cobra.Command, []string) error, do action) func(*cobra.Command, []string) error {
	return func(cmd *cobra.Command, args []string) error {
		at, err := o.login()
		if err != nil {
			return err
		}
		if at != nil {
			return open(do)(cmd, args)
		}
		const only = "`%s` is only for a capiops installed on a server, because in your computer there is only you. "
		if l, err := readLogins(); err == nil && l.Current != "" && inProject() {
			return fmt.Errorf(only+"You are in the directory of a project of this computer: leave it, or add --context %s", cmd.CommandPath(), l.Current)
		}
		return fmt.Errorf(only+"To use one from here, sign in: `cops login ADDRESS`", cmd.CommandPath())
	}
}

// computer is who talks to the hosts.
func (c *client) computer() string {
	if c.at != nil {
		return c.at.Name
	}
	return "this computer"
}

type action func(ctx context.Context, c *client, args []string) error

// with gives a command the API of the project, and asks for what is missing.
func (o *options) with(do action) func(*cobra.Command, []string) error { return o.filled(do, o.inside) }

// above is the same for what is of all projects.
func (o *options) above(do action) func(*cobra.Command, []string) error {
	return o.filled(do, o.outside)
}

func (o *options) filled(do action, open func(action) func(*cobra.Command, []string) error) func(*cobra.Command, []string) error {
	return func(cmd *cobra.Command, args []string) error {
		return open(func(ctx context.Context, c *client, args []string) error {
			args, err := o.fill(cmd, args)
			if err != nil {
				return err
			}
			if cmd.Name() != "password" { // changing it always needs the current one
				c.recall(ctx)
			}
			return do(ctx, c, args)
		})(cmd, args)
	}
}

// perhaps is with, for what also makes sense without a project, and before the
// first one.
func (o *options) perhaps(do action) func(*cobra.Command, []string) error {
	return o.filled(do, func(do action) func(*cobra.Command, []string) error { return o.maybe(true, true, do) })
}

// near is the API of the project or, without one, the one of all of them.
func (c *client) near() *api.Client {
	if c.Client != nil {
		return c.Client
	}
	return c.home
}

// outside gives the API of the home, inside this same program.
func (o *options) outside(do action) func(*cobra.Command, []string) error {
	return o.opening(false, do)
}

func (o *options) opening(create bool, do action) func(*cobra.Command, []string) error {
	return func(cmd *cobra.Command, args []string) error {
		at, err := o.login()
		if err != nil {
			return err
		}
		if at != nil {
			c := &client{home: at.dial(), at: at, o: o}
			c.home.Writing = func(project string) { o.announce(at, project) }
			return at.explain(do(cmd.Context(), c, args))
		}
		h, err := openHome(create)
		if err != nil {
			return err
		}
		return errors.Join(do(cmd.Context(), &client{home: api.Local(api.New(h)), h: h, o: o}, args), h.Close())
	}
}

// inside also gives the one of the project.
func (o *options) inside(do action) func(*cobra.Command, []string) error {
	return o.maybe(false, false, do)
}

// anywhere also works without a project: then the client has only the home.
func (o *options) anywhere(do action) func(*cobra.Command, []string) error {
	return o.maybe(true, false, do)
}

func (o *options) maybe(without, create bool, do action) func(*cobra.Command, []string) error {
	return o.opening(create, func(ctx context.Context, c *client, args []string) error {
		name, err := o.pick(ctx, c)
		if without && (errors.Is(err, errWhich) || errors.Is(err, project.ErrNoProject) || errors.Is(err, errNoHome)) {
			return do(ctx, c, args)
		}
		if err != nil {
			return err
		}
		if c.at != nil {
			c.Client = c.home.In(name)
			return do(ctx, c, args)
		}
		if c.app, err = c.h.Project(name); err != nil {
			return err
		}
		c.Client, c.dir = c.home.In(name), c.app.Dir
		return do(ctx, c, args)
	})
}

// hostList is the value of --on. An empty one is what a script gives when its
// list comes out empty, and it never means all the hosts of the task.
type hostList struct{ to *[]string }

func (l hostList) String() string { return strings.Join(*l.to, ",") }

func (l hostList) Type() string { return "stringSlice" } // Tab offers it more than once

func (l hostList) Set(text string) error {
	on, err := hostsIn(text)
	*l.to = append(*l.to, on...)
	return err
}

var aroundPlus = regexp.MustCompile(`\s*\+\s*`)

// hostsIn takes the names with commas, spaces or one in each line, as -o gives them.
func hostsIn(text string) ([]string, error) {
	text = aroundPlus.ReplaceAllString(text, "+")
	on := strings.FieldsFunc(text, func(r rune) bool { return r == ',' || unicode.IsSpace(r) })
	if len(on) == 0 {
		return nil, errors.New("no host was given: say hosts, groups or all, as in web1,web2")
	}
	return on, nil
}

// taskList is the value of --tasks, with the same rule. A name of a task can have
// spaces, so only commas and lines divide it.
type taskList struct{ to *[]string }

func (l taskList) String() string { return strings.Join(*l.to, ",") }

func (l taskList) Type() string { return "stringSlice" }

func (l taskList) Set(text string) error {
	some := false
	for name := range strings.FieldsFuncSeq(text, func(r rune) bool { return r == ',' || r == '\n' || r == '\r' }) {
		if name = strings.TrimSpace(name); name != "" {
			some = true
			*l.to = append(*l.to, name)
		}
	}
	if !some {
		return errors.New("no task was given: say names of tasks or all, as in restart-nginx,check-disk")
	}
	return nil
}

func (o *options) runFlags(c *cobra.Command) {
	c.Flags().BoolVar(&o.sudo, "sudo", false, "run as root")
	c.Flags().BoolVar(&o.askSudo, "ask-sudo", false, "ask for the sudo password (and run as root)")
	c.Flags().IntVar(&o.forks, "forks", 0, "how `many` hosts at the same time (default: the forks setting)")
	c.Flags().StringVar(&o.sshConf, "ssh-config", "", "another `file` instead of ~/.ssh/config")
	_ = c.MarkFlagFilename("ssh-config")
	c.Flags().StringVar(&o.reason, "reason", "", "why, for who approves it, as a `text`: only on protected hosts (see cops approval)")
	c.Flags().BoolVar(&o.wait, "wait", false, "if it has to be approved, stay until somebody answers. Without it, the exit code is 3")
}

func runCmd(o *options) *cobra.Command {
	c := &cobra.Command{
		Use:   "run TASK",
		Short: "Run a task, by its name",
		Long: "Run a task, by its name.\n\nWith --failed, it runs again only on the hosts where it failed or was stopped the last time, and on\n" +
			"the ones that it did not reach because of that. If it failed nowhere, nothing runs. The variables\nof that time are not repeated: give them again with --var.",
		Example: "  cops run nginx\n  cops run nginx --check\n  cops run nginx --on web1,web2 --var port=8080\n  cops run nginx --failed",
		Args:    takes("TASK"),
		RunE: o.with(o.orNothing(func(ctx context.Context, c *client, args []string) error {
			vars, err := varsOf(o.vars)
			if err != nil {
				return err
			}
			r := app.RunRequest{Task: args[0], Hosts: o.on, Failed: o.failed, Vars: vars, Check: o.check}
			if !o.asked || o.check {
				_, err := o.execute(ctx, c, r)
				return err
			}
			// Chosen from the list: like in the browser, first what would change.
			r.Check = true
			run, err := o.execute(ctx, c, r)
			if err != nil {
				return err
			}
			todo := 0
			for _, h := range run.Summary.Hosts {
				todo += h.Changed + h.Ran
			}
			if todo == 0 {
				o.say().text("There is nothing to do.")
				return nil
			}
			ok, err := confirm("Apply it now?", "On "+count(len(run.Hosts), "host")+".", "Apply")
			if err != nil || !ok {
				return cmp.Or(err, errUnchanged)
			}
			r.Check = false
			_, err = o.execute(ctx, c, r)
			return err
		})),
		ValidArgsFunction: o.taskNames(true),
	}
	c.Flags().Var(hostList{&o.on}, "on", "`hosts` or groups, instead of the task's own. web+production is who is in both")
	c.Flags().BoolVar(&o.failed, "failed", false, "only on the hosts where it failed or was stopped the last time")
	c.MarkFlagsMutuallyExclusive("on", "failed")
	c.Flags().StringArrayVar(&o.vars, "var", nil, "a variable, as `name=value` (can be repeated)")
	_ = c.RegisterFlagCompletionFunc("on", o.targets())
	_ = c.RegisterFlagCompletionFunc("var", o.taskVars())
	c.Flags().BoolVar(&o.check, "check", false, "only show what would change")
	c.Flags().CountVarP(&o.verbose, "verbose", "v", verboseHelp)
	o.runFlags(c)
	return c
}

// orNothing ends well when --failed has nothing to repeat. A program that asked
// for the data gets null, because there is no execution.
func (o *options) orNothing(do action) action {
	return func(ctx context.Context, c *client, args []string) error {
		err := do(ctx, c, args)
		if !isCode(err, api.CodeNothing) {
			return err
		}
		said := strings.ToUpper(err.Error()[:1]) + err.Error()[1:]
		if o.data() {
			aside().text("%s", said)
			return o.write(nil)
		}
		o.say().text("%s", said)
		return nil
	}
}

func someCommand(c *cobra.Command, args []string) error {
	if len(args) < 2 && !interactive() {
		return errors.New("say where and what, as in: `cops exec all -- uptime`")
	}
	return nil
}

func execCmd(o *options) *cobra.Command {
	c := &cobra.Command{
		Use:               "exec HOSTS -- COMMAND",
		Short:             "Run a single command",
		Example:           "  cops exec all -- uptime\n  cops exec web1,web2 -- 'df -h | tail -3'",
		Args:              someCommand,
		ValidArgsFunction: first(o.targets()),
		RunE: o.with(func(ctx context.Context, c *client, args []string) error {
			on, err := hostsIn(args[0])
			if err != nil {
				return err
			}
			_, err = o.execute(ctx, c, app.RunRequest{Command: strings.Join(args[1:], " "), Hosts: on})
			return err
		}),
	}
	c.Flags().CountVarP(&o.verbose, "verbose", "v", "-vv also shows what is done behind it: the connection and each command")
	o.runFlags(c)
	return c
}

const verboseHelp = "show the output of every step; -vv also shows what is done behind it: the connection and each command"

func (o *options) execute(ctx context.Context, c *client, r app.RunRequest) (*store.Run, error) {
	if c.at != nil && o.sshConf != "" {
		return nil, errors.New("--ssh-config is a file of this computer, and the connection starts in " + c.at.Name)
	}
	r.Sudo, r.Forks, r.SSHConfig = o.sudo || o.askSudo, o.forks, o.sshConf
	if o.askSudo && o.sudoPassword == "" {
		var err error
		if o.sudoPassword, err = askPassword("Sudo password"); err != nil {
			return nil, err
		}
	}
	r.SudoPassword, r.Trace, r.Reason = o.sudoPassword, o.verbose > 1, o.reason
	var started api.Started
	if err := c.unlocked(ctx, func() error { return c.Do(ctx, http.MethodPost, "/runs", r, &started) }); err != nil {
		if started.ID, err = o.waits(ctx, c, err); err != nil {
			return nil, err
		}
	}
	run, err := follow(ctx, c, started.ID, true, o.screen(o.verbose > 0 || r.Command != "", r.Command != "", r.Check))
	if run != nil && r.Command == "" && o.pretty() && fancy(os.Stdout) {
		if again := o.again(run); again != "" {
			o.say().text("%s", again)
		}
	}
	return run, err
}

// again is the command that repeats a run only where it did not get to the end,
// if that is not everywhere.
func (o *options) again(run *store.Run) string {
	if n := run.Summary.Failed() + run.Summary.Stopped(); run.Check || n == 0 || n == len(run.Summary.Hosts) {
		return ""
	}
	line := "Run it again only there: `cops run " + shown(run.Task) + " --failed`"
	var same []string
	for _, x := range []struct {
		flag string
		used bool
	}{{"--var", len(o.vars) > 0}, {"--sudo", o.sudo}, {"--ask-sudo", o.askSudo}, {"--ssh-config", o.sshConf != ""}, {"--project", o.project != ""}, {"--context", o.context != ""}} {
		if x.used {
			same = append(same, x.flag)
		}
	}
	if len(same) > 0 {
		line += ", with the same " + strings.Join(same, ", ")
	}
	return line
}

// follow shows a run until it ends. Ctrl+C stops the run when it is mine, and
// only stops watching when it is not.
func follow(ctx context.Context, c *client, id int64, mine bool, s *screen) (*store.Run, error) {
	watch, leave := context.WithCancel(context.WithoutCancel(ctx))
	defer leave()
	stop := leave
	if mine {
		stop = func() { _ = c.Do(watch, http.MethodPost, fmt.Sprintf("/runs/%d/cancel", id), nil, nil) }
	}
	defer context.AfterFunc(ctx, stop)()
	on, began, end := s.event, func(app.Began) {}, func() {}
	if s.fancy {
		var run store.Run
		if err := c.Do(ctx, http.MethodGet, fmt.Sprintf("/runs/%d", id), nil, &run); err != nil {
			return nil, err
		}
		s.begin(run.Hosts, run.Steps)
		if run.State == store.Running && fancy(os.Stdin) {
			on, began, end = s.startLive(newLive(run, mine, stop))
		}
	}
	run, err := c.Watch(watch, fmt.Sprintf("/runs/%d/events", id), on, began)
	end()
	switch {
	case watch.Err() != nil && !mine:
		return nil, nil
	case err != nil:
		return nil, err
	case run.Summary == nil:
		return nil, errors.New("the program that was running this stopped without notice")
	}
	if s.write != nil {
		if err := s.write(execution{Run: *run, Results: s.keep}); err != nil {
			return nil, err
		}
	} else if !s.command || s.fancy { // a program only wants the output
		s.summary(run.Summary)
	}
	if n := run.Summary.Unsaved; n > 0 {
		aside().warn("%s of this execution could not be saved, as with a full disk, so not all that ran is here", count(n, "result"))
	}
	if !run.Summary.Well() {
		return run, errFailed
	}
	return run, nil
}
