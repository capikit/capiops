package cli

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"net/url"
	"os"
	"path"
	"slices"
	"strconv"
	"strings"

	"github.com/capikit/capiops/internal/api"
	"github.com/capikit/capiops/internal/app"
	"github.com/capikit/capiops/internal/project"
	"github.com/capikit/capiops/internal/store"
	"github.com/spf13/cobra"
)

func hostCmd(o *options) *cobra.Command {
	return thing("host", "The hosts in hosts.yaml", nil,
		&cobra.Command{
			Use: "list", Aliases: []string{"ls"}, Short: "List the hosts", Args: takes(),
			RunE: o.with(func(ctx context.Context, c *client, _ []string) error {
				hosts, err := c.hosts(ctx)
				if err != nil {
					return err
				}
				rows := [][]string{{"HOST", "ADDRESS", "GROUPS"}}
				for _, h := range hosts {
					rows = append(rows, []string{h.Name, address(h), strings.Join(h.Groups, ", ")})
				}
				return o.list(hosts, rows, "No hosts yet. Add one with `cops host create NAME ADDRESS`")
			}),
		},
		&cobra.Command{
			Use: "show NAME", Short: "Show a host, with what it gets from its groups", Args: takes("NAME"),
			ValidArgsFunction: o.hostNames(),
			RunE: o.with(func(ctx context.Context, c *client, args []string) error {
				hosts, err := c.hosts(ctx)
				if err != nil {
					return err
				}
				i := slices.IndexFunc(hosts, func(h api.Host) bool { return h.Name == args[0] })
				if i < 0 {
					return fmt.Errorf("unknown host %q", args[0])
				}
				h := hosts[i]
				if o.data() {
					return o.write(h)
				}
				rows := [][]string{{"name", h.Name}, {"address", address(h)}}
				if h.Key != "" {
					rows = append(rows, []string{"key", h.Key})
				}
				if len(h.Groups) > 0 {
					rows = append(rows, []string{"groups", strings.Join(h.Groups, ", ")})
				}
				for _, k := range slices.Sorted(maps.Keys(h.Vars)) {
					rows = append(rows, []string{"${{ " + k + " }}", h.Vars[k]})
				}
				for _, v := range project.HostValues {
					if x := h.Facts[v.Name]; x != "" {
						rows = append(rows, []string{"${{ host." + v.Name + " }}", x})
					}
				}
				if h.Read != nil {
					rows = append(rows, []string{"read", h.Read.Local().Format("2006-01-02 15:04")})
				} else {
					rows = append(rows, []string{"read", "never: any run on it shows its system here"})
				}
				showPairs(os.Stdout, o.pretty(), rows)
				return nil
			}),
		},
		hostCreateCmd(o),
		hostTrustCmd(o),
		&cobra.Command{
			Use: "edit", Short: "Open hosts.yaml in your editor", Args: takes(),
			RunE: o.with(func(ctx context.Context, c *client, _ []string) error {
				return c.edit(ctx, project.HostsFile, app.HostsTemplate, false)
			}),
		},
	)
}

func (c *client) hosts(ctx context.Context) (all []api.Host, err error) {
	return all, c.Do(ctx, http.MethodGet, "/hosts", nil, &all)
}

func address(h api.Host) string {
	addr := h.Address
	if h.User != "" {
		addr = h.User + "@" + addr
	}
	if h.Port != 0 {
		addr += fmt.Sprintf(":%d", h.Port)
	}
	return addr
}

