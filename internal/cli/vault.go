package cli

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"

	"charm.land/huh/v2"
	"github.com/capikit/capiops/internal/api"
	"github.com/capikit/capiops/internal/app"
	"github.com/capikit/capiops/internal/config"
	"github.com/capikit/capiops/internal/store"
	"github.com/capikit/capiops/internal/vault"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

type client struct {
	*api.Client             // of the project
	home        *api.Client // of what is of all projects
	dir         string      // of the project
	// For what the API cannot give, like a password.
	app *app.App
	h   *app.Home
	at  *login // of another computer. Then there is nothing of the two above
	o   *options
}

// recall opens the vault of this computer if it was opened a little ago.
func (c *client) recall(ctx context.Context) {
	if c.at == nil {
		c.h.Vault.Recall(ctx, c.minutes())
	}
}

// unlocked does something and, when it needs the vault, asks for the master
// password and does it again.
func (c *client) unlocked(ctx context.Context, do func() error) error {
	err := do()
	var e *api.Error
	if !errors.Is(err, vault.ErrLocked) && (!errors.As(err, &e) || e.Code != api.CodeLocked) {
		return err
	}
	if !term.IsTerminal(int(os.Stdin.Fd())) {
		if c.at != nil {
			return fmt.Errorf("%w. Open the one of %s in the browser, or with any command in a terminal", err, c.at.Name)
		}
		return fmt.Errorf("%w: set %s", err, vault.EnvPassword)
	}
	question := "Master password"
	if c.at != nil {
		question += " of " + c.at.Name
	}
	password, err := askPassword(question)
	if err != nil {
		return err
	}
	if err := c.home.Do(ctx, http.MethodPost, "/vault/open", api.Password{Password: password}, nil); err != nil {
		return err
	}
	if c.at == nil {
		c.h.Vault.Remember(ctx, c.minutes())
	}
	return do()
}

// minutes is how long the terminal remembers an open vault.
func (c *client) minutes() int {
	conf, err := config.Load(config.Home, c.h.Conf)
	if err != nil {
		return 0
	}
	return conf.GetInt(config.VaultMinutes)
}

// create makes the vault with the password of the environment, or asks for one.
func (c *client) create(ctx context.Context) error {
	err := c.home.Do(ctx, http.MethodPost, "/vault", api.Password{}, nil)
	var e *api.Error
	if errors.As(err, &e) && e.Code == api.CodeLocked {
		var password string
		if password, err = masterPassword(); err != nil {
			return err
		}
		err = c.home.Do(ctx, http.MethodPost, "/vault", api.Password{Password: password}, nil)
	}
	if err == nil {
		s := aside()
		s.done("Vault created", "one for all projects")
		s.text("Without the master password, what is in it cannot be recovered.")
	}
	return err
}

// masterPassword offers a good one, that is typed once more to be sure that it
// was kept somewhere, or lets the person choose.
func masterPassword() (string, error) {
	good, err := app.SuggestPassword()
	if err != nil {
		return "", err
	}
	if !fancy(os.Stdin) || !fancy(os.Stderr) {
		return "", errors.New("a terminal is needed to choose the master password")
	}
	use := true
	err = ask(huh.NewConfirm().Title("Your master password").
		Description("It opens the passwords of all projects, so it has to be strong. A suggestion:\n\n  " + good + "\n\nSave it in your password manager now.").
		Affirmative("Use this one").Negative("Choose my own").Value(&use))
	if err != nil {
		return "", err
	}
	if !use {
		return newPassword("Choose the master password")
	}
	return good, ask(huh.NewInput().Title("Type or paste it, to be sure that you saved it").EchoMode(huh.EchoModePassword).Validate(func(s string) error {
		if s != good {
			return errors.New("it is not the same one")
		}
		return nil
	}))
}

