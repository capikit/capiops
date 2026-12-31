package cli

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/capikit/capiops/internal/api"
	"github.com/capikit/capiops/internal/app"
	"github.com/capikit/capiops/internal/remote"
	"github.com/capikit/capiops/internal/vault"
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
			"Its passwords, if there are any, go to the vault. Without a terminal, they come from stdin,\nand --trust says the identity that you expect.\n\n" +
			"--yes trusts the identity that the server shows, without asking. Use it for a server that you\nhave just made, or in a network that you trust: nobody compares it. When the identity of a\nknown server has changed, it still stops.",
		Example: "  cops host create web1 192.0.2.10 --user root --ask-password\n  cops host create web2 web2.example.com --group web\n  cops host create web3 192.0.2.12 --user root --yes",
		RunE: o.inside(func(ctx context.Context, c *client, args []string) error {
			if len(args) < 2 {
				return errors.New("say the name and the address, as in: cops host create web1 192.0.2.10")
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
				var st vault.Status
				if err := c.home.Do(ctx, http.MethodGet, "/vault", nil, &st); err != nil {
					return err
				}
				if !st.Exists {
					if err := c.create(ctx); err != nil {
						return err
					}
				}
			}
			if err := c.unlocked(ctx, func() error { return c.Do(ctx, http.MethodPost, "/hosts", in, nil) }); err != nil {
				return err
			}
			fmt.Printf("%s added.\n", in.Name)
			var failed error
			if !noCheck && c.waitsOn(ctx, in.Name) {
				fmt.Printf("It is protected, so the connection was not tried. To try it: cops exec %s -- uptime\n", in.Name)
				return nil
			}
			if !noCheck {
				if failed = c.try(ctx, in.Name, sudo); failed == nil {
					fmt.Printf("The connection works. Run something there with `cops exec %s -- uptime`.\n", in.Name)
					return nil
				}
			}
			if !password && c.at != nil {
				var st app.Status
				if err := c.home.Do(ctx, http.MethodGet, "/status", nil, &st); err == nil && st.SSHKey != "" {
					fmt.Printf("%s gets in with its own SSH key. If it is not there yet, put this line in the ~/.ssh/authorized_keys\nof %s:\n\n  %s\n\n", c.at.Name, in.Name, st.SSHKey)
				}
			}
			if failed != nil && !password && c.at == nil && strings.Contains(failed.Error(), "did not accept your SSH key") {
				fmt.Printf("\nTo get in with your SSH key, %s has to know it. If it takes a password, this puts it there:\n\n  %s\n\n", in.Name, copyKey(in))
			}
			if failed != nil {
				return fmt.Errorf("the host was added, but the test did not work: %w. Test it again with `cops exec %s -- uptime`", failed, in.Name)
			}
			fmt.Printf("Test it with `cops exec %s -- uptime`.\n", in.Name)
			return nil
		}),
	}
	f := c.Flags()
	f.StringVar(&in.User, "user", "", "who gets in, like root (default: the one that ssh uses)")
	f.IntVar(&in.Port, "port", 0, "the port of SSH (default: 22)")
	f.StringSliceVar(&in.Groups, "group", nil, "groups of the host, separated by commas")
	f.BoolVar(&password, "ask-password", false, "it gets in with a password, instead of an SSH key")
	f.BoolVar(&sudo, "ask-sudo-password", false, "sudo asks for a password there")
	f.StringVar(&in.Trust, "trust", "", "the `fingerprint` that the server has to have, to not ask")
	f.BoolVar(&noCheck, "no-check", false, "add it without connecting to it now")
	f.BoolVarP(&yes, "yes", "y", false, "trust the identity that the server shows, without asking")
	c.MarkFlagsMutuallyExclusive("trust", "no-check", "yes")
	return c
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
				fmt.Printf("%s is known already, and it is still the same.\n", args[0])
				return nil
			}
			fingerprint := expected
			if err := c.believe(id, &fingerprint, args[0], yes); err != nil {
				return err
			}
			if err := c.Do(ctx, http.MethodPut, path, api.Trust{Trust: fingerprint}, nil); err != nil {
				return err
			}
			fmt.Printf("%s is trusted now. Test it with `cops exec %s -- uptime`.\n", args[0], args[0])
			return nil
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
		if run.Summary == nil || run.Summary.Failed() > 0 {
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
		fmt.Printf("Trusting %s without asking: %s\n", name, id.Fingerprint)
		return nil
	}
	if !interactive() {
		return fmt.Errorf("nobody has confirmed the identity of this server yet. If it is this one, use --trust with it, or --yes to trust what it shows:\n%s", id.Fingerprint)
	}
	ok, err := confirm("Is this your server?", "It is the first time that "+c.computer()+" talks to "+name+". Its identity ("+id.Type+") is:\n\n"+id.Fingerprint, "Yes, it is mine")
	if err == nil && !ok {
		err = errors.New("nothing was changed")
	}
	return err
}
