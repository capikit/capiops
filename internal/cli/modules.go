package cli

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path"
	"slices"
	"strings"

	"github.com/capikit/capiops/internal/api"
	"github.com/capikit/capiops/internal/app"
	"github.com/capikit/capiops/internal/config"
	"github.com/capikit/capiops/internal/project"
	"github.com/capikit/capiops/internal/steps"
	"github.com/spf13/cobra"
)

func moduleCmd(o *options) *cobra.Command {
	return thing("module", "The modules that tasks use", nil,
		moduleListCmd(o),
		&cobra.Command{
			Use: "show NAME", Short: "Show the options of a module", Args: takes("NAME"),
			ValidArgsFunction: first(o.withParts(o.moduleNames(false, func(api.Module) bool { return true }))),
			RunE: o.perhaps(func(ctx context.Context, c *client, args []string) error {
				all, _, err := c.near().Modules(ctx, false)
				if err != nil {
					return err
				}
				full := project.OwnPrefix + strings.TrimPrefix(args[0], project.OwnPrefix)
				m, err := api.FindModule(all, args[0])
				if own, found := api.FindModule(all, full); err != nil && found == nil {
					m, err = own, nil
				}
				if err != nil {
					// An official one that is not here is only in the list of GitHub.
					more, _, _ := c.near().Modules(ctx, true)
					var found error
					if m, found = api.FindModule(more, full); found != nil || !m.Available {
						return err
					}
				}
				if o.data() {
					return o.write(m)
				}
				s := o.say()
				s.heading(m.Name, m.Help)
				if !m.BuiltIn {
					s.text("%s: %s", strings.TrimSpace(m.Source+" "+m.Version), situation(m))
					if m.Dir != "" {
						s.text("It is in %s, by the setting %s.", m.Dir, config.ModuleDirs)
					}
				}
				table := func(title string, rows [][]string) {
					if len(rows) > 0 {
						s.print("\n")
						showTable(os.Stdout, o.pretty(), append([][]string{{title, "DESCRIPTION"}}, rows...))
					}
				}
				var parts, options, returns [][]string
				for _, x := range m.Parts {
					parts = append(parts, []string{x.Name, x.Help})
				}
				for _, x := range m.Options {
					options = append(options, []string{x.Name, x.Help})
				}
				for _, x := range m.Returns {
					returns = append(returns, []string{x.Name, x.Help})
				}
				table("PART", parts)
				table("OPTION", options)
				table("RETURNS", returns)
				if len(m.Parts) > 0 {
					s.print("\n")
					s.text("A step uses one of the parts. To see its options: `cops module show %s`", m.Parts[0].Name)
				}
				if m.Available {
					s.print("\n")
					s.text("To use it, in the directory of a project: `cops module install %s`. Then this shows its options.", ownName(m))
				}
				return nil
			}),
		},
		moduleInstallCmd(o),
		moduleUpdateCmd(o),
		moduleUseCmd(o, true),
		moduleUseCmd(o, false),
		moduleDeleteCmd(o),
	)
}

func moduleListCmd(o *options) *cobra.Command {
	var installed, available bool
	c := &cobra.Command{
		Use: "list", Aliases: []string{"ls"}, Short: "List the modules: built in, official and your own", Args: takes(),
		Long: "List the modules: the ones that are built in, the ones of this project and the official ones\nthat you can install. To see the last ones it asks GitHub; without internet, it shows the others\nand says so.",
		RunE: o.perhaps(func(ctx context.Context, c *client, _ []string) error {
			all, unseen, err := c.near().Modules(ctx, !installed)
			if err != nil {
				return err
			}
			if unseen != nil && available {
				return unseen
			}
			if available {
				all = slices.DeleteFunc(all, func(m api.Module) bool { return !m.Available })
			}
			rows := [][]string{{"MODULE", "FROM", "VERSION", "SITUATION", "DESCRIPTION"}}
			for _, m := range all {
				rows = append(rows, []string{m.Name, m.Source, cmp.Or(m.Version, "-"), situation(m), m.Help})
			}
			err = o.list(all, rows, "Every official module is already installed")
			for _, m := range all {
				if m.Defect != "" {
					aside().warn("%s %s has a serious defect: %s\n%s", ownName(m), m.Version, m.Defect, afterDefect(m))
				}
			}
			if unseen != nil {
				aside().warn("the official modules that you can install are not here: %v", unseen)
			}
			if c.Client == nil && o.pretty() && !available {
				o.say().text("This is not the directory of a project. In one, its own modules are here too.")
			}
			return err
		}),
	}
	c.Flags().BoolVar(&installed, "installed", false, "only the ones that are here, without asking GitHub")
	c.Flags().BoolVar(&available, "available", false, "only the official ones that are not installed")
	c.MarkFlagsMutuallyExclusive("installed", "available")
	return c
}

