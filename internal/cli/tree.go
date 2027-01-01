package cli

import (
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/spf13/cobra"
)

// The commands have one grammar: a thing and what to do with it, like
// `cops task list`. The things are the sections of the interface and the
// verbs are the same for all of them: list, show, create, edit, delete. Only
// what is done with the whole project stands alone, like `cops run`.
//
// A new command goes inside a thing. TestTree keeps it so.
const (
	groupAct     = "act"
	groupThings  = "things"
	groupProject = "project"
	groupTools   = "tools"
	groupServer  = "server"
)

// What `cops` alone says: the whole list is too much for the first day.
var (
	firstSteps = [][2]string{
		{"cops init shop", "make a project, which is a directory"},
		{"cops host create web1 192.0.2.10", "add a server to it"},
	}
	nextSteps = [][2]string{
		{"cops exec web1 -- uptime", "run a command there"},
		{"cops template list", "tasks that are ready to use"},
		{"cops run TASK --check", "see what a task would change"},
		{"cops run TASK", "run it"},
	}
)

func tree(o *options) *cobra.Command {
	cobra.EnableCommandSorting = false // the order below is the one that helps
	c := &cobra.Command{
		Use:           "cops",
		Short:         "Manage Linux servers over SSH, straight from your computer",
		SilenceUsage:  true,
		SilenceErrors: true,
		Args:          cobra.ArbitraryArgs,
		Example:       examples(firstSteps),
		RunE: func(c *cobra.Command, args []string) error {
			if len(args) > 0 {
				return onlyGroup(c, args)
			}
			s := o.say()
			s.text("%s.", c.Short)
			s.section("To begin")
			s.commands(firstSteps...)
			s.section("And then")
			s.commands(nextSteps...)
			s.print("\n")
			s.text("Everything it does: `cops --help`")
			return nil
		},
	}
	c.AddGroup(
		&cobra.Group{ID: groupAct, Title: "On the hosts:"},
		&cobra.Group{ID: groupThings, Title: "What there is (list, show, create, edit, delete):"},
		&cobra.Group{ID: groupProject, Title: "Everything:"},
		&cobra.Group{ID: groupServer, Title: "With a server, that keeps everything and is always on:"},
		&cobra.Group{ID: groupTools, Title: "Your shell, your editor and your AI:"},
	)
	add := func(id string, all ...*cobra.Command) {
		for _, x := range all {
			x.GroupID = id
			c.AddCommand(x)
		}
	}
	add(groupAct, runCmd(o), execCmd(o), sshCmd(o))
	add(groupThings, projectCmd(o), hostCmd(o), taskCmd(o), templateCmd(o), moduleCmd(o), executionCmd(o), auditCmd(o), vaultCmd(o), configCmd(o))
	add(groupProject, initCmd(o), statusCmd(o), lintCmd(o), versionCmd(o), updateCmd(o), backupCmd(o), restoreCmd(o))
	add(groupServer, loginCmd(o), useCmd(o), logoutCmd(o), userCmd(o), keyCmd(o), scheduleCmd(o), approvalCmd(o), serverCmd())
	add(groupTools, completionCmd(), lspCmd(), mcpCmd(o))
	c.SetHelpCommandGroupID(groupTools)
	c.SetHelpCommand(helpCmd())
	return c
}

func examples(steps [][2]string) string {
	var b strings.Builder
	(&say{w: &b}).commands(steps...)
	return strings.TrimSuffix(b.String(), "\n")
}

// single are the things that there is only one of. The others also take their
// plural, as in capibox: `hosts list` is `host list`.
var single = []string{"audit", "config", "editor", "server", "vault"}

// thing is a command that only holds others.
func thing(use, short string, old []string, verbs ...*cobra.Command) *cobra.Command {
	c := &cobra.Command{Use: use, Short: short, SuggestFor: old, Args: cobra.ArbitraryArgs, RunE: onlyGroup}
	if !slices.Contains(single, use) {
		c.Aliases = []string{use + "s"}
	}
	c.AddCommand(verbs...)
	return c
}

