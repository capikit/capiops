package app

import (
	"cmp"
	"context"
	"fmt"

	"github.com/capikit/capiops/internal/core"
	"github.com/capikit/capiops/internal/project"
	"github.com/capikit/capiops/internal/remote"
)

// SSH is the command that opens a host in this terminal. It has the passwords,
// so it is only for this same program: the API never gives it.
func (a *App) SSH(ctx context.Context, name, sshConfig string, more []string) (args, env []string, err error) {
	p, err := a.Project()
	if err != nil {
		return nil, nil, err
	}
	with, err := a.sshOptions()
	if err != nil {
		return nil, nil, err
	}
	with.SSHConfig = cmp.Or(sshConfig, with.SSHConfig)
	h := p.Hosts[name]
	if h == nil {
		if _, group := p.Groups[name]; group || name == "all" {
			return nil, nil, fmt.Errorf("%q is a group: choose one host", name)
		}
		return nil, nil, fmt.Errorf("unknown host %q: see `cops host list`", name)
	}
	o, err := core.Access(h, with, project.Secrets(a.secret(ctx)))
	if err != nil {
		return nil, nil, err
	}
	args, env = remote.Terminal(ctx, h, o, more)
	return args, env, nil
}