func afterDefect(m api.Module) string {
	if m.Newer != "" {
		return "To correct it: `cops module update " + ownName(m) + "`"
	}
	return "It still works, and nothing was turned off. To stop using it: `cops module disable " + ownName(m) + "`"
}

// situation is a few words, for the list.
func situation(m api.Module) string {
	if m.Available {
		if m.Problem != "" {
			return "needs a newer capiops"
		}
		return "not installed"
	}
	out := []string{"installed"}
	if m.Missing {
		out[0] = "missing"
	}
	if m.Disabled {
		out = append(out, "disabled")
	}
	if m.Defect != "" {
		out = append(out, "has a defect")
	}
	if m.Changed {
		out = append(out, "changed here")
	}
	if m.Newer != "" {
		out = append(out, "there is "+m.Newer)
	}
	return strings.Join(out, ", ")
}

func isArchive(name string) bool {
	return strings.HasSuffix(name, ".tar.gz") || strings.HasSuffix(name, ".tgz") || strings.HasSuffix(name, ".zip")
}

func moduleInstallCmd(o *options) *cobra.Command {
	var from string
	var yes bool
	c := &cobra.Command{
		Use: "install [NAME...]", Short: "Install official modules in this project, or one from a file",
		Long: `Install official modules in this project. They are signed by capiops, and go to
modules/: after that, running a task needs no internet, and the version only
changes with ` + "`cops module update`" + `. For another version than the latest: NAME@VERSION.

Without a name, it brings the ones that modules.yaml says and are not here, in the
same versions: it is what to do after you clone a project.

With --from they come from capiops-modules.tar.gz, that has all of them and the
signed list, for a place with no internet. It has only the latest versions, and is in
https://github.com/capikit/capiops/releases/tag/modules

A file of your own, .tar.gz or .zip, can have any module. Nobody signed that one:
you see what is inside before it is installed.`,
		Example: "  cops module install firewall\n  cops module install firewall@1.0.0\n  cops module install\n  cops module install firewall --from capiops-modules.tar.gz\n  cops module install ./mine.zip",
		Args:    cobra.ArbitraryArgs,
		ValidArgsFunction: func(cmd *cobra.Command, args []string, typed string) ([]string, cobra.ShellCompDirective) {
			if strings.ContainsAny(typed, "./~") {
				return []string{"tar.gz", "tgz", "zip"}, cobra.ShellCompDirectiveFilterFileExt
			}
			return o.moduleNames(true, func(m api.Module) bool { return m.Available && m.Problem == "" })(cmd, args, typed)
		},
		RunE: o.with(func(ctx context.Context, c *client, args []string) error {
			if slices.ContainsFunc(args, isArchive) {
				if len(args) > 1 || from != "" {
					return errors.New("install one file at a time, without other names")
				}
				return c.installFile(ctx, args[0], yes)
			}
			out, err := c.official(ctx, "Installing the modules", args, from, false)
			if err != nil {
				return err
			}
			if len(out) == 0 {
				o.say().text("This project uses no official module. See them with `cops module list --available`")
			}
			kept := false
			for _, x := range out {
				switch {
				case x.Kept != "":
					kept = true
					aside().warn("%s was not installed: %s", x.Name, x.Kept)
				case x.From == x.To:
					o.say().done(x.Name+" "+x.To+" is already installed", "")
				case len(args) == 0:
					o.say().done("Installed "+x.Name+" "+x.To, "")
				default:
					o.say().done("Installed "+x.Name+" "+x.To, "")
					o.say().text("A step uses it as %s%s: see its options with `cops module show %s`", project.OwnPrefix, x.Name, project.OwnPrefix+x.Name)
				}
			}
			if err := o.result(append([]app.ModuleChange{}, out...)); err != nil || !kept {
				return err
			}
			return errFailed
		}),
	}
	c.Flags().StringVar(&from, "from", "", "the `file` with the official modules, instead of the internet")
	c.Flags().BoolVarP(&yes, "yes", "y", false, "install a module that nobody signed, without asking")
	_ = c.MarkFlagFilename("from", "tar.gz")
	return c
}

