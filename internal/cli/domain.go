package cli

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"charm.land/huh/v2"
	"github.com/capikit/capiops/internal/app"
	"github.com/capikit/capiops/internal/config"
	"github.com/capikit/capiops/internal/dnscert"
	"github.com/capikit/capiops/internal/service"
	"github.com/capikit/capiops/internal/vault"
	"github.com/spf13/cobra"
)

// domain is the name of a server, like my-home.duckdns.org. Who uses it only says
// the name: the certificate comes, and is renewed, by itself. It looks like a
// setting, and is not in config.yaml because it goes with a token, that is closed
// in the vault.
const domain = "domain"

const domainHelp = "The name of a server on its network, like my-home.duckdns.org. Browsers trust its certificate, that comes and is renewed by itself"

// domainSetting is there only in a server, for who can see it.
func (c *client) domainSetting(ctx context.Context) []config.Setting {
	x, err := c.api.HTTPS(ctx)
	if err != nil {
		return nil
	}
	return []config.Setting{{Scope: config.Home, Name: domain, Value: x.Domain, Help: domainHelp}}
}

func (o *options) setDomain(ctx context.Context, c *client, args []string) error {
	in := app.NewHTTPS{Domain: args[1]}
	full, err := dnscert.FullName(in.Domain)
	if err != nil {
		return err
	}
	now, err := c.api.HTTPS(ctx)
	if err != nil {
		return err
	}
	if in.Token, err = domainToken(full, now.Provider == dnscert.ServiceOf(full)); err != nil {
		return err
	}
	if in.IP, err = domainPlace(now); err != nil {
		return err
	}
	x, err := c.api.SetHTTPS(ctx, in)
	if err != nil {
		return err
	}
	o.say().done(domain+": "+x.Domain, "leads to "+x.IP)
	if x.State == app.HTTPSPending {
		o.say().text("In a minute or two it opens at %s. To see how it is: `cops server status`, or Settings in the web interface.", x.URL)
	}
	return o.result(outcome{Kind: "setting", Name: domain, Result: "saved", Detail: x})
}

func (o *options) resetDomain(ctx context.Context, c *client, _ []string) error {
	x, err := c.api.HTTPS(ctx)
	if err != nil {
		return err
	}
	if x.Enabled {
		if interactive() {
			ok, err := confirm("Take the name "+x.Domain+" out?", "Who uses it has to open the server by its address.", "Take it out")
			if err != nil || !ok {
				return cmp.Or(err, errUnchanged)
			}
		}
		if err := c.api.DeleteHTTPS(ctx); err != nil {
			return err
		}
	}
	o.say().done(domain+": ", "the server opens by its address")
	return o.result(outcome{Kind: "setting", Name: domain, Result: "reset"})
}

// domainToken gives an empty one to keep the one that is there.
func domainToken(full string, keeps bool) (token string, err error) {
	if token, err = secretFromEnv(envDNSToken); err != nil || token != "" {
		return token, err
	}
	if !fancy(os.Stdin) || !fancy(os.Stderr) {
		if token, err = readStdin(); err == nil && strings.TrimSpace(token) == "" && !keeps {
			err = fmt.Errorf("the token of your account in the DNS service is missing: give it in stdin, or in the variable %s", envDNSToken)
		}
		return token, err
	}
	question := huh.NewInput().Title("Token of your account in " + dnscert.SiteOf(full)).EchoMode(huh.EchoModePassword).Value(&token)
	if keeps {
		question = question.Description("Press Enter to keep the one that is there.")
	} else {
		question = question.Description("Create the account and the name there first. Let's Encrypt gives the certificate: this accepts its terms.").Validate(filled)
	}
	return token, ask(question)
}

// domainPlace asks only when there is something to choose.
func domainPlace(x app.HTTPS) (ip string, err error) {
	if x.Enabled && !x.AutoIP {
		ip = x.IP
	}
	if len(x.Places) < 2 || !interactive() {
		return ip, nil
	}
	var options []huh.Option[string]
	for _, p := range x.Places {
		if p.Usual {
			options = append(options, huh.NewOption(p.IP+" ("+p.Network+"), the usual one", ""))
		}
	}
	for _, p := range x.Places {
		if !p.Usual {
			options = append(options, huh.NewOption(p.IP+" ("+p.Network+")", p.IP))
		}
	}
	err = ask(huh.NewSelect[string]().Title("In which network do you use it?").Description("The name only works in this one. With a VPN that reaches the server from everywhere, choose the VPN.").Options(options...).Value(&ip))
	return ip, err
}

// atServer is for what is of the server itself: with a login or, in its own
// computer, with sudo.
func (o *options) atServer(do action) func(*cobra.Command, []string) error {
	return func(cmd *cobra.Command, args []string) error {
		at, err := o.login()
		if err != nil {
			return err
		}
		if at != nil || os.Getenv(envHome) != "" {
			return o.above(do)(cmd, args)
		}
		if !service.Installed() {
			return o.there(o.above, do)(cmd, args)
		}
		if os.Geteuid() != 0 {
			return fmt.Errorf("in the computer of the server, this needs sudo: `sudo %s`", strings.Join(append([]string{cmd.CommandPath()}, args...), " "))
		}
		// The user of the service does it, and gets nothing else of this environment.
		var env []string
		for _, name := range []string{envDNSToken, envOIDCSecret, envLDAPPassword} {
			if value, err := secretFromEnv(name); err != nil {
				return err
			} else if value != "" {
				env = append(env, name+"="+value)
			}
		}
		for _, name := range []string{"VISUAL", "EDITOR"} {
			if value := os.Getenv(name); value != "" {
				env = append(env, name+"="+value)
			}
		}
		// What went wrong was said already.
		if err := service.DoWith(cmd.Context(), os.Stdin, env, os.Stdout, os.Args[1:]...); err != nil {
			return errFailed
		}
		return nil
	}
}

// domainState says how the name is, and nothing when there is none or all is well.
func domainState(x app.HTTPS) string {
	switch {
	case !x.Enabled:
		return ""
	case x.State == app.HTTPSPending:
		return "The certificate of " + x.Domain + " is on its way, which takes a minute or two."
	case x.Error != "":
		text := "The certificate of " + x.Domain + " did not come: " + x.Error + "."
		if x.State == app.HTTPSIssued {
			text = "The certificate of " + x.Domain + " is good until " + x.NotAfter.Local().Format(time.DateOnly) + ", and the next one did not come yet: " + x.Error + "."
		}
		return text + " The server tries again by itself."
	case x.Resolves != nil && !*x.Resolves:
		return "The DNS of the server does not give the address of " + x.Domain + ". It can need some minutes, or the\nrouter hides names of private addresses: allow this one there."
	}
	return ""
}

// secretFromEnv also takes it out of there, so the tasks do not get it.
func secretFromEnv(name string) (string, error) {
	value, err := vault.SecretFromEnv(name)
	return strings.TrimSpace(value), errors.Join(err, os.Unsetenv(name), os.Unsetenv(name+"_FILE"))
}
