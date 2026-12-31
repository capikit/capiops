package app

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"os/exec"

	"github.com/capikit/capiops/internal/core"
	"github.com/capikit/capiops/internal/project"
	"github.com/capikit/capiops/internal/remote"
	"github.com/capikit/capiops/internal/store"
)

// SSH is the command that opens a host in this terminal. It gives the
// passwords to ssh, so it is only for this same program: the API never gives it.
func (a *App) SSH(ctx context.Context, name, sshConfig string, more []string) (*remote.Session, error) {
	_, h, err := a.oneHost(name)
	if err != nil {
		return nil, err
	}
	o, err := a.into(ctx, h, sshConfig)
	if err != nil {
		return nil, err
	}
	return remote.Terminal(ctx, h, o, more)
}

// Shell is a host opened in a browser, ready to start. Who opens it does what
// they want there, so it is in the audit before it opens.
func (a *App) Shell(ctx context.Context, name string) (*exec.Cmd, *remote.Session, error) {
	h, err := a.MayOpen(ctx, name)
	if err != nil {
		return nil, nil, err
	}
	o, err := a.into(ctx, h, "")
	if err != nil {
		return nil, nil, err
	}
	if err := a.changed(ctx, store.Change{Action: "terminal open", Target: name}); err != nil {
		return nil, nil, errors.New("the terminal was not opened, because that could not be written in the audit: who runs capiops can see why in its log")
	}
	return remote.Shell(ctx, h, o)
}

// MayOpen refuses a protected host: what is typed in a terminal cannot be
// approved before.
func (a *App) MayOpen(ctx context.Context, name string) (*project.Host, error) {
	p, h, err := a.oneHost(name)
	if err != nil {
		return nil, Invalid(err)
	}
	g, err := a.guardOf(ctx, p)
	if err != nil {
		return nil, err
	}
	if g.has(h) {
		return nil, denied("%s is protected, and nobody can approve what is typed in a terminal. Run a command or a task there, which waits for the approval", name)
	}
	return h, nil
}

func (a *App) oneHost(name string) (*project.Project, *project.Host, error) {
	p, err := a.Project()
	if err != nil {
		return nil, nil, err
	}
	h := p.Hosts[name]
	if h == nil {
		if _, group := p.Groups[name]; group || name == "all" {
			return nil, nil, fmt.Errorf("%q is a group: choose one host", name)
		}
		return nil, nil, fmt.Errorf("unknown host %q: see `cops host list`", name)
	}
	return p, h, nil
}

// into is how to get into a host, with its passwords.
func (a *App) into(ctx context.Context, h *project.Host, sshConfig string) (remote.Options, error) {
	with, err := a.sshOptions()
	if err != nil {
		return with, err
	}
	with.SSHConfig = cmp.Or(sshConfig, with.SSHConfig)
	used := &opened{}
	if with, err = core.Access(h, with, a.secret(ctx, used), a.credential(ctx, used)); err == nil {
		complain(a.Store.UseSecrets(ctx, used.all()))
	}
	return with, err
}
