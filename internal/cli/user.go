package cli

import (
	"cmp"
	"context"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"charm.land/huh/v2"
	"github.com/capikit/capiops/internal/api"
	"github.com/capikit/capiops/internal/app"
	"github.com/capikit/capiops/internal/store"
	"github.com/spf13/cobra"
)

var roleHelp = []string{
	"viewer\tsees the hosts, the tasks and what has run",
	"operator\talso runs the tasks that exist, all or some, where you say",
	"admin\tdoes everything, like you",
}

func userCmd(o *options) *cobra.Command {
	var (
		role string
		all  bool
	)
	var on, tasks []string
	flags := func(c *cobra.Command) *cobra.Command {
		c.Flags().StringVar(&role, "role", "", "viewer, operator or admin")
		c.Flags().Var(hostList{&on}, "on", "where an operator can run: `hosts`, groups or all, with commas")
		c.Flags().Var(taskList{&tasks}, "tasks", "which `tasks` an operator can run, with commas, or all (default: all)")
		c.Flags().BoolVar(&all, "all-projects", false, "in every project, also in the ones that you create later")
		_ = c.RegisterFlagCompletionFunc("role", cobra.FixedCompletions(roleHelp, noFiles))
		_ = c.RegisterFlagCompletionFunc("on", o.targets())
		_ = c.RegisterFlagCompletionFunc("tasks", o.taskLists())
		return c
	}
	remove := false
	editFlags := func(c *cobra.Command) *cobra.Command {
		c.Flags().BoolVar(&remove, "no-access", false, "they do not see the project anymore")
		return flags(c)
	}
	// Without the project, it is the one that the other commands would use.
	where := func(ctx context.Context, c *client) (string, error) {
		if all {
			return app.All, nil
		}
		return o.pick(ctx, c)
	}
	return thing("user", "Who else can use the server, and what they can do", []string{"role", "token"},
		&cobra.Command{
			Use: "list", Aliases: []string{"ls"}, Short: "List the users", Args: takes(),
			RunE: o.there(o.above, func(ctx context.Context, c *client, _ []string) error {
				users, err := c.users(ctx)
				if err != nil {
					return err
				}
				rows := [][]string{{"NAME", "PROJECT", "ROLE", "RUNS ON", "TASKS", "LAST USED"}}
				for _, u := range users {
					name, used := u.Name, lastUsed(u.Used)
					for _, a := range u.Access {
						rows = append(rows, []string{name, a.Project, a.Role, places(a), given(a), used})
						name, used = "", ""
					}
				}
				return o.list(users, rows, "No users yet. Make one with `cops user create NAME`")
			}),
		},
		flags(&cobra.Command{
			Use: "create NAME", Short: "Create a user, for a person or a device, and show their token", Args: takes("NAME"),
			Example: "  cops user create phone --role admin --all-projects\n  cops user create maria --project web-shop --role operator --on web\n  cops user create joao --project web-shop --role operator --on web --tasks restart-nginx,check-disk",
			RunE: o.there(o.above, func(ctx context.Context, c *client, args []string) error {
				in, err := where(ctx, c)
				if err != nil {
					return err
				}
				if role == "" {
					if !interactive() {
						return fmt.Errorf("say what %s can do: --role viewer, operator or admin", args[0])
					}
					if err := ask(huh.NewSelect[string]().Title("What can " + args[0] + " do in " + in + "?").Options(choices(roleHelp)...).Value(&role)); err != nil {
						return err
					}
				}
				var out api.Token
				if err := c.home.Do(ctx, http.MethodPost, "/users", api.User{Name: args[0], Access: []store.Access{{Project: in, Role: role, On: anywhere(all, role, on), Tasks: tasks}}}, &out); err != nil {
					return err
				}
				return c.showToken("created", args[0], out.Token)
			}),
		}),
		editFlags(&cobra.Command{
			Use: "edit NAME", Short: "Change what a user can do in a project", Args: takes("NAME"),
			ValidArgsFunction: o.userNames(),
			Example:           "  cops user edit maria --on web,db\n  cops user edit maria --tasks restart-nginx,check-disk\n  cops user edit maria --tasks all\n  cops user edit maria --project web-shop --role viewer\n  cops user edit maria --project web-shop --no-access",
			RunE: o.there(o.above, func(ctx context.Context, c *client, args []string) error {
				if role == "" && len(on) == 0 && len(tasks) == 0 && !remove {
					return fmt.Errorf("say what changes: --role, --on, --tasks or --no-access")
				}
				in, err := where(ctx, c)
				if err != nil {
					return err
				}
				users, err := c.users(ctx)
				if err != nil {
					return err
				}
				i := slices.IndexFunc(users, func(u store.User) bool { return u.Name == args[0] })
				if i < 0 {
					return fmt.Errorf("unknown user %q", args[0])
				}
				access := users[i].Access
				now := store.Access{Project: in}
				access = slices.DeleteFunc(access, func(a store.Access) bool {
					if a.Project == in {
						now = a
					}
					return a.Project == in
				})
				if remove {
					if len(access) == 0 {
						return fmt.Errorf("that is all that %s has. To take them out: `cops user delete %s`", args[0], args[0])
					}
				} else {
					now.Role = cmp.Or(role, now.Role)
					switch {
					case len(on) > 0:
						now.On = on
					case app.Role(now.Role) != app.Operator:
						now.On = nil
					default:
						now.On = anywhere(all, now.Role, now.On)
					}
					if len(tasks) > 0 || app.Role(now.Role) != app.Operator {
						now.Tasks = tasks
					}
					access = append(access, now)
				}
				if err := c.home.Do(ctx, http.MethodPut, "/users/"+url.PathEscape(args[0]), api.User{Access: access}, nil); err != nil {
					return err
				}
				o.say().done("User "+args[0]+" changed", "in "+in)
				return o.result(outcome{Kind: "user", Name: args[0], Result: "changed", Detail: access})
			}),
		}),
		&cobra.Command{
			Use: "token NAME", Short: "Give a user another token, and all of their keys before stop working", Args: takes("NAME"),
			ValidArgsFunction: o.userNames(),
			RunE: o.there(o.above, func(ctx context.Context, c *client, args []string) error {
				var out api.Token
				if err := c.home.Do(ctx, http.MethodPost, "/users/"+url.PathEscape(args[0])+"/token", nil, &out); err != nil {
					return err
				}
				return c.showToken("has another token", args[0], out.Token)
			}),
		},
		&cobra.Command{
			Use: "delete NAME", Aliases: []string{"rm"}, Short: "Delete a user, whose keys stop working at once", Args: takes("NAME"),
			ValidArgsFunction: o.userNames(),
			RunE: o.there(o.above, func(ctx context.Context, c *client, args []string) error {
				if interactive() {
					ok, err := confirm("Delete "+args[0]+"?", "Their keys stop working at once. What they ran stays in the history.", "Delete")
					if err != nil || !ok {
						return cmp.Or(err, errUnchanged)
					}
				}
				if err := c.home.Do(ctx, http.MethodDelete, "/users/"+url.PathEscape(args[0]), nil, nil); err != nil {
					return err
				}
				o.say().done("User "+args[0]+" deleted", "their keys do not work anymore")
				return o.result(outcome{Kind: "user", Name: args[0], Result: "deleted"})
			}),
		},
	)
}

