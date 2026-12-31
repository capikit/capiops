package cli

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/capikit/capiops/internal/api"
	"github.com/capikit/capiops/internal/app"
	"github.com/capikit/capiops/internal/remote"
	"github.com/capikit/capiops/internal/secret"
	"github.com/spf13/cobra"
)

func hostCreateCmd(o *options) *cobra.Command {
	var (
		in                           app.NewHost
		password, sudo, noCheck, yes bool
	)
	c := &cobra.Command{
		Use: "create NAME ADDRESS", Aliases: []string{"add"}, Short: "Add a host to hosts.yaml, and test the connection", Args: cobra.MaximumNArgs(2),
		Long: "Add a host to hosts.yaml, after showing you its identity, and test the connection. The test also\nleaves the host ready, so the first command there is already fast.\n\n" +
			"--access names a credential of the vault, which is how most hosts should be: one ssh_key can be\nfor all of them. To make one: `cops vault set production --kind ssh_key --generate`\n\n" +
			"Its own passwords, if there are any, go to the vault. Without a terminal, they come from stdin,\nand --trust says the identity that you expect.\n\n" +
			"--yes trusts the identity that the server shows, without asking. Use it for a server that you\nhave just made, or in a network that you trust: nobody compares it. When the identity of a\nknown server has changed, it still stops.",
		Example: "  cops host create web1 192.0.2.10 --access production\n  cops host create db 192.0.2.11 --user root --ask-password\n  cops host create web2 web2.example.com --group web\n  cops host create web3 192.0.2.12 --user root --yes",
		RunE: o.inside(func(ctx context.Context, c *client, args []string) error {
			if len(args) < 2 {
				return errors.New("say the name and the address, as in: `cops host create web1 192.0.2.10`")
			}
			in.Name, in.Address = args[0], args[1]
			c.recall(ctx)
			if !noCheck {
				if err := c.meet(ctx, &in, yes); err != nil {
					return err
				}
			}
			var err error
			if password {
				if in.Password, err = readSecret("the password of " + in.Name); err != nil {
					return err
				}
			}
			if sudo {
				if in.SudoPassword, err = readSecret("the sudo password of " + in.Name); err != nil {
					return err
				}
			}
			if password || sudo {
				if err := c.ready(ctx); err != nil {
					return err
				}
			}
			if err := c.unlocked(ctx, func() error { return c.Do(ctx, http.MethodPost, "/hosts", in, nil) }); err != nil {
				return err
			}
			s, added := o.say(), outcome{Kind: "host", Name: in.Name, Result: "created"}
			s.done("Host "+in.Name+" added", in.Address)
			var failed error
			if !noCheck && c.waitsOn(ctx, in.Name) {
				s.text("It is protected, so the connection was not tried. To try it: `cops exec %s -- uptime`", in.Name)
				return o.result(added)
			}
			if !noCheck {
				if failed = c.try(ctx, in.Name, sudo); failed == nil {
					s.next([2]string{"cops exec " + in.Name + " -- uptime", "run something there"})
					return o.result(added)
				}
			}
			if err := c.howToLetIn(ctx, in, failed); err != nil {
				return err
			}
			if failed != nil {
				return errors.Join(o.result(added), fmt.Errorf("the host was added, but the test did not work: %w. Test it again with `cops exec %s -- uptime`", failed, in.Name))
			}
			s.next([2]string{"cops exec " + in.Name + " -- uptime", "test it"})
			return o.result(added)
		}),
	}
	f := c.Flags()
	f.StringVar(&in.User, "user", "", "who gets in, like root (default: the one that ssh uses)")
	f.IntVar(&in.Port, "port", 0, "the port of SSH (default: 22)")
	f.StringSliceVar(&in.Groups, "group", nil, "groups of the host, separated by commas")
	f.StringVar(&in.Access, "access", "", "the `name` of the credential of the vault to get in with: an ssh_key or a login")
	f.BoolVar(&password, "ask-password", false, "it gets in with a password, instead of an SSH key")
	f.BoolVar(&sudo, "ask-sudo-password", false, "sudo asks for a password there")
	f.StringVar(&in.Trust, "trust", "", "the `fingerprint` that the server has to have, to not ask")
	f.BoolVar(&noCheck, "no-check", false, "add it without connecting to it now")
	f.BoolVarP(&yes, "yes", "y", false, "trust the identity that the server shows, without asking")
	c.MarkFlagsMutuallyExclusive("trust", "no-check", "yes")
	c.MarkFlagsMutuallyExclusive("access", "ask-password")
	_ = c.RegisterFlagCompletionFunc("access", o.credentials())
	return c
}

