package cli

import (
	"cmp"
	"context"
	"fmt"
	"maps"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"charm.land/huh/v2"
	"github.com/capikit/capiops/internal/api"
	"github.com/capikit/capiops/internal/store"
	"github.com/capikit/capiops/internal/when"
	"github.com/spf13/cobra"
)

const whenHelp = "`when` it runs, like \"every day at 03:00\", in the time of the server"

var whens = []string{
	"every day at 03:00", "every weekday at 07:00", "every monday, friday at 08:30",
	"every month on day 1 at 04:00", "every 15 minutes", "every 2 hours",
}

func scheduleCmd(o *options) *cobra.Command {
	var (
		task, at    string
		on, vars    []string
		always      bool
		pause, back bool
		reason      string
	)
	flags := func(c *cobra.Command) *cobra.Command {
		c.Flags().StringVar(&task, "task", "", "the `task` that it runs")
		c.Flags().StringVar(&at, "when", "", whenHelp)
		c.Flags().Var(hostList{&on}, "on", "`hosts` or groups, instead of the task's own")
		c.Flags().StringArrayVar(&vars, "var", nil, "a variable, as `name=value` (can be repeated)")
		c.Flags().StringVar(&reason, "reason", "", "why, for who approves it, as a `text`: only on protected hosts (see cops approval)")
		_ = c.RegisterFlagCompletionFunc("task", o.taskNames(false))
		_ = c.RegisterFlagCompletionFunc("when", cobra.FixedCompletions(whens, noFiles))
		_ = c.RegisterFlagCompletionFunc("on", o.targets())
		return c
	}
	edit := flags(&cobra.Command{
		Use: "edit NAME", Short: "Change a schedule, or pause it", Args: takes("NAME"),
		ValidArgsFunction: o.scheduleNames(),
		Example:           "  cops schedule edit nightly --when \"every day at 04:30\"\n  cops schedule edit nightly --pause\n  cops schedule edit nightly --resume",
		RunE: o.there(o.with, func(ctx context.Context, c *client, args []string) error {
			x, err := c.schedule(ctx, args[0])
			if err != nil {
				return err
			}
			if task == "" && at == "" && len(on)+len(vars) == 0 && !always && !pause && !back {
				return fmt.Errorf("say what changes: --when, --task, --on, --var, --pause or --resume")
			}
			in := api.Schedule{Task: x.Task, When: x.When, Hosts: x.Hosts, Vars: x.Vars, Paused: (x.Paused || pause) && !back, Reason: reason}
			if task != "" {
				in.Task = task
			}
			if at != "" {
				in.When = at
			}
			if len(on) > 0 {
				in.Hosts = on
			}
			if always {
				in.Hosts = nil
			}
			some, err := varsOf(vars)
			if err != nil {
				return err
			}
			if in.Vars == nil {
				in.Vars = map[string]string{}
			}
			for k, v := range some {
				if in.Vars[k] = v; v == "" {
					delete(in.Vars, k)
				}
			}
			if err := c.Do(ctx, http.MethodPut, "/schedules/"+url.PathEscape(x.Name), in, nil); err != nil {
				return err
			}
			return c.sayNext(ctx, x.Name, "changed")
		}),
	})
	edit.Flags().Lookup("var").Usage = "a variable, as `name=value` (can be repeated). Without a value, it is taken out"
	edit.Flags().BoolVar(&always, "task-hosts", false, "go back to the hosts that the task says")
	edit.Flags().BoolVar(&pause, "pause", false, "keep it, but do not run it")
	edit.Flags().BoolVar(&back, "resume", false, "run it again, from the next time on")
	edit.MarkFlagsMutuallyExclusive("pause", "resume")
	edit.MarkFlagsMutuallyExclusive("on", "task-hosts")

	return thing("schedule", "Tasks that a server runs by itself, at the time that you say", []string{"cron", "timer"},
		&cobra.Command{
			Use: "list", Aliases: []string{"ls"}, Short: "List the schedules, with the next time of each one", Args: takes(),
			RunE: o.there(o.with, func(ctx context.Context, c *client, _ []string) error {
				all, err := c.schedules(ctx)
				if err != nil {
					return err
				}
				rows := [][]string{{"NAME", "TASK", "WHEN", "NEXT", "LAST"}}
				for _, x := range all {
					last := "never"
					if x.Last != nil {
						last = result(*x.Last) + ", " + x.Last.Started.Local().Format("2006-01-02 15:04")
					}
					rows = append(rows, []string{x.Name, x.Task, x.When, nextOf(x), last})
				}
				return o.list(all, rows, "No schedules yet. Make one with `cops schedule create NAME`")
			}),
		},
		&cobra.Command{
			Use: "show NAME", Short: "Show a schedule", Args: takes("NAME"),
			ValidArgsFunction: o.scheduleNames(),
			RunE: o.there(o.with, func(ctx context.Context, c *client, args []string) error {
				x, err := c.schedule(ctx, args[0])
				if err != nil {
					return err
				}
				on := "the ones of the task"
				if len(x.Hosts) > 0 {
					on = strings.Join(x.Hosts, ", ")
				}
				rows := [][]string{{"name", x.Name}, {"task", x.Task}, {"when", x.When}, {"hosts", on}, {"next", nextOf(x)}}
				for _, k := range slices.Sorted(maps.Keys(x.Vars)) {
					rows = append(rows, []string{"var " + k, x.Vars[k]})
				}
				if x.Approval != nil {
					rows = append(rows, []string{"approval", fmt.Sprintf("%s, request %d", x.Approval.State, x.Approval.ID)})
				}
				if x.Last != nil {
					rows = append(rows, []string{"last", fmt.Sprintf("%s, %s, execution %d", result(*x.Last), x.Last.Started.Local().Format("2006-01-02 15:04"), x.Last.ID)})
					if x.Last.Note != "" {
						rows = append(rows, []string{"why", x.Last.Note})
					}
				}
				if o.data() {
					return o.write(x)
				}
				o.say().fields(rows)
				return nil
			}),
		},
		flags(&cobra.Command{
			Use: "create NAME", Short: "Make a schedule", Args: takes("NAME"),
			Example: "  cops schedule create nightly --task backup --when \"every day at 03:00\"\n  cops schedule create cleaning --task clean --when \"every sunday at 05:00\" --on web --var days=30\n  cops schedule create check --task health --when \"*/20 8-18 * * mon-fri\"",
			RunE: o.there(o.with, func(ctx context.Context, c *client, args []string) error {
				if err := c.askSchedule(ctx, &task, &at); err != nil {
					return err
				}
				some, err := varsOf(vars)
				if err != nil {
					return err
				}
				if err := c.Do(ctx, http.MethodPost, "/schedules", api.Schedule{Name: args[0], Task: task, When: at, Hosts: on, Vars: some, Reason: reason}, nil); err != nil {
					return err
				}
				return c.sayNext(ctx, args[0], "created")
			}),
		}),
		edit,
		&cobra.Command{
			Use: "delete NAME", Aliases: []string{"rm"}, Short: "Delete a schedule", Args: takes("NAME"),
			ValidArgsFunction: o.scheduleNames(),
			RunE: o.there(o.with, func(ctx context.Context, c *client, args []string) error {
				if interactive() {
					ok, err := confirm("Delete "+args[0]+"?", "What it ran stays in the history.", "Delete")
					if err != nil || !ok {
						return cmp.Or(err, errUnchanged)
					}
				}
				if err := c.Do(ctx, http.MethodDelete, "/schedules/"+url.PathEscape(args[0]), nil, nil); err != nil {
					return err
				}
				o.say().done("Schedule "+args[0]+" deleted", "")
				return o.result(outcome{Kind: "schedule", Name: args[0], Result: "deleted"})
			}),
		},
	)
}