func onlyGroup(c *cobra.Command, args []string) error {
	if len(args) == 0 {
		return c.Help()
	}
	err := fmt.Sprintf("there is no `%s %s`", c.CommandPath(), args[0])
	if c.SuggestionsMinimumDistance <= 0 {
		c.SuggestionsMinimumDistance = 2
	}
	if near := c.SuggestionsFor(args[0]); len(near) > 0 {
		return fmt.Errorf("%s. Did you mean `%s %s`?", err, c.CommandPath(), strings.Join(near, "`, `"))
	}
	return fmt.Errorf("%s. See `%s --help`", err, c.CommandPath())
}

// takes checks the arguments by their names. One in [ ] can be left out.
func takes(names ...string) cobra.PositionalArgs {
	return func(c *cobra.Command, args []string) error {
		for i, name := range names {
			if i >= len(args) && !strings.HasPrefix(name, "[") && !(i == 0 && needs(c) != "" && interactive()) {
				return fmt.Errorf("missing %s. Usage: %s", name, c.UseLine())
			}
		}
		if len(args) > len(names) {
			return fmt.Errorf("unexpected %q. Usage: %s", args[len(names)], c.UseLine())
		}
		return nil
	}
}

func helpCmd() *cobra.Command {
	return &cobra.Command{
		Use: "help [COMMAND]", Short: "Explain a command, like --help", GroupID: groupTools,
		ValidArgsFunction: func(c *cobra.Command, args []string, _ string) (out []string, _ cobra.ShellCompDirective) {
			if at, _, err := c.Root().Find(args); err == nil {
				for _, x := range at.Commands() {
					if x.IsAvailableCommand() {
						out = append(out, item(x.Name(), x.Short))
					}
				}
			}
			return out, noFiles
		},
		RunE: func(c *cobra.Command, args []string) error {
			at, rest, err := c.Root().Find(args)
			if err != nil || len(rest) > 0 {
				return onlyGroup(at, rest)
			}
			return at.Help()
		},
	}
}

const usage = `{{title "Usage:"}}
  {{if .HasAvailableSubCommands}}{{.CommandPath}} [command]{{else}}{{.UseLine}}{{end}}
{{- if .HasExample}}

{{title "Examples:"}}
{{.Example}}{{end}}
{{- if .HasAvailableSubCommands}}{{$cmds := .Commands}}
{{- if eq (len .Groups) 0}}

{{title "Commands:"}}{{range $cmds}}{{if .IsAvailableCommand}}
  {{name (rpad .Name .NamePadding)}} {{.Short}}{{end}}{{end}}{{end}}
{{- range $group := .Groups}}

{{title .Title}}{{range $cmds}}{{if and (eq .GroupID $group.ID) .IsAvailableCommand}}
  {{name (rpad .Name .NamePadding)}} {{.Short}}{{end}}{{end}}{{end}}{{end}}
{{- if .HasAvailableLocalFlags}}

{{title "Options:"}}
{{.LocalFlags.FlagUsages | trimTrailingWhitespaces}}{{end}}
{{- if .HasAvailableInheritedFlags}}

{{title "Options of every command:"}}
{{.InheritedFlags.FlagUsages | trimTrailingWhitespaces}}{{end}}
{{- if .HasAvailableSubCommands}}

Use "{{.CommandPath}} [command] --help" to know more.{{end}}
`

// texts sets the few texts of the library that are not good enough.
func texts(c *cobra.Command) {
	cobra.AddTemplateFunc("title", func(s string) string { return paint(os.Stdout, title, s) })
	cobra.AddTemplateFunc("name", func(s string) string { return paint(os.Stdout, strong, s) })
	c.SetUsageTemplate(usage)
	c.PersistentFlags().BoolP("help", "h", false, "show this help")
	c.SetFlagErrorFunc(func(c *cobra.Command, err error) error {
		if why := noFormat(c, err); why != "" {
			return errors.New(why)
		}
		return fmt.Errorf("%w. See `%s --help`", err, c.CommandPath())
	})
	var all func(*cobra.Command)
	all = func(c *cobra.Command) {
		c.DisableFlagsInUseLine = true
		for _, x := range c.Commands() {
			all(x)
		}
	}
	all(c)
}
