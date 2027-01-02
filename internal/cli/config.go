package cli

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"

	"github.com/capikit/capiops/internal/app"
	"github.com/capikit/capiops/internal/config"
	"github.com/capikit/capiops/internal/files"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

func configCmd(o *options) *cobra.Command {
	list := &cobra.Command{
		Use: "list", Aliases: []string{"ls"}, Short: "List the settings in use", Args: takes(),
		RunE: o.anywhere(func(ctx context.Context, c *client, _ []string) error {
			all, err := c.settings(ctx)
			if err != nil {
				return err
			}
			all = append(c.serverSettings(ctx), all...)
			rows := [][]string{{"NAME", "VALUE", "OF", "DESCRIPTION"}}
			for _, s := range all {
				value := s.Value
				if s.Env != "" {
					value += " (from " + s.Env + ")"
				}
				rows = append(rows, []string{s.Name, value, map[config.Scope]string{config.Home: "all projects", config.Project: "this one"}[s.Scope], s.Help})
			}
			return o.list(all, rows, "")
		}),
	}
	set := func(ctx context.Context, c *client, name, value string) error {
		var err error
		if config.ScopeOf(name) == config.Home {
			err = c.api.SetHomeSetting(ctx, name, value)
		} else {
			err = c.api.SetSetting(ctx, c.project, name, value)
		}
		if err != nil {
			return err
		}
		all, err := c.settings(ctx)
		if err != nil {
			return err
		}
		i := slices.IndexFunc(all, func(s config.Setting) bool { return s.Name == name })
		if i < 0 {
			return fmt.Errorf("there is no setting %q", name)
		}
		s, result := all[i], "saved"
		if value == "" {
			result = "reset"
		}
		o.say().done(s.Name+": "+s.Value, "")
		if s.Env != "" {
			aside().warn("saved in %s, but the variable %s is set and wins", config.File, s.Env)
		}
		return o.result(outcome{Kind: "setting", Name: s.Name, Result: result, Detail: s})
	}
	// What is of all projects does not ask for one, not even for the first.
	of := func(do action) func(*cobra.Command, []string) error {
		return func(cmd *cobra.Command, args []string) error {
			if len(args) == 2 && args[0] == domain {
				return o.atServer(o.setDomain)(cmd, args)
			}
			if len(args) == 1 && args[0] == domain {
				return o.atServer(o.resetDomain)(cmd, args)
			}
			if len(args) == 1 && args[0] == signIn {
				if cmd.Name() == "reset" {
					return o.atServer(o.resetSignIn)(cmd, args)
				}
				return o.atServer(o.setSignIn)(cmd, args)
			}
			if len(args) > 0 && config.ScopeOf(args[0]) == config.Home {
				return o.filled(do, func(do action) func(*cobra.Command, []string) error { return o.opening(true, do) })(cmd, args)
			}
			return o.with(do)(cmd, args)
		}
	}
	return thing("config", "The settings of capiops", nil,
		list,
		&cobra.Command{
			Use: "edit [NAME VALUE]", Aliases: []string{"set"}, Short: "Change a setting, or open the ones of the project in your editor",
			Long: "Change a setting, or open the ones of the project in your editor.\n\n" +
				"domain is the name of a server on its network. Create a free account and the name in duckdns.org\nfirst. This asks for the token of that account, only once, and the rest is done by itself: the name\nleads to the server, and browsers trust its certificate. A name of desec.io is good too.\n\n" +
				"sign_in is the login of a company, as Keycloak or Active Directory. It opens in your editor, with an\nexample, and then this asks for the secret.",
			ValidArgsFunction: o.settingNames(true),
			Example:           "  cops config edit listen 0.0.0.0:7070\n  cops config edit domain my-home.duckdns.org\n  cops config edit sign_in\n  cops config edit",
			Args: func(c *cobra.Command, args []string) error {
				if len(args) == 0 {
					return nil
				}
				if args[0] == signIn {
					return takes("NAME")(c, args)
				}
				return takes("NAME", "VALUE")(c, args)
			},
			RunE: of(func(ctx context.Context, c *client, args []string) error {
				if len(args) == 2 {
					return set(ctx, c, args[0], args[1])
				}
				return c.edit(ctx, config.File, config.Template(config.Project), false)
			}),
		},
		&cobra.Command{
			Use: "reset NAME", Short: "Put a setting back to its default", Args: takes("NAME"),
			ValidArgsFunction: o.settingNames(false),
			RunE:              of(func(ctx context.Context, c *client, args []string) error { return set(ctx, c, args[0], "") }),
		},
	)
}

