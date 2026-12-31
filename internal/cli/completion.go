package cli

import (
	"cmp"
	"context"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/capikit/capiops/internal/api"
	"github.com/capikit/capiops/internal/app"
	"github.com/capikit/capiops/internal/project"
	"github.com/capikit/capiops/internal/secret"
	"github.com/capikit/capiops/internal/store"
	"github.com/spf13/cobra"
)

const (
	noFiles = cobra.ShellCompDirectiveNoFileComp
	noSpace = cobra.ShellCompDirectiveNoFileComp | cobra.ShellCompDirectiveNoSpace
)

func completionCmd() *cobra.Command {
	return &cobra.Command{
		Use: "completion [bash|zsh|fish]", Short: "Turn on Tab: it completes commands, hosts, tasks and secrets",
		Long: `Print the script that lets Tab complete the commands and the names of your project.

In zsh, put this at the end of ~/.zshrc:

  source <(cops completion zsh)

In bash, put this at the end of ~/.bashrc (needs the package bash-completion):

  source <(cops completion bash)

In fish, run this once:

  cops completion fish > ~/.config/fish/completions/cops.fish

Then open a new terminal.`,
		Args:      takes("[bash|zsh|fish]"),
		ValidArgs: []string{"bash", "zsh", "fish"},
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 {
				return cmd.Help()
			}
			out, root := cmd.OutOrStdout(), cmd.Root()
			switch args[0] {
			case "bash":
				return root.GenBashCompletionV2(out, true)
			case "zsh":
				return root.GenZshCompletion(out)
			case "fish":
				return root.GenFishCompletion(out, true)
			}
			return fmt.Errorf("unknown shell %q: use bash, zsh or fish", args[0])
		},
	}
}

func (o *options) hostNames() complete {
	return first(o.names(func(ctx context.Context, c *client, _ []string, _ string) (out []string) {
		all, _ := c.hosts(ctx)
		for _, h := range all {
			out = append(out, item(h.Name, address(h)))
		}
		return out
	}))
}

type complete = func(*cobra.Command, []string, string) ([]string, cobra.ShellCompDirective)

// names asks the API of the project. Without a project, or with a broken file,
// Tab just has nothing to offer.
func (o *options) names(ask func(ctx context.Context, c *client, args []string, typed string) []string) complete {
	return o.offer(o.inside, ask)
}

// common is the same for what is of all projects.
func (o *options) common(ask func(ctx context.Context, c *client, args []string, typed string) []string) complete {
	return o.offer(o.outside, ask)
}

func (o *options) offer(open func(action) func(*cobra.Command, []string) error, ask func(ctx context.Context, c *client, args []string, typed string) []string) complete {
	return func(cmd *cobra.Command, args []string, typed string) (out []string, _ cobra.ShellCompDirective) {
		defer func(q bool) { o.quiet = q }(o.quiet)
		o.quiet = true
		_ = open(func(ctx context.Context, c *client, args []string) error {
			ctx, cancel := context.WithTimeout(ctx, 3*time.Second) // of the network
			defer cancel()
			out = ask(ctx, c, args, typed)
			return nil
		})(cmd, args)
		return out, noFiles
	}
}

// first is for commands that take a name only as their first argument.
func first(f complete) complete {
	return func(cmd *cobra.Command, args []string, typed string) ([]string, cobra.ShellCompDirective) {
		if len(args) > 0 {
			return nil, noFiles
		}
		return f(cmd, args, typed)
	}
}

func item(name, about string) string {
	about, _, _ = strings.Cut(about, "\n")
	return cobra.CompletionWithDesc(name, about)
}

// taskNames can leave out the ones that an operator was not given.
func (o *options) taskNames(toRun bool) complete {
	return first(o.names(func(ctx context.Context, c *client, _ []string, _ string) (out []string) {
		var tasks []api.Task
		_ = c.Do(ctx, http.MethodGet, "/tasks", nil, &tasks)
		for _, t := range tasks {
			if t.Name == "" || toRun && t.NotGiven {
				continue
			}
			out = append(out, item(t.Name, aboutTask(t)))
		}
		return out
	}))
}

func aboutTask(t api.Task) string { return cmp.Or(t.Description, strings.Join(t.Hosts, ", ")) }

// taskLists completes a list with commas, as targets does.
func (o *options) taskLists() complete {
	list := o.names(func(ctx context.Context, c *client, _ []string, typed string) (out []string) {
		tasks, _ := c.tasks(ctx)
		before := typed[:strings.LastIndex(typed, ",")+1]
		used := strings.Split(before, ",")
		if before == "" && len(tasks) > 0 {
			out = append(out, item(app.All, "every task, also the ones made later"))
		}
		for _, t := range tasks {
			if t.Name != "" && t.Name != app.All && !slices.Contains(used, t.Name) {
				out = append(out, item(before+t.Name, aboutTask(t)))
			}
		}
		return out
	})
	return func(cmd *cobra.Command, args []string, typed string) ([]string, cobra.ShellCompDirective) {
		out, _ := list(cmd, args, typed)
		return out, noFiles
	}
}

