package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"strings"
	"syscall"

	"github.com/capikit/capiops/internal/remote"
	"github.com/spf13/cobra"
)

func sshCmd(o *options) *cobra.Command {
	var s *remote.Session
	prepare := o.here(o.with, func(ctx context.Context, c *client, args []string) error {
		var more []string
		if len(args) > 1 {
			more = args[2:] // after the --
		}
		return c.unlocked(ctx, func() (err error) {
			s, err = c.app.SSH(ctx, args[0], o.sshConf, more)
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
			if s.Needs() {
				return stay(path, s)
			}
			// It takes the place of capiops, with the project already closed:
			// the keys and the exit code are the ones of ssh.
			return syscall.Exec(path, s.Args, s.Env)
		},
	}
	c.Flags().StringVar(&o.sshConf, "ssh-config", "", "another `file` instead of ~/.ssh/config")
	_ = c.MarkFlagFilename("ssh-config")
	c.Flags().SetInterspersed(false) // what comes after the host is not of capiops
	return c
}

// exitError is the code of another program, that already said what went wrong.
type exitError int

func (exitError) Error() string { return "ssh failed" }

// stay starts ssh in this same terminal, and gives it the secret from the memory
// of this program, that ends with it and with its code.
func stay(path string, s *remote.Session) error {
	defer s.Close()
	cmd := exec.Command(path, s.Args[1:]...)
	cmd.Env, cmd.Stdin, cmd.Stdout, cmd.Stderr = s.Env, os.Stdin, os.Stdout, os.Stderr
	// What is typed goes to both, and it is only for ssh.
	typed, told := make(chan os.Signal, 8), make(chan os.Signal, 8)
	signal.Notify(typed, os.Interrupt, syscall.SIGQUIT)
	signal.Notify(told, syscall.SIGTERM, syscall.SIGHUP)
	defer signal.Stop(typed)
	defer signal.Stop(told)
	if err := cmd.Start(); err != nil {
		return err
	}
	s.Started(cmd.Process)
	ended := make(chan error, 1)
	go func() { ended <- waitWith(cmd) }()
	for {
		select {
		case <-typed:
		case sign := <-told:
			_ = cmd.Process.Signal(sign)
		case err := <-ended:
			return err
		}
	}
}

// waitWith waits for a program that has this terminal. When it stops, as ssh does
// with ~^Z, this one stops with it, so that the shell gets the terminal back. What
// the shell does to go on is for both.
func waitWith(cmd *exec.Cmd) error {
	for {
		var is syscall.WaitStatus
		_, err := syscall.Wait4(cmd.Process.Pid, &is, syscall.WUNTRACED, nil)
		switch {
		case errors.Is(err, syscall.EINTR):
		case err != nil:
			return err
		case is.Stopped():
			_ = syscall.Kill(os.Getpid(), syscall.SIGSTOP)
		case is.Exited() && is.ExitStatus() == 0:
			return nil
		case is.Exited():
			return exitError(is.ExitStatus())
		case is.Signaled():
			return exitError(128 + int(is.Signal()))
		}
	}
}
