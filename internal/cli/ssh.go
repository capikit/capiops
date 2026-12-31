package cli

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"syscall"

	"github.com/spf13/cobra"
)

func sshCmd(o *options) *cobra.Command {
	var line, env []string
	prepare := o.here(o.with, func(ctx context.Context, c *client, args []string) error {
		var more []string
		if len(args) > 1 {
			more = args[2:] // after the --
		}
		return c.unlocked(ctx, func() (err error) {
			line, env, err = c.app.SSH(ctx, args[0], o.sshConf, more)
			return err
		})
	})
	c := &cobra.Command{
		Use:   "ssh HOST [-- SSH OPTIONS]",
		Short: "Open a host in this terminal",
		Long: `Open a host in this terminal, with the address, the key and the password that
the project already has. What comes after -- goes to ssh as it is.

To run a command, use cops exec.`,
		Example: "  cops ssh web1\n  cops ssh db -- -L 5432:localhost:5432\n  cops ssh web1 -- -t htop",
		Args: func(_ *cobra.Command, args []string) error {
			switch {
			case len(args) == 0 && !interactive():
				return errors.New("say which host, as in: `cops ssh web1`")
			case len(args) < 2 || args[1] == "--":
			case strings.HasPrefix(args[1], "-"):
				return fmt.Errorf("the options of ssh go after --, as in: `cops ssh %s -- %s`", args[0], strings.Join(args[1:], " "))
			default:
				return fmt.Errorf("to run a command, use: `cops exec %s -- %s`", args[0], strings.Join(args[1:], " "))
			}
			return nil
		},
		ValidArgsFunction: o.hostNames(),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := prepare(cmd, args); err != nil {
				return err
			}
			path, err := exec.LookPath("ssh")
			if err != nil {
				return errors.New("this computer does not have the ssh program")
			}
			// It takes the place of capiops, with the project already closed:
			// the keys and the exit code are the ones of ssh.
			return syscall.Exec(path, line, env)
		},
	}
	c.Flags().StringVar(&o.sshConf, "ssh-config", "", "another `file` instead of ~/.ssh/config")
	_ = c.MarkFlagFilename("ssh-config")
	c.Flags().SetInterspersed(false) // what comes after the host is not of capiops
	return c
}
