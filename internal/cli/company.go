package cli

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"charm.land/huh/v2"
	"github.com/capikit/capiops/internal/app"
	"github.com/capikit/capiops/internal/company"
	"github.com/capikit/capiops/internal/config"
)

// signIn is how the people of a company come in. It is a setting for who uses it,
// and as domain it is not in config.yaml, because it goes with secrets.
const signIn = "sign_in"

const signInHelp = "How the people of a company sign in, with the account that they have there: OpenID Connect or LDAP"

func (c *client) signInSetting(ctx context.Context) []config.Setting {
	x, err := c.api.Company(ctx)
	if err != nil {
		return nil
	}
	return []config.Setting{{Scope: config.Home, Name: signIn, Value: x.String(), Help: signInHelp}}
}

// serverSettings are the ones that are not in any file.
func (c *client) serverSettings(ctx context.Context) []config.Setting {
	return append(c.domainSetting(ctx), c.signInSetting(ctx)...)
}

func (o *options) setSignIn(ctx context.Context, c *client, _ []string) error {
	now, err := c.api.Company(ctx)
	if err != nil {
		return err
	}
	if !fancy(os.Stdin) || !fancy(os.Stderr) {
		text, err := io.ReadAll(io.LimitReader(os.Stdin, 1<<20))
		if err != nil {
			return err
		}
		if strings.TrimSpace(string(text)) == "" {
			return fmt.Errorf("there is nothing in stdin. To take it out: `cops config reset %s`", signIn)
		}
		next, err := app.ReadCompany(text)
		if err != nil {
			return err
		}
		return o.saveSignIn(ctx, c, now, next)
	}
	text, err := app.CompanyText(now)
	if err != nil {
		return err
	}
	dir, err := os.MkdirTemp("", "capiops-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, signIn+".yaml")
	if err := os.WriteFile(path, text, 0o600); err != nil {
		return err
	}
	for {
		if err := openEditor(ctx, path); err != nil {
			return err
		}
		edited, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		next, err := app.ReadCompany(edited)
		switch {
		case err != nil:
		case next.OIDC == nil && next.LDAP == nil && now.OIDC == nil && now.LDAP == nil:
			c.say().text("Nothing changed: there is no oidc and no ldap in it.")
			return o.result(outcome{Kind: "setting", Name: signIn, Result: "unchanged"})
		default:
			if err = o.saveSignIn(ctx, c, now, next); err == nil || !isCode(err, "invalid") {
				return err
			}
		}
		aside().fail(err)
		aside().text("Enter opens it again; Ctrl+C gives up.")
		if !enter(ctx) {
			return errUnchanged
		}
	}
}

func (o *options) saveSignIn(ctx context.Context, c *client, now app.Company, next *app.Company) (err error) {
	in := app.NewCompany{Company: *next}
	if x := next.OIDC; x != nil {
		keeps := now.OIDC != nil && now.OIDC.Issuer == x.Issuer && now.OIDC.Client == x.Client
		if in.OIDCSecret, err = companySecret(envOIDCSecret, "Secret of the client "+x.Client, keeps, false); err != nil {
			return err
		}
	}
	if x := next.LDAP; x != nil {
		keeps := now.LDAP != nil && now.LDAP.Address == x.Address && now.LDAP.Account == x.Account
		if in.LDAPPassword, err = companySecret(envLDAPPassword, "Password of "+x.Account, keeps, true); err != nil {
			return err
		}
	}
	var saved app.Company
	if err := during("Trying it", "Tried it", func() error {
		saved, err = c.api.SetCompany(ctx, in)
		return err
	}); err != nil {
		return err
	}
	o.say().done(signIn+": "+cmp.Or(saved.String(), "only the users of capiops"), "")
	if saved.OIDC != nil {
		o.say().text("In the provider, the address to come back to is the one of this server with %s at the end.", app.CompanyPath)
	}
	return o.result(outcome{Kind: "setting", Name: signIn, Result: "saved", Detail: saved})
}

// companySecret gives an empty one to keep the one that is there. A provider can
// have clients without a secret, and a directory always has a password.
func companySecret(env, question string, keeps, must bool) (value string, err error) {
	if value, err = secretFromEnv(env); err != nil || value != "" {
		return value, err
	}
	if !fancy(os.Stdin) || !fancy(os.Stderr) {
		if must && !keeps {
			err = fmt.Errorf("the %s is missing: give it in the variable %s", strings.ToLower(question[:1])+question[1:], env)
		}
		return "", err
	}
	field := huh.NewInput().Title(question).EchoMode(huh.EchoModePassword).Value(&value)
	switch {
	case keeps:
		field = field.Description("Press Enter to keep the one that is there.")
	case must:
		field = field.Validate(filled)
	default:
		field = field.Description("Press Enter if the client has none.")
	}
	return value, ask(field)
}

func (o *options) resetSignIn(ctx context.Context, c *client, _ []string) error {
	now, err := c.api.Company(ctx)
	if err != nil {
		return err
	}
	if now.OIDC != nil || now.LDAP != nil {
		if interactive() {
			ok, err := confirm("Take out the login of the company?", "Who has no password here cannot come in anymore, until it is back or an admin invites them.", "Take it out")
			if err != nil || !ok {
				return cmp.Or(err, errUnchanged)
			}
		}
		if _, err := c.api.SetCompany(ctx, app.NewCompany{}); err != nil {
			return err
		}
	}
	o.say().done(signIn+": ", "only the users of capiops come in")
	return o.result(outcome{Kind: "setting", Name: signIn, Result: "reset"})
}

// companySecrets is for setup.yaml, where both must be there from the beginning.
func companySecrets(x *app.Company, need func(name, question string, must bool) (string, error)) (oidc, ldap string, err error) {
	if x == nil {
		return "", "", nil
	}
	var a, b error
	if x.OIDC != nil {
		oidc, a = need(envOIDCSecret, questionOf(x.OIDC), true)
	}
	if x.LDAP != nil && a == nil {
		ldap, b = need(envLDAPPassword, "Password of "+x.LDAP.Account, true)
	}
	return oidc, ldap, errors.Join(a, b)
}

func questionOf(x *company.OIDC) string { return "Secret of the client " + x.Client + " in " + x.Title }