func moduleUpdateCmd(o *options) *cobra.Command {
	var from string
	c := &cobra.Command{
		Use: "update [NAME...]", Short: "Update official modules: all of this project, or the ones that you say",
		Long: `Update the official modules of this project, or only the ones that you say. One
whose files you changed is left as it is, so nothing of yours is lost.`,
		Example:           "  cops module update\n  cops module update firewall\n  cops module update --from capiops-modules.tar.gz",
		Args:              cobra.ArbitraryArgs,
		ValidArgsFunction: o.moduleNames(false, func(m api.Module) bool { return m.Source == app.Official }),
		RunE: o.with(func(ctx context.Context, c *client, args []string) error {
			out, err := c.official(ctx, "Looking for newer versions", args, from, true)
			if err != nil {
				return err
			}
			if len(out) == 0 {
				o.say().text("There is no official module in this project. See them with `cops module list --available`")
			}
			kept := false
			for _, x := range out {
				switch {
				case x.Kept != "":
					kept = true
					aside().warn("%s was not updated: %s", x.Name, x.Kept)
				case x.From == x.To:
					o.say().done(x.Name+" "+x.To+" is the latest version", "")
				default:
					o.say().done("Updated "+x.Name, x.From+" → "+x.To)
				}
			}
			if err := o.result(append([]app.ModuleChange{}, out...)); err != nil || !kept {
				return err
			}
			return errFailed
		}),
	}
	c.Flags().StringVar(&from, "from", "", "the `file` with the official modules, instead of the internet")
	_ = c.MarkFlagFilename("from", "tar.gz")
	return c
}

func moduleUseCmd(o *options, disable bool) *cobra.Command {
	use, short := "enable NAME", "Let the tasks use a disabled module again"
	if disable {
		use, short = "disable NAME", "Do not let any task of this project use a module"
	}
	return &cobra.Command{
		Use: use, Short: short, Args: takes("NAME"),
		ValidArgsFunction: first(o.moduleNames(false, func(m api.Module) bool { return !m.BuiltIn && m.Disabled != disable })),
		RunE: o.with(func(ctx context.Context, c *client, args []string) error {
			if err := c.Do(ctx, http.MethodPut, "/modules/"+url.PathEscape(args[0]), api.ModuleUse{Disabled: disable}, nil); err != nil {
				return err
			}
			name := strings.TrimPrefix(args[0], project.OwnPrefix)
			if !disable {
				o.say().done(name+" is enabled", "")
				return o.result(outcome{Kind: "module", Name: name, Result: "enabled"})
			}
			o.say().done(name+" is disabled", "a task that uses it stops before anything runs")
			m, err := c.ownModule(ctx, args[0])
			if err != nil {
				return err
			}
			if len(m.UsedBy) > 0 {
				o.say().text("Used by %s", strings.Join(m.UsedBy, ", "))
			}
			return o.result(outcome{Kind: "module", Name: name, Result: "disabled"})
		}),
	}
}

func moduleDeleteCmd(o *options) *cobra.Command {
	var yes bool
	c := &cobra.Command{
		Use: "delete NAME", Aliases: []string{"rm"}, Short: "Delete a module from this project, for good", Args: takes("NAME"),
		ValidArgsFunction: first(o.moduleNames(false, func(m api.Module) bool { return !m.BuiltIn })),
		RunE: o.with(func(ctx context.Context, c *client, args []string) error {
			m, err := c.ownModule(ctx, args[0])
			if err != nil {
				return err
			}
			name, about := ownName(m), "No task uses it."
			if len(m.UsedBy) > 0 {
				about = "These tasks use it, and will not run: " + strings.Join(m.UsedBy, ", ") + "."
			}
			if m.Source != app.Official || m.Changed {
				about += " It has files that cannot be downloaded again."
			}
			if !yes {
				if !interactive() {
					return fmt.Errorf("%s To delete %s without a question, add --yes", about, name)
				}
				if ok, err := confirm("Delete modules/"+name+"?", about, "Delete"); err != nil || !ok {
					return cmp.Or(err, errUnchanged)
				}
			}
			if err := c.Do(ctx, http.MethodDelete, "/modules/"+url.PathEscape(m.Name), nil, nil); err != nil {
				return err
			}
			o.say().done("Module "+name+" deleted", "")
			if yes && len(m.UsedBy) > 0 {
				aside().warn("%s", about)
			}
			return o.result(outcome{Kind: "module", Name: name, Result: "deleted"})
		}),
	}
	c.Flags().BoolVarP(&yes, "yes", "y", false, "do not ask")
	return c
}

func ownName(m api.Module) string { return strings.TrimPrefix(m.Name, project.OwnPrefix) }

// ownModule finds one of modules/, with module. before its name or without it.
func (c *client) ownModule(ctx context.Context, name string) (api.Module, error) {
	all, _, err := c.Modules(ctx, false)
	if err != nil {
		return api.Module{}, err
	}
	m, err := api.FindModule(all, name)
	if err != nil {
		m, err = api.FindModule(all, project.OwnPrefix+strings.TrimPrefix(name, project.OwnPrefix))
	}
	rest, _ := project.OwnModule(m.Name)
	if whole, found := api.FindModule(all, project.OwnPrefix+strings.TrimSuffix(rest, path.Ext(rest))); err == nil && found == nil && len(whole.Parts) > 0 && whole.Name != m.Name {
		err = fmt.Errorf("%s is a part of the module %s, and its parts are only disabled or deleted together: use %[2]s", rest, ownName(whole))
	}
	if err == nil && m.BuiltIn {
		err = fmt.Errorf("%s is built in: only the modules of modules/ can be deleted", m.Name)
	}
	return m, err
}