// askSchedule asks for what was not said, when there is somebody to answer.
func (c *client) askSchedule(ctx context.Context, task, at *string) error {
	if *task == "" {
		if !interactive() {
			return fmt.Errorf("say what it runs: --task NAME")
		}
		all, err := c.tasks(ctx)
		if err != nil {
			return err
		}
		var names []string
		for _, t := range all {
			if t.Name != "" && t.Error == "" {
				names = append(names, item(t.Name, t.Description))
			}
		}
		if len(names) == 0 {
			return fmt.Errorf("there is no task to run yet: `cops task create NAME`")
		}
		if err := ask(huh.NewSelect[string]().Title("Which task?").Options(choices(names)...).Value(task)); err != nil {
			return err
		}
	}
	if *at == "" {
		if !interactive() {
			return fmt.Errorf(`say when it runs: --when "every day at 03:00"`)
		}
		return ask(huh.NewInput().Title("When?").Description("In the time of the server. Like: " + strings.Join(whens[:5], "; ")).
			Placeholder(whens[0]).Suggestions(whens).Value(at).
			Validate(func(s string) error { _, err := when.Parse(s); return err }))
	}
	return nil
}

func (c *client) schedules(ctx context.Context) (all []store.Schedule, err error) {
	return all, c.Do(ctx, http.MethodGet, "/schedules", nil, &all)
}

func (c *client) schedule(ctx context.Context, name string) (store.Schedule, error) {
	all, err := c.schedules(ctx)
	if err != nil {
		return store.Schedule{}, err
	}
	i := slices.IndexFunc(all, func(x store.Schedule) bool { return x.Name == name })
	if i < 0 {
		return store.Schedule{}, fmt.Errorf("unknown schedule %q", name)
	}
	return all[i], nil
}

// sayNext is how somebody sees at once that the time was understood.
func (c *client) sayNext(ctx context.Context, name, result string) error {
	x, err := c.schedule(ctx, name)
	if err != nil {
		return err
	}
	s := c.say()
	s.done("Schedule "+name+" saved", "")
	switch {
	case x.Paused:
		s.text("It is paused. To run it again: `cops schedule edit %s --resume`", name)
	case x.Approval != nil && x.Approval.State == store.Waiting:
		s.text("It does not run before an admin approves it, because it reaches protected hosts.\nTo approve it: `cops approval approve %d`", x.Approval.ID)
	default:
		s.text("It runs %s %s. The next time: %s", x.Task, x.When, nextOf(x))
	}
	return c.o.result(outcome{Kind: "schedule", Name: name, Result: result, Detail: x})
}

// nextOf is in the time of who reads. The one of the server is also there when
// it is not the same.
func nextOf(x store.Schedule) string {
	if x.Next == nil {
		return "paused"
	}
	here := x.Next.Local()
	out := here.Format("2006-01-02 15:04")
	_, there := x.Next.Zone()
	if _, mine := here.Zone(); there != mine {
		out += x.Next.Format(" (15:04 in the server)")
	}
	if x.Approval != nil && x.Approval.State == store.Waiting {
		out += ", if it is approved"
	}
	return out
}

func varsOf(all []string) (map[string]string, error) {
	out := map[string]string{}
	for _, kv := range all {
		k, v, ok := strings.Cut(kv, "=")
		if !ok {
			return nil, fmt.Errorf("--var %q: write it as name=value", kv)
		}
		out[k] = v
	}
	return out, nil
}

func (o *options) scheduleNames() complete {
	return first(o.names(func(ctx context.Context, c *client, _ []string, _ string) (out []string) {
		all, _ := c.schedules(ctx)
		for _, x := range all {
			out = append(out, item(x.Name, x.Task+", "+x.When))
		}
		return out
	}))
}