func (c *client) settings(ctx context.Context) ([]config.Setting, error) {
	common, err := c.api.HomeSettings(ctx)
	if err != nil || c.project == "" {
		return common, err
	}
	all, err := c.api.Settings(ctx, c.project)
	return append(common, all...), err
}

func isCode(err error, code string) bool { return app.CodeOf(err) == code }

// edit opens a copy of a file in the editor. The real one changes only when the
// text is valid and nobody else changed it meanwhile. The copy is inside the
// project, with the same name, so that the editor helps as in the real one. A new
// file that is ready is saved even if it stays as the template.
func (c *client) edit(ctx context.Context, name, template string, ready bool) error {
	if !term.IsTerminal(int(os.Stdin.Fd())) {
		return errors.New("the editor needs a terminal")
	}
	f, err := c.api.File(ctx, c.project, name)
	if isCode(err, app.CodeMissing) && template != "" {
		f, err = app.File{Text: template}, nil
	}
	if err != nil {
		return err
	}
	place := ""
	if c.at == nil {
		place = filepath.Join(c.dir, files.Private)
	}
	dir, err := os.MkdirTemp(place, files.EditPrefix)
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	if err := os.WriteFile(path, []byte(f.Text), 0o600); err != nil {
		return err
	}
	for {
		if err := openEditor(ctx, path); err != nil {
			return err
		}
		text, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if string(text) == f.Text && (f.Mark != "" || !ready) {
			if f.Mark == "" {
				c.say().text("The example stayed as it was, so %s was not created.", name)
			} else {
				c.say().text("Nothing changed in %s.", name)
			}
			return c.o.result(outcome{Kind: "file", Name: name, Result: "unchanged"})
		}
		saved, err := c.api.SaveFile(ctx, c.project, name, app.File{Text: string(text), Mark: f.Mark})
		if err == nil {
			c.say().done(name+" saved", "")
			if saved.Warning != "" {
				aside().warn("it does not run yet: %s", saved.Warning)
			}
			return c.o.result(outcome{Kind: "file", Name: name, Result: "saved"})
		}
		if !isCode(err, "invalid") {
			return err
		}
		aside().fail(err)
		aside().text("Enter opens it again; Ctrl+C gives up.")
		if !enter(ctx) {
			return errUnchanged
		}
	}
}

func enter(ctx context.Context) bool {
	pressed := make(chan bool, 1)
	go func() {
		_, err := bufio.NewReader(os.Stdin).ReadString('\n')
		pressed <- err == nil
	}()
	select {
	case ok := <-pressed:
		return ok
	case <-ctx.Done():
		return false
	}
}

func openEditor(ctx context.Context, path string) error {
	editor := os.Getenv("VISUAL")
	if editor == "" {
		editor = os.Getenv("EDITOR")
	}
	for _, name := range []string{"nano", "vim", "vi"} {
		if _, err := exec.LookPath(name); editor == "" && err == nil {
			editor = name
		}
	}
	if editor == "" {
		return errors.New("no editor found: set EDITOR to yours, as in export EDITOR=nvim")
	}
	// Through the shell, because EDITOR can have options ("code --wait").
	cmd := exec.CommandContext(ctx, "sh", "-c", editor+` "$1"`, "editor", path)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	if !fancy(os.Stdout) { // a program reads what comes from there
		cmd.Stdout = os.Stderr
	}
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("the editor %s ended with an error, so nothing was saved: %w", editor, err)
	}
	return nil
}