// targets completes a list with commas: "web1,we" offers "web1,web2".
func (o *options) targets() complete {
	list := o.names(func(ctx context.Context, c *client, _ []string, typed string) (out []string) {
		var hosts []project.Host
		_ = c.Do(ctx, http.MethodGet, "/hosts", nil, &hosts)
		before := typed[:strings.LastIndexAny(typed, ",+")+1]
		used := strings.Split(before, ",")
		if strings.HasSuffix(before, "+") { // what counts is this combination
			used = strings.Split(used[len(used)-1], "+")
		}
		add := func(name, about string) {
			if !slices.Contains(used, name) {
				out = append(out, item(before+name, about))
			}
		}
		if before == "" && len(hosts) > 0 {
			add("all", "every host")
		}
		groups := map[string]int{}
		for _, h := range hosts {
			for _, g := range h.Groups {
				groups[g]++
			}
		}
		if _, group := groups[project.Here]; c.at == nil && !strings.HasSuffix(before, "+") && !group &&
			!slices.ContainsFunc(hosts, func(h project.Host) bool { return h.Name == project.Here }) {
			add(project.Here, "this computer, without SSH")
		}
		for g, n := range groups {
			add(g, fmt.Sprintf("group of %d", n))
		}
		for _, h := range hosts {
			add(h.Name, h.Address)
		}
		return out
	})
	return func(cmd *cobra.Command, args []string, typed string) ([]string, cobra.ShellCompDirective) {
		out, _ := list(cmd, args, typed)
		return out, noFiles
	}
}

// taskVars offers the variables of the task that was already typed.
func (o *options) taskVars() complete {
	list := o.names(func(ctx context.Context, c *client, args []string, _ string) (out []string) {
		var tasks []api.Task
		_ = c.Do(ctx, http.MethodGet, "/tasks", nil, &tasks)
		for _, t := range tasks {
			if len(args) > 0 && t.Name == args[0] {
				for name, value := range t.Vars {
					about := "now: " + value
					if slices.Contains(t.Needs, name) {
						about = "required"
					}
					out = append(out, item(name+"=", about))
				}
			}
		}
		return out
	})
	return func(cmd *cobra.Command, args []string, typed string) ([]string, cobra.ShellCompDirective) {
		out, _ := list(cmd, args, typed)
		return out, noSpace
	}
}

func (o *options) secretNames() complete {
	return first(o.names(func(ctx context.Context, c *client, _ []string, _ string) (out []string) {
		secrets, _ := c.allSecrets(ctx)
		for _, s := range secrets {
			out = append(out, item(s.Name, cmp.Or(s.Description, string(s.Kind))))
		}
		return out
	}))
}

// credentials are the secrets that open a host.
func (o *options) credentials() complete {
	return o.names(func(ctx context.Context, c *client, _ []string, _ string) (out []string) {
		secrets, _ := c.allSecrets(ctx)
		for _, s := range secrets {
			if s.About().ForAccess() == nil {
				out = append(out, item(s.Name, strings.TrimSpace(string(s.Kind)+" "+s.Fields[secret.User])))
			}
		}
		return out
	})
}

func (o *options) runNumbers(running bool) complete {
	return first(o.names(func(ctx context.Context, c *client, _ []string, _ string) (out []string) {
		var runs []store.Run
		if running {
			runs, _ = c.running(ctx)
		} else {
			_ = c.Do(ctx, http.MethodGet, "/runs", nil, &runs)
		}
		for _, r := range runs {
			out = append(out, item(fmt.Sprint(r.ID), r.Task+", "+r.Started.Local().Format("2006-01-02 15:04")))
		}
		return out
	}))
}

var addresses = []string{item("0.0.0.0:7070", "also on the local network"), item("127.0.0.1:7070", "only on this computer")}

// settingNames completes the name, and then the value.
func (o *options) settingNames(values bool) complete {
	return o.offer(o.anywhere, func(ctx context.Context, c *client, args []string, _ string) (out []string) {
		all, _ := c.settings(ctx)
		for _, s := range all {
			switch {
			case len(args) == 0:
				out = append(out, item(s.Name, s.Help))
			case !values || len(args) > 1 || s.Name != args[0]:
			case s.Name == "listen":
				out = addresses
			case s.Values != nil:
				out = s.Values
			case s.Value != "":
				out = append(out, item(s.Value, "current value"))
			}
		}
		return out
	})
}