// howToLetIn says how a new host learns the key that capiops gets in with, which
// can be of its group or of the defaults, and not only its own. One that is there
// already is never made again: the other hosts would not know it.
func (c *client) howToLetIn(ctx context.Context, in app.NewHost, failed error) error {
	s := c.say()
	var all []api.Host
	if err := c.Do(ctx, http.MethodGet, "/hosts", nil, &all); err != nil {
		return err
	}
	i := slices.IndexFunc(all, func(h api.Host) bool { return h.Name == in.Name })
	if i < 0 {
		return nil
	}
	h := all[i]
	if h.Credential != "" {
		if failed == nil {
			return nil
		}
		x, err := c.secret(ctx, string(h.Credential))
		if err != nil || x.Kind != secret.SSHKey {
			return nil // the reason of the failure is enough
		}
		s.text("\n%s may not have the key of %s yet.", in.Name, x.Name)
		s.letIn(in.Name, cmp.Or(h.User, x.Fields[secret.User]), x.Fields[secret.PublicKey])
		return nil
	}
	if h.Access.Password != "" {
		return nil
	}
	var st app.Status
	err := c.home.Do(ctx, http.MethodGet, "/status", nil, &st)
	switch {
	case err == nil && st.SSHKey != "":
		who := "This server"
		if c.at != nil {
			who = c.at.Name
		}
		how := "`cops vault set production --kind ssh_key --generate`, and then --access production"
		if have := c.toAccess(ctx); len(have) > 0 {
			how = "write in it `access: " + strings.Join(have, "`, or `access: ") + "`"
		}
		s.text("A credential of the vault is one way for all the hosts, and does not depend on this server:\n%s\n", how)
		s.text("%s gets in with its own SSH key, which `cops status` shows. %s may not have it yet.", who, in.Name)
		s.letIn(in.Name, h.User, st.SSHKey)
	case failed != nil && c.at == nil && strings.Contains(failed.Error(), "did not accept your SSH key"):
		s.print("\n")
		s.value("To get in with your SSH key, "+in.Name+" has to know it. If it takes a password, this puts it there:", copyKey(in))
	}
	return nil
}

// toAccess are the names of the credentials that the vault has for hosts.
func (c *client) toAccess(ctx context.Context) (out []string) {
	all, _ := c.allSecrets(ctx) // without the right to see them, there is nothing to say
	for _, x := range all {
		if x.About().ForAccess() == nil {
			out = append(out, x.Name)
		}
	}
	return out[:min(len(out), 3)]
}

// copyKey is the command of ssh that teaches the key of a person to a host.
func copyKey(h app.NewHost) string {
	line := "ssh-copy-id "
	if h.Port != 0 {
		line += fmt.Sprintf("-p %d ", h.Port)
	}
	if h.User != "" {
		line += h.User + "@"
	}
	return line + h.Address
}

