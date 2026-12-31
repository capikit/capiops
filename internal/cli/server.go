package cli

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"strconv"

	"charm.land/huh/v2"
	"github.com/capikit/capiops/internal/app"
	"github.com/capikit/capiops/internal/config"
	"github.com/capikit/capiops/internal/lan"
	"github.com/capikit/capiops/internal/remote"
	"github.com/capikit/capiops/internal/service"
	"github.com/spf13/cobra"
)

func serverCmd() *cobra.Command {
	var listen string
	install := &cobra.Command{
		Use: "install", Short: "Install or update the server in this computer, and leave it always open", Args: takes(),
		Long: "Install a server in this computer, that keeps the projects, the passwords, the SSH key and the\nhistory. It is a service of systemd, with a user of its own, and its data is in\n" + service.Dir + ".\n\n" +
			"At the end it shows the address, and a code to register its administrator there. For another code:\n`sudo cops server setup`.\n\n" +
			"Run it again after changing the program, to update the server.\n\n" +
			"The server opens all the hosts that it looks after. Leave it on a private network or a VPN, never\nopen to the internet.",
		Example: "  sudo cops server install\n  sudo cops server install --listen 192.0.2.10:7070",
		RunE: func(cmd *cobra.Command, _ []string) error {
			return installServer(cmd.Context(), listen)
		},
	}
	install.Flags().StringVar(&listen, "listen", "", "the `address` where the others reach it, as 192.0.2.10:7070")
	installed := func(do func(ctx context.Context) error) func(*cobra.Command, []string) error {
		return func(cmd *cobra.Command, _ []string) error {
			if !service.Installed() {
				return errors.New("there is no server installed here. To install one: `sudo cops server install`")
			}
			return do(cmd.Context())
		}
	}
	var (
		follow bool
		lines  int
	)
	logs := &cobra.Command{
		Use: "logs", Short: "Show what the server tells", Args: takes(),
		RunE: installed(func(ctx context.Context) error {
			args := []string{"-u", service.Name, "--no-pager", "-n", strconv.Itoa(lines)}
			if follow {
				args = append(args, "-f")
			}
			return service.Show(ctx, "journalctl", args...)
		}),
	}
	logs.Flags().BoolVarP(&follow, "follow", "f", false, "go on showing what comes")
	logs.Flags().IntVarP(&lines, "lines", "n", 50, "how many of the last lines")
	var missing bool
	setup := &cobra.Command{
		Use: "setup", Short: "Show a code to register the administrator, or to choose another password for them", Args: takes(),
		Long: "Show the address of the server and a code, that registers its administrator in the browser. When\n" +
			"there is one already, who lost the password uses the code to choose another one.\n\n" +
			"The code is good for one hour, and only once. The one before it stops working. Only who can use\nsudo in this computer, or its Docker, gets one.",
		Example: "  sudo cops server setup\n  docker exec capiops cops server setup",
		RunE: func(cmd *cobra.Command, _ []string) error {
			// In a container this is the server already.
			if os.Getenv(envHome) != "" {
				return setupServer(cmd.Context(), missing)
			}
			return installed(func(ctx context.Context) error {
				if os.Geteuid() != 0 {
					return errors.New("only root gets this code: run it with sudo")
				}
				args := []string{"server", "setup"}
				if missing {
					args = append(args, "--missing")
				}
				return service.Do(ctx, os.Stdout, args...)
			})(cmd, nil)
		},
	}
	setup.Flags().BoolVar(&missing, "missing", false, "only say whether there is no administrator")
	_ = setup.Flags().MarkHidden("missing") // of the installation
	return thing("server", "The server itself, in the computer where it is", nil,
		install,
		setup,
		&cobra.Command{Use: "status", Short: "Show whether the server is open", Args: takes(), RunE: installed(func(ctx context.Context) error {
			return service.Show(ctx, "systemctl", "status", "--no-pager", "--lines=5", service.Name)
		})},
		logs,
		&cobra.Command{Use: "restart", Short: "Close the server and open it again. What is running there stops", Args: takes(), RunE: installed(func(ctx context.Context) error {
			return service.Show(ctx, "systemctl", "restart", service.Name)
		})},
		&cobra.Command{
			Use: "run", Short: "Open the server in this terminal, for a container or to try it", Args: takes(),
			RunE: func(cmd *cobra.Command, _ []string) error {
				if err := remote.MakeKey("capiops@" + hostname()); err != nil {
					aside().warn("could not make an SSH key, so the hosts need a password: %v", err)
				}
				return (&server{}).open(cmd.Context())
			},
		},
		&cobra.Command{
			Use: "uninstall", Short: "Take the service out. The data stays", Args: takes(),
			RunE: installed(func(ctx context.Context) error {
				if err := service.Ready(); err != nil {
					return err
				}
				if interactive() {
					ok, err := confirm("Take the server out of this computer?", "Nobody uses it anymore, and what is running stops. The data stays in "+service.Dir+".", "Take it out")
					if err != nil || !ok {
						return cmp.Or(err, errUnchanged)
					}
				}
				if err := service.Uninstall(ctx); err != nil {
					return err
				}
				out().done("The server is not here anymore", "")
				out().text("Its data stays in %s, with the user %s.", service.Dir, service.Name)
				return nil
			}),
		},
	)
}

