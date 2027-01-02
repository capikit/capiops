package cli

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"charm.land/huh/v2"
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
		role  string
		all   bool
		vault *bool // nil when nobody said it
	)
	var on, tasks []string
	flags := func(c *cobra.Command) *cobra.Command {
		c.Flags().StringVar(&role, "role", "", "viewer, operator or admin")
		c.Flags().Var(hostList{&on}, "on", "where an operator can run: `hosts`, groups or all, with commas")
		c.Flags().Var(taskList{&tasks}, "tasks", "which `tasks` an operator can run, with commas, or all (default: all)")
		c.Flags().BoolVar(&all, "all-projects", false, "in every project, also in the ones that you create later")
		c.Flags().Var(perhaps{&vault}, "vault", "a viewer or an operator also looks after the secrets, without seeing a value. --vault=false takes it back")
		c.Flags().Lookup("vault").NoOptDefVal = "true"
		_ = c.RegisterFlagCompletionFunc("role", cobra.FixedCompletions(roleHelp, noFiles))
		_ = c.RegisterFlagCompletionFunc("on", o.targets())
		_ = c.RegisterFlagCompletionFunc("tasks", o.taskLists())
		return c
	}
	var who store.Profile // nil is what nobody said
	called := func(c *cobra.Command) *cobra.Command {
		c.Flags().Var(optional{&who.FullName}, "full-name", "how the pages call them, as in \"Ana Souza\"")
		c.Flags().Var(optional{&who.Email}, "email", "to sign in with it too, instead of the username")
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
	return thing("user", "Who else can use the server, and what they can do", []string{"role", "invite", "invitation"},
		&cobra.Command{
			Use: "list", Aliases: []string{"ls"}, Short: "List the users", Args: takes(),
			RunE: o.there(o.above, func(ctx context.Context, c *client, _ []string) error {
				users, err := c.api.Users(ctx)
				if err != nil {
					return err
				}
				rows := [][]string{{"USER", "FULL NAME", "PROJECT", "ROLE", "RUNS ON", "TASKS", "VAULT", "PASSWORD", "LAST USED"}}
				for _, u := range users {
					if u.Owner {
						rows = append(rows, []string{u.Name, cmp.Or(u.FullName, "-"), "all", "owner", "all", "all", "yes", hasPassword(u), lastUsed(u.Used)})
						continue
					}
					name, full, password, used := u.Name, cmp.Or(u.FullName, "-"), hasPassword(u), lastUsed(u.Used)
					for _, a := range u.Access {
						rows = append(rows, []string{name, full, a.Project, a.Role, places(a), given(a), looksAfter(a), password, used})
						name, full, password, used = "", "", "", ""
					}
				}
				return o.list(users, rows, "No users yet. Make one with `cops user create NAME`")
			}),
		},
		called(flags(&cobra.Command{
			Use: "create NAME", Short: "Create a user, and show the code of their invitation", Args: takes("NAME"),
			Long:    "Create a user, and show an invitation for them: an address and a code. They open the address,\nchoose \"I have a code\", and choose a password that only they know. The code is good for 3 days, and\nonly once. For another one: `cops user invite NAME`\n\nFor a program, make a key: `cops key create NAME`",
			Example: "  cops user create ana --full-name \"Ana Souza\" --email ana@example.com --role admin --all-projects\n  cops user create maria --project web-shop --role operator --on web\n  cops user create joao --project web-shop --role operator --on web --tasks restart-nginx,check-disk\n  cops user create rita --project web-shop --role viewer --vault",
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
				out, err := c.api.AddUser(ctx, store.User{Name: args[0], FullName: said(who.FullName), Email: said(who.Email), Access: []store.Access{{Project: in, Role: role, On: anywhere(all, role, on), Tasks: tasks, Vault: vault}}})
				if err != nil {
					return err
				}
				return c.showCode("User "+args[0]+" created", args[0], out)
			}),
		})),
		called(editFlags(&cobra.Command{
			Use: "edit NAME", Short: "Change what a user can do in a project, their full name or their e-mail", Args: takes("NAME"),
			ValidArgsFunction: o.userNames(),
			Example:           "  cops user edit maria --full-name \"Maria Silva\" --email maria@example.com\n  cops user edit maria --on web,db\n  cops user edit maria --tasks restart-nginx,check-disk\n  cops user edit maria --tasks all\n  cops user edit maria --vault\n  cops user edit maria --vault=false\n  cops user edit maria --project web-shop --role viewer\n  cops user edit maria --project web-shop --no-access",
			RunE: o.there(o.above, func(ctx context.Context, c *client, args []string) error {
				access := role != "" || len(on) > 0 || len(tasks) > 0 || remove || vault != nil
				if !access && who == (store.Profile{}) {
					return fmt.Errorf("say what changes: --full-name, --email, --role, --on, --tasks, --vault or --no-access")
				}
				if who != (store.Profile{}) {
					if err := c.api.EditProfile(ctx, args[0], who); err != nil {
						return err
					}
				}
				if !access {
					o.say().done("User "+args[0]+" changed", "")
					return o.result(outcome{Kind: "user", Name: args[0], Result: "changed", Detail: who})
				}
				in, err := where(ctx, c)
				if err != nil {
					return err
				}
				users, err := c.api.Users(ctx)
				if err != nil {
					return err
				}
				i := slices.IndexFunc(users, func(u store.User) bool { return u.Name == args[0] })
				if i < 0 {
					return fmt.Errorf("unknown user %q", args[0])
				}
				given := users[i].Access
				now := store.Access{Project: in}
				given = slices.DeleteFunc(given, func(a store.Access) bool {
					if a.Project == in {
						now = a
					}
					return a.Project == in
				})
				if remove {
					if len(given) == 0 {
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
					if vault != nil {
						now.Vault = vault
					} else if app.Role(now.Role) == app.Admin {
						now.Vault = nil
					}
					given = append(given, now)
				}
				if err := c.api.EditUser(ctx, store.User{Name: args[0], Access: given}); err != nil {
					return err
				}
				o.say().done("User "+args[0]+" changed", "in "+in)
				return o.result(outcome{Kind: "user", Name: args[0], Result: "changed", Detail: given})
			}),
		})),
		&cobra.Command{
			Use: "invite NAME", Short: "Invite a user again, who lost the password or the code", Args: takes("NAME"),
			Long:              "Show another invitation for a user who lost the password, or the code of the first one. If they\nhad a password, it stops working now, with all of their keys and browsers.\n\nThe owner of the server gets a code only there: `sudo cops server setup`",
			ValidArgsFunction: o.userNames(),
			RunE: o.there(o.above, func(ctx context.Context, c *client, args []string) error {
				out, err := c.api.Invite(ctx, args[0])
				if err != nil {
					return err
				}
				return c.showCode("User "+args[0]+" has another invitation", args[0], out)
			}),
		},
		&cobra.Command{
			Use: "delete NAME", Aliases: []string{"rm"}, Short: "Delete a user, who is out at once", Args: takes("NAME"),
			ValidArgsFunction: o.userNames(),
			RunE: o.there(o.above, func(ctx context.Context, c *client, args []string) error {
				if interactive() {
					ok, err := confirm("Delete "+args[0]+"?", "Their password and their keys stop working at once. What they ran stays in the history.", "Delete")
					if err != nil || !ok {
						return cmp.Or(err, errUnchanged)
					}
				}
				if err := c.api.DeleteUser(ctx, args[0]); err != nil {
					return err
				}
				o.say().done("User "+args[0]+" deleted", "their password and their keys do not work anymore")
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

func looksAfter(a store.Access) string {
	if app.Role(a.Role) == app.Admin || a.KeepsVault() {
		return "yes"
	}
	return "-"
}

// optional is a text that can also not be said, which is not the same as empty.
type optional struct{ to **string }

func (t optional) Type() string { return "string" }

func (t optional) String() string {
	if t.to == nil {
		return ""
	}
	return said(*t.to)
}

func (t optional) Set(s string) error {
	*t.to = &s
	return nil
}

func said(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// perhaps is a yes or no that can also not be said.
type perhaps struct{ to **bool }

func (p perhaps) Type() string { return "bool" }

func (p perhaps) String() string {
	if p.to == nil || *p.to == nil {
		return ""
	}
	return strconv.FormatBool(**p.to)
}

func (p perhaps) Set(s string) error {
	v, err := strconv.ParseBool(s)
	*p.to = &v
	return err
}

// showCode is what to send to the person. It is never in the data of -o.
func (c *client) showCode(result, name string, x app.Invitation) error {
	s := c.say()
	s.done(result, "")
	s.text("\nSend this to %s, in a private way. They open the address, choose \"I have a code\", and choose a\npassword that only they know.\n", name)
	s.value("The address:", c.at.Server)
	s.value("The username:", name)
	s.value("The code, good only once and until "+x.Expires.Local().Format("2006-01-02 15:04")+":", x.Code)
	return nil
}

// hasPassword says whether a user can sign in by themself.
func hasPassword(u store.User) string {
	switch {
	case u.HasPassword:
		return "yes"
	case u.Invited != nil:
		return "invited"
	}
	return "no"
}

func (o *options) userNames() complete {
	return first(o.common(func(ctx context.Context, c *client, _ []string, _ string) (out []string) {
		users, _ := c.api.Users(ctx)
		for _, u := range users {
			if u.Owner { // none of these commands is for them
				continue
			}
			out = append(out, item(u.Name, count(len(u.Access), "project")))
		}
		return out
	}))
}