func lastUsed(at *time.Time) string {
	if at == nil {
		return "never"
	}
	return at.Local().Format("2006-01-02 15:04")
}

// anywhere is where an operator of all projects runs, since there is no choice.
func anywhere(all bool, role string, on []string) []string {
	if all && app.Role(role) == app.Operator && len(on) == 0 {
		return []string{"all"}
	}
	return on
}

func places(a store.Access) string {
	switch app.Role(a.Role) {
	case app.Admin:
		return "all"
	case app.Operator:
		return strings.Join(a.On, ", ")
	}
	return "-"
}

func given(a store.Access) string {
	switch app.Role(a.Role) {
	case app.Admin:
		return "all"
	case app.Operator:
		return strings.Join(a.Tasks, ", ")
	}
	return "-"
}

func (c *client) users(ctx context.Context) (out []store.User, err error) {
	return out, c.home.Do(ctx, http.MethodGet, "/users", nil, &out)
}

func (c *client) showToken(result, name, token string) error {
	s := c.say()
	s.done("User "+name+" "+result, "")
	s.value("Their token, which is not shown again:", token)
	s.value("Their link:", c.at.Server+"/#token="+token)
	return nil
}

func (o *options) userNames() complete {
	return first(o.common(func(ctx context.Context, c *client, _ []string, _ string) (out []string) {
		users, _ := c.users(ctx)
		for _, u := range users {
			out = append(out, item(u.Name, count(len(u.Access), "project")))
		}
		return out
	}))
}