func hostname() string {
	name, _ := os.Hostname()
	return name
}

func installServer(ctx context.Context, listen string) error {
	if err := service.Ready(); err != nil {
		return err
	}
	self, err := ownPath()
	if err != nil {
		return err
	}
	first := !app.IsHome(service.Dir)
	if listen != "" {
		if err := config.Check(config.Home, []byte(config.Listen+": \""+listen+"\"\n")); err != nil {
			return err
		}
	} else if first {
		if listen, err = whereToListen(lan.Places()); err != nil {
			return err
		}
	}
	if _, err := exec.LookPath("ssh"); err != nil {
		return errors.New("the server connects to the hosts with the program ssh, which is not on this computer: install it first (openssh-client, or openssh-clients in Rocky and Fedora)")
	}
	if err := service.Prepare(ctx, self, during); err != nil {
		return err
	}
	if listen != "" {
		if err := service.Do(ctx, os.Stdout, "config", "edit", config.Listen, listen); err != nil {
			return err
		}
	}
	if err := during("Opening the server", "Opened the server", func() error { return service.Start(ctx) }); err != nil {
		return fmt.Errorf("the server did not open. To see why: `sudo cops server logs`\n%w", err)
	}
	if !first {
		out().done("The server is updated and open", "")
		out().text("See it with `cops server status`.")
		return service.Do(ctx, os.Stdout, "server", "setup", "--missing")
	}
	out().done("The server is open, and comes back with this computer", "")
	out().print("\n")
	return service.Do(ctx, os.Stdout, "server", "setup")
}

// whereToListen never opens it to the internet by itself.
func whereToListen(all []lan.Place) (string, error) {
	const every = "0.0.0.0:" + usualPort
	public := false
	var options []huh.Option[string]
	for _, p := range all {
		note := ""
		if !lan.IsPrivate(p.IP) {
			public, note = true, ", open to the internet"
		}
		options = append(options, huh.NewOption(p.IP.String()+" ("+p.Network+note+")", net.JoinHostPort(p.IP.String(), usualPort)))
	}
	if len(all) < 2 && !public {
		return every, nil
	}
	if !interactive() {
		if public {
			return "", errors.New("this computer has an address on the internet, and the server opens all your hosts. Say the one of a private network or a VPN, as in: --listen 192.0.2.10:" + usualPort)
		}
		return every, nil
	}
	if !public {
		options = append([]huh.Option[string]{huh.NewOption("all of them", every)}, options...)
	}
	var out string
	err := ask(huh.NewSelect[string]().Title("From which network do you reach it?").Description("The server opens all your hosts: choose a private network or a VPN.").Options(options...).Value(&out))
	return out, err
}

// setupServer is for who has the directory of the server, that has the keys of
// everything already. With missing, it only says what to do when nobody
// registered, and never a code.
func setupServer(ctx context.Context, missing bool) (err error) {
	h, err := openHome(true)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, h.Close()) }()
	tell := out()
	if missing {
		needs, err := h.NeedsOwner(ctx)
		if err == nil && needs {
			tell.print("\n")
			tell.text("%s", noOwner)
		}
		return err
	}
	s := &server{conf: h.Conf}
	if s.ca, err = lan.OpenCA(h.Dir); err != nil {
		return err
	}
	addr, err := s.address()
	if err != nil {
		return err
	}
	at, err := net.ResolveTCPAddr("tcp", addr)
	if err != nil {
		return err
	}
	if at.IP == nil {
		at.IP = net.IPv4zero
	}
	owner, code, err := h.OwnerCode(ctx)
	if err != nil {
		return err
	}
	if owner == "" {
		tell.text("Register the administrator of this server: open the address in your browser, and type the code\nthere. You choose the name and the password.\n")
	} else {
		tell.text("The administrator here is %s. If you lost the password, open the address in your browser, choose\n\"I have a code\", and type the name and the code there. The current password works until then.\n", owner)
	}
	if err := s.links(tell, at); err != nil {
		return err
	}
	tell.value("The code, good for one hour and only once:", code)
	if owner != "" {
		return nil
	}
	where := at.IP
	if where.IsUnspecified() {
		where = lan.Address()
	}
	if where != nil {
		tell.value("Then, to use it from the terminal of your computer:", "cops login "+net.JoinHostPort(where.String(), strconv.Itoa(at.Port)))
	}
	tell.value("To get in the hosts, make a key in the vault of the project. One is enough for all of them:", "cops vault set production --kind ssh_key --user root --generate")
	if key := remote.PublicKey(); key != "" {
		tell.text("A host without `access` is entered with the key of this server itself. Only for those:\n")
		tell.letIn("each one", "", key)
	}
	return nil
}
