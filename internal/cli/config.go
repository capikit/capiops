package cli

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"slices"

	"github.com/capikit/capiops/internal/api"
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
		to := c.Client
		if config.ScopeOf(name) == config.Home {
			to = c.home
		}
		if err := to.Do(ctx, http.MethodPut, "/settings/"+url.PathEscape(name), api.Value{Value: value}, nil); err != nil {
			return err
		}
		var all []config.Setting
		if err := to.Do(ctx, http.MethodGet, "/settings", nil, &all); err != nil {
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
			ValidArgsFunction: o.settingNames(true),
			Example:           "  cops config edit listen 0.0.0.0:7070\n  cops config edit",
			Args: func(c *cobra.Command, args []string) error {
				if len(args) == 0 {
					return nil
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

func (c *client) settings(ctx context.Context) (all []config.Setting, err error) {
	var common []config.Setting
	if err := c.home.Do(ctx, http.MethodGet, "/settings", nil, &common); err != nil {
		return nil, err
	}
	if c.Client == nil { // not in a project
		return common, nil
	}
	err = c.Do(ctx, http.MethodGet, "/settings", nil, &all)
	return append(common, all...), err
}

func isCode(err error, code string) bool {
	var e *api.Error
	return errors.As(err, &e) && e.Code == code
}

// filePath keeps the slashes of the name out of the ones of the address.
func filePath(name string) string { return "/files/" + url.PathEscape(name) }

// edit opens a copy of a file in the editor. The real one changes only when the
// text is valid and nobody else changed it meanwhile. The copy is inside the
// project, with the same name, so that the editor helps as in the real one. A new
// file that is ready is saved even if it stays as the template.
func (c *client) edit(ctx context.Context, name, template string, ready bool) error {
	if !term.IsTerminal(int(os.Stdin.Fd())) {
		return errors.New("the editor needs a terminal")
	}
	f := api.File{Text: template}
	if err := c.Do(ctx, http.MethodGet, filePath(name), nil, &f); err != nil && (template == "" || !isCode(err, "not_found")) {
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
		var saved api.File
		err = c.Do(ctx, http.MethodPut, filePath(name), api.File{Text: string(text), Mark: f.Mark}, &saved)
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