// official installs or updates, from the internet or from the file with all.
func (c *client) official(ctx context.Context, doing string, names []string, from string, update bool) (out []app.ModuleChange, err error) {
	err = steps.Do(os.Stderr, doing, func(s *steps.Step) error {
		s.Hide() // what was done comes next
		if from == "" {
			path := "/modules"
			if update {
				path += "/update"
			}
			return c.Do(ctx, http.MethodPost, path, api.ModuleNames{Names: names}, &out)
		}
		said := map[string]string{"names": strings.Join(names, ","), "install": "true"}
		if update {
			said["update"] = "true"
		}
		got, err := c.moduleFile(ctx, from, said)
		out = got.Changes
		return err
	})
	return out, err
}

func (c *client) moduleFile(ctx context.Context, path string, said map[string]string) (out app.ModuleFile, err error) {
	f, err := os.Open(path)
	if err != nil {
		return out, err
	}
	defer f.Close()
	return out, c.Upload(ctx, "/modules/file", said, f, &out)
}

// installFile shows what is in a file before anything of it is installed.
func (c *client) installFile(ctx context.Context, path string, yes bool) error {
	in, err := c.moduleFile(ctx, path, nil)
	if err != nil {
		return err
	}
	if in.Name == "" {
		return fmt.Errorf("%s has the official modules. Say which one: `cops module install NAME --from %s`", path, path)
	}
	s := aside() // what it is, before the question
	s.heading(strings.TrimSpace(project.OwnPrefix+in.Name+" "+in.Version), cmp.Or(in.Description, "it has no description"))
	s.print("\n")
	rows := [][]string{{"FILE", "SIZE", "WHAT IT IS"}}
	for _, x := range in.Files {
		about := "-"
		if x.Program {
			about = "the program that runs on the hosts"
		}
		size := steps.Size(int64(x.Size))
		if x.Size < 1000 {
			size = fmt.Sprintf("%d B", x.Size)
		}
		rows = append(rows, []string{x.Name, size, about})
	}
	showTable(os.Stderr, fancy(os.Stderr), rows)
	s.print("\n")
	s.fields([][]string{{"SHA-256", in.SHA256}})
	s.warn("nobody signed this module: it is not an official one of capiops. It runs on your hosts, and with\nsudo it can do anything there.")
	if !yes {
		if !interactive() {
			return errors.New("nothing was installed. If you trust who made it, add --yes")
		}
		if ok, err := confirm("Install "+in.Name+"?", "Only if you know who made it.", "Install"); err != nil || !ok {
			return cmp.Or(err, errUnchanged)
		}
	}
	if _, err := c.moduleFile(ctx, path, map[string]string{"trust": in.SHA256}); err != nil {
		return err
	}
	c.say().done("Installed "+in.Name, "")
	c.say().text("A step uses it as %s%s", project.OwnPrefix, in.Name)
	return c.o.result([]app.ModuleChange{{Name: in.Name, To: in.Version}})
}

// withParts offers the parts of the modules too.
func (o *options) withParts(all complete) complete {
	parts := o.offer(o.anywhere, func(ctx context.Context, c *client, _ []string, _ string) (out []string) {
		mods, _, _ := c.near().Modules(ctx, false)
		for _, m := range mods {
			for _, p := range m.Parts {
				out = append(out, item(p.Name, p.Help))
			}
		}
		return out
	})
	return func(cmd *cobra.Command, args []string, typed string) ([]string, cobra.ShellCompDirective) {
		one, _ := all(cmd, args, typed)
		two, end := parts(cmd, args, typed)
		return append(one, two...), end
	}
}

// moduleNames offers the ones that make sense. The ones of the project go
// without module. where a built-in one could not be meant.
func (o *options) moduleNames(available bool, which func(api.Module) bool) complete {
	return o.offer(o.anywhere, func(ctx context.Context, c *client, args []string, _ string) (out []string) {
		all, _, _ := c.near().Modules(ctx, available)
		clear := !slices.ContainsFunc(all, func(m api.Module) bool { return m.BuiltIn && which(m) })
		for _, m := range all {
			name := m.Name
			if short := ownName(m); clear && !slices.Contains(project.BuiltIn(), short) {
				name = short
			}
			if which(m) && !slices.Contains(args, name) {
				out = append(out, item(name, m.Help))
			}
		}
		return out
	})
}