func hostTrustCmd(o *options) *cobra.Command {
	var (
		expected string
		yes      bool
	)
	c := &cobra.Command{
		Use: "trust NAME", Short: "See the identity of a host, and trust it", Args: takes("NAME"),
		Long:              "See the identity of a host, and trust it. It is only asked for a host that was not added with\n`cops host create`, which already does this.",
		ValidArgsFunction: o.hostNames(),
		RunE: o.with(func(ctx context.Context, c *client, args []string) error {
			path := "/hosts/" + url.PathEscape(args[0]) + "/identity"
			var id remote.Identity
			if err := c.Do(ctx, http.MethodGet, path, nil, &id); err != nil {
				return err
			}
			if id.Known {
				o.say().done(args[0]+" is known already, and it is still the same", "")
				return o.result(outcome{Kind: "host", Name: args[0], Result: "unchanged"})
			}
			fingerprint := expected
			if err := c.believe(id, &fingerprint, args[0], yes); err != nil {
				return err
			}
			if err := c.Do(ctx, http.MethodPut, path, api.Trust{Trust: fingerprint}, nil); err != nil {
				return err
			}
			o.say().done(args[0]+" is trusted now", "")
			o.say().next([2]string{"cops exec " + args[0] + " -- uptime", "test it"})
			return o.result(outcome{Kind: "host", Name: args[0], Result: "trusted"})
		}),
	}
	c.Flags().StringVar(&expected, "trust", "", "the `fingerprint` that it has to have, to not ask")
	c.Flags().BoolVarP(&yes, "yes", "y", false, "trust the identity that it shows, without asking")
	c.MarkFlagsMutuallyExclusive("trust", "yes")
	return c
}

// waitsOn says whether what runs on a host has to be approved.
func (c *client) waitsOn(ctx context.Context, name string) bool {
	var plan api.Planned
	err := c.Do(ctx, http.MethodPost, "/plan", app.RunRequest{Command: "true", Hosts: []string{name}}, &plan)
	return err == nil && len(plan.Waits) > 0
}

// try connects to a host, and with sudo when it has a password for that. It
// leaves the helper there, which makes the next command fast.
func (c *client) try(ctx context.Context, name string, sudo bool) error {
	var started api.Started
	if err := c.unlocked(ctx, func() error {
		return c.Do(ctx, http.MethodPost, "/runs", app.RunRequest{Command: "true", Hosts: []string{name}, Sudo: sudo}, &started)
	}); err != nil {
		return err
	}
	said := ""
	return during("Connecting to "+name, "Connected to "+name, func() error {
		run, err := c.Follow(ctx, fmt.Sprintf("/runs/%d/events", started.ID), func(e app.Event) {
			if e.Error != "" {
				said = e.Error
			}
		})
		if err != nil {
			return err
		}
		if run.Summary == nil || !run.Summary.Well() {
			return errors.New(cmp.Or(said, "see it with `cops execution list`"))
		}
		return nil
	})
}

// meet shows who the server is, for a person to say that it is theirs.
func (c *client) meet(ctx context.Context, in *app.NewHost, yes bool) error {
	var id remote.Identity
	if err := during("Looking for "+in.Address, "Found "+in.Address, func() error {
		return c.Do(ctx, http.MethodPost, "/hosts/identity", api.Server{Address: in.Address, Port: in.Port}, &id)
	}); err != nil {
		return fmt.Errorf("%w. To add it anyway, use --no-check", err)
	}
	if id.Known {
		in.Trust = ""
		return nil
	}
	return c.believe(id, &in.Trust, in.Address, yes)
}

// believe asks whether an identity is the right one, unless it was said. With
// yes, a new one is taken as it is, and shown; one that changed never is.
func (c *client) believe(id remote.Identity, trust *string, name string, yes bool) error {
	switch {
	case id.Changed:
		return id.Err()
	case *trust != "":
		return nil // the API compares
	}
	*trust = id.Fingerprint
	if yes {
		aside().text("Trusting %s without asking: %s", name, id.Fingerprint)
		return nil
	}
	if !interactive() {
		return fmt.Errorf("nobody has confirmed the identity of this server yet. If it is this one, use --trust with it, or --yes to trust what it shows:\n%s", id.Fingerprint)
	}
	ok, err := confirm("Is this your server?", "It is the first time that "+c.computer()+" talks to "+name+". Its identity ("+id.Type+") is:\n\n"+id.Fingerprint, "Yes, it is mine")
	if err == nil && !ok {
		err = errUnchanged
	}
	return err
}