func vaultCmd(o *options) *cobra.Command {
	return thing("vault", "Passwords, encrypted", nil,
		&cobra.Command{
			Use: "init", Short: "Create the vault, one for all projects", Args: takes(),
			RunE: o.above(func(ctx context.Context, c *client, _ []string) error {
				if err := c.create(ctx); err != nil {
					return err
				}
				return o.result(outcome{Kind: "vault", Name: "vault", Result: "created"})
			}),
		},
		&cobra.Command{
			Use: "set NAME", Short: "Save a secret (asks for the value, or reads it from stdin)", Args: takes("NAME"),
			ValidArgsFunction: o.secretNames(),
			Example:           "  cops vault set db_password\n  cops vault set certificate < cert.pem",
			RunE: o.with(func(ctx context.Context, c *client, args []string) error {
				var st vault.Status
				if err := c.home.Do(ctx, http.MethodGet, "/vault", nil, &st); err != nil {
					return err
				}
				if !st.Exists {
					if err := c.create(ctx); err != nil {
						return err
					}
				}
				value, err := readSecret(args[0])
				if err != nil {
					return err
				}
				err = c.unlocked(ctx, func() error {
					return c.Do(ctx, http.MethodPut, "/secrets/"+url.PathEscape(args[0]), api.Value{Value: value}, nil)
				})
				if err != nil {
					return err
				}
				o.say().done("Secret "+args[0]+" saved", "")
				o.say().text("In the YAML files: `${{ vault.%s }}`", args[0])
				return o.result(outcome{Kind: "secret", Name: args[0], Result: "saved"})
			}),
		},
		&cobra.Command{
			Use: "list", Aliases: []string{"ls"}, Short: "List the names, without the values", Args: takes(),
			RunE: o.with(func(ctx context.Context, c *client, _ []string) error {
				var secrets []store.Secret
				if err := c.Do(ctx, http.MethodGet, "/secrets", nil, &secrets); err != nil {
					return err
				}
				rows := [][]string{{"NAME", "UPDATED"}}
				for _, s := range secrets {
					rows = append(rows, []string{s.Name, s.Updated.Local().Format("2006-01-02 15:04")})
				}
				return o.list(secrets, rows, "No secrets yet. Save one with `cops vault set NAME`")
			}),
		},
		&cobra.Command{
			Use: "delete NAME", Aliases: []string{"rm"}, Short: "Delete a secret", Args: takes("NAME"),
			ValidArgsFunction: o.secretNames(),
			RunE: o.with(func(ctx context.Context, c *client, args []string) error {
				if interactive() {
					ok, err := confirm("Delete "+args[0]+"?", "This cannot be undone. Whatever uses it stops running.", "Delete")
					if err != nil || !ok {
						return cmp.Or(err, errUnchanged)
					}
				}
				if err := c.Do(ctx, http.MethodDelete, "/secrets/"+url.PathEscape(args[0]), nil, nil); err != nil {
					return err
				}
				o.say().done("Secret "+args[0]+" deleted", "")
				return o.result(outcome{Kind: "secret", Name: args[0], Result: "deleted"})
			}),
		},
		&cobra.Command{
			Use: "open", Short: "Open the vault for a while, for the next commands and for an AI agent", Args: takes(),
			RunE: o.above(func(ctx context.Context, c *client, _ []string) error {
				return c.unlocked(ctx, func() error {
					var st vault.Status
					err := c.home.Do(ctx, http.MethodGet, "/vault", nil, &st)
					switch {
					case err != nil:
						return err
					case !st.Exists:
						return vault.ErrNoVault
					case !st.Open:
						return &api.Error{Message: vault.ErrLocked.Error(), Code: api.CodeLocked}
					}
					switch {
					case st.Alone:
						o.say().text("The vault of a server is always open.")
					case c.at == nil && c.minutes() == 0:
						return errors.New("the setting vault_minutes is 0, so the vault never stays open. To change it: `cops config edit vault_minutes 15`")
					case c.at == nil:
						c.h.Vault.Remember(ctx, c.minutes())
						o.say().done("The vault is open", "until nobody uses it for "+count(c.minutes(), "minute"))
						o.say().text("To close it now: `cops vault close`")
					}
					return o.result(outcome{Kind: "vault", Name: "vault", Result: "open"})
				})
			}),
		},
		&cobra.Command{
			Use: "close", Short: "Forget the open vault now, and ask for the master password again", Args: takes(),
			RunE: o.here(o.outside, func(ctx context.Context, c *client, _ []string) error {
				c.h.Vault.Forget(ctx)
				o.say().done("The vault is closed", "")
				return o.result(outcome{Kind: "vault", Name: "vault", Result: "closed"})
			}),
		},
		&cobra.Command{
			Use: "password", Short: "Change the master password of all projects. A server has none", Args: takes(),
			RunE: o.above(func(ctx context.Context, c *client, _ []string) error {
				var password string
				if err := c.unlocked(ctx, func() error {
					var st vault.Status
					err := c.home.Do(ctx, http.MethodGet, "/vault", nil, &st)
					switch {
					case err != nil:
						return err
					case !st.Exists:
						return vault.ErrNoVault
					case st.Alone:
						return vault.ErrAlone
					case !st.Open:
						return &api.Error{Message: vault.ErrLocked.Error(), Code: api.CodeLocked}
					}
					if password, err = newPassword("New master password"); err != nil {
						return err
					}
					return c.home.Do(ctx, http.MethodPut, "/vault/password", api.Password{Password: password}, nil)
				}); err != nil {
					return err
				}
				o.say().done("The master password was changed", "")
				return o.result(outcome{Kind: "vault", Name: "vault", Result: "changed"})
			}),
		},
	)
}

func readSecret(name string) (string, error) {
	if term.IsTerminal(int(os.Stdin.Fd())) {
		return askPassword("Value of " + name)
	}
	b, err := io.ReadAll(io.LimitReader(os.Stdin, 512<<10))
	return strings.TrimRight(string(b), "\r\n"), err
}