func taskCmd(o *options) *cobra.Command {
	return thing("task", "The tasks of the project", nil,
		&cobra.Command{
			Use: "list", Aliases: []string{"ls"}, Short: "List the tasks", Args: takes(),
			RunE: o.with(func(ctx context.Context, c *client, _ []string) error {
				tasks, err := c.tasks(ctx)
				if err != nil {
					return err
				}
				rows := [][]string{{"TASK", "FILE", "HOSTS", "DESCRIPTION"}}
				for _, t := range tasks {
					about := t.Description
					if t.Error != "" {
						about = "has a mistake: " + t.Error
					}
					rows = append(rows, []string{t.Name, t.File, strings.Join(t.Hosts, ", "), about})
				}
				return o.list(tasks, rows, "No tasks yet. Make one with `cops task create NAME`")
			}),
		},
		&cobra.Command{
			Use: "show NAME", Short: "Print a task", Args: takes("NAME"), ValidArgsFunction: o.taskNames(),
			RunE: o.with(func(ctx context.Context, c *client, args []string) error {
				t, err := c.task(ctx, args[0])
				if err != nil {
					return err
				}
				var f api.File
				err = c.Do(ctx, http.MethodGet, filePath(t.File), nil, &f)
				if err != nil {
					return err
				}
				fmt.Print(only(f.Text, t.Line))
				return nil
			}),
		},
		taskCreateCmd(o),
		&cobra.Command{
			Use: "edit NAME", Short: "Open a task in your editor", Args: takes("NAME"), ValidArgsFunction: o.taskNames(),
			RunE: o.with(func(ctx context.Context, c *client, args []string) error {
				t, err := c.task(ctx, args[0])
				if err != nil {
					return err
				}
				return c.edit(ctx, t.File, "", false)
			}),
		},
	)
}

// only is the task that starts in a line, without the others of the file.
func only(text string, line int) string {
	lines := strings.SplitAfter(text, "\n")
	from := max(line-1, 0)
	for from > 0 && strings.HasPrefix(lines[from-1], "#") { // what is said about it
		from--
	}
	to := max(line, 1)
	for to < len(lines) && !strings.HasPrefix(lines[to], "- ") {
		to++
	}
	for to < len(lines) && to > line && (strings.HasPrefix(lines[to-1], "#") || strings.TrimSpace(lines[to-1]) == "") {
		to--
	}
	return strings.Join(lines[from:to], "")
}

func (c *client) tasks(ctx context.Context) (all []api.Task, err error) {
	return all, c.Do(ctx, http.MethodGet, "/tasks", nil, &all)
}

// task finds one by its name. By its file too, when that one has no name yet.
func (c *client) task(ctx context.Context, name string) (api.Task, error) {
	tasks, err := c.tasks(ctx)
	if err != nil {
		return api.Task{}, err
	}
	for _, t := range tasks {
		if t.Name == name || t.Name == "" && strings.TrimSuffix(path.Base(t.File), ".yaml") == name {
			return t, nil
		}
	}
	return api.Task{}, fmt.Errorf("there is no task %q: to start one, use `cops task create %s`", name, shown(name))
}

// shown is a name as it is typed in the shell.
func shown(name string) string {
	if strings.Contains(name, " ") {
		return `"` + name + `"`
	}
	return name
}

func moduleCmd(o *options) *cobra.Command {
	return thing("module", "The modules that tasks use", nil,
		&cobra.Command{
			Use: "list", Aliases: []string{"ls"}, Short: "List the modules, built-in and your own", Args: takes(),
			RunE: o.with(func(ctx context.Context, c *client, _ []string) error {
				all, err := c.modules(ctx)
				if err != nil {
					return err
				}
				rows := [][]string{{"MODULE", "FROM", "DESCRIPTION"}}
				for _, m := range all {
					rows = append(rows, []string{m.Name, map[bool]string{true: "built in", false: "yours"}[m.BuiltIn], m.Help})
				}
				return o.list(all, rows, "")
			}),
		},
		&cobra.Command{
			Use: "show NAME", Short: "Show the options of a module", Args: takes("NAME"), ValidArgsFunction: o.moduleNames(),
			RunE: o.with(func(ctx context.Context, c *client, args []string) error {
				all, err := c.modules(ctx)
				if err != nil {
					return err
				}
				for _, m := range all {
					if m.Name != args[0] {
						continue
					}
					if o.data() {
						return o.write(m)
					}
					fmt.Printf("%s: %s\n", o.paint(title, m.Name), m.Help)
					if len(m.Options) > 0 {
						fmt.Println()
						rows := [][]string{{"OPTION", "DESCRIPTION"}}
						for _, x := range m.Options {
							rows = append(rows, []string{x.Name, x.Help})
						}
						showTable(os.Stdout, o.pretty(), rows)
					}
					return nil
				}
				return fmt.Errorf("unknown module %q", args[0])
			}),
		},
	)
}

func (c *client) modules(ctx context.Context) (all []api.Module, err error) {
	return all, c.Do(ctx, http.MethodGet, "/modules", nil, &all)
}

func executionCmd(o *options) *cobra.Command {
	show := &cobra.Command{
		Use: "show [NUMBER]", Short: "Show an execution, live while it runs (default: the last one)", Args: takes("[NUMBER]"),
		ValidArgsFunction: o.runNumbers(false),
		RunE: o.with(func(ctx context.Context, c *client, args []string) error {
			var run store.Run
			if len(args) == 1 {
				if err := c.Do(ctx, http.MethodGet, "/runs/"+url.PathEscape(args[0]), nil, &run); err != nil {
					return err
				}
			} else {
				var last []store.Run
				if err := c.Do(ctx, http.MethodGet, "/runs?limit=1", nil, &last); err != nil {
					return err
				}
				if len(last) == 0 {
					return errors.New("nothing has run in this project yet")
				}
				run = last[0]
			}
			if o.data() {
				if run.State == store.Missed {
					return o.write(execution{Run: run, Results: []app.Event{}})
				}
				_, err := follow(ctx, c, run.ID, false, o.screen(true, false, run.Check))
				return err
			}
			by := run.Who()
			if by != "" {
				by = ", by " + by
			}
			fmt.Printf("Execution %d: %s, %s%s\n\n", run.ID, run.Task, run.Started.Local().Format("2006-01-02 15:04"), by)
			if run.State == store.Missed {
				fmt.Println("It did not run: " + run.Note)
				return nil
			}
			_, err := follow(ctx, c, run.ID, false, o.screen(o.verbose > 0 || run.Task == "exec", false, run.Check))
			return err
		}),
	}
	show.Flags().CountVarP(&o.verbose, "verbose", "v", "show the output of every step")
	return thing("execution", "What has run, or is running", []string{"history", "watch", "stop"},
		&cobra.Command{
			Use: "list", Aliases: []string{"ls"}, Short: "List the last executions", Args: takes(),
			RunE: o.with(o.listExecutions),
		},
		show,
		&cobra.Command{
			Use: "stop NUMBER", Short: "Stop an execution", Args: takes("NUMBER"),
			ValidArgsFunction: o.runNumbers(true),
			RunE: o.with(func(ctx context.Context, c *client, args []string) error {
				if _, err := strconv.ParseInt(args[0], 10, 64); err != nil {
					return errors.New("give the number of the execution, as in `cops execution list`")
				}
				return c.Do(ctx, http.MethodPost, "/runs/"+args[0]+"/cancel", nil, nil)
			}),
		},
	)
}

func (o *options) listExecutions(ctx context.Context, c *client, _ []string) error {
	var runs []store.Run
	if err := c.Do(ctx, http.MethodGet, "/runs", nil, &runs); err != nil {
		return err
	}
	rows := [][]string{{"NUMBER", "STARTED", "TASK", "HOSTS", "RESULT", "TIME"}}
	// Who ran it only matters where there are users.
	others := slices.ContainsFunc(runs, func(r store.Run) bool { return r.Who() != "" })
	if others {
		rows[0] = append(rows[0], "BY")
	}
	for _, r := range runs {
		name, took := r.Task, ""
		if r.Command != "" {
			name = "exec: " + r.Command
			if long := []rune(name); len(long) > 46 {
				name = string(long[:45]) + "…"
			}
		}
		if r.Check {
			name += " (check)"
		}
		result := result(r)
		if r.Summary != nil {
			took = short(r.Summary.Took)
		}
		row := []string{fmt.Sprint(r.ID), r.Started.Local().Format("2006-01-02 15:04"), name, fmt.Sprint(len(r.Hosts)), result, took}
		if others {
			row = append(row, r.Who())
		}
		rows = append(rows, row)
	}
	return o.list(runs, rows, "No executions yet. Run something with `cops exec all -- uptime`")
}

// result is how a run ended, in a few words.
func result(r store.Run) string {
	switch {
	case r.State == store.Missed:
		return "did not run"
	case r.State == store.Lost:
		return "stopped without notice"
	case r.Summary == nil:
		return "running"
	}
	n := r.Summary.Failed()
	if n == 0 {
		return "ok"
	}
	out := fmt.Sprintf("%d failed", n)
	if rest := r.Summary.NotRun(); rest > 0 {
		out += fmt.Sprintf(", %d not run", rest)
	}
	return out
}
