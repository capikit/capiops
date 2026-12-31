package app

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io/fs"

	"github.com/capikit/capiops/internal/config"
	"github.com/capikit/capiops/internal/project"
	"github.com/capikit/capiops/internal/remote"
	"github.com/capikit/capiops/internal/service"
	"github.com/capikit/capiops/internal/store"
)

// NewHost is a host as a form asks for it.
type NewHost struct {
	Name         string   `json:"name"`
	Address      string   `json:"address"`
	User         string   `json:"user,omitempty"`
	Port         int      `json:"port,omitempty"`
	Groups       []string `json:"groups,omitempty"`
	Access       string   `json:"access,omitempty"`        // the name of a credential of the vault
	Password     string   `json:"password,omitempty"`      // goes to the vault
	SudoPassword string   `json:"sudo_password,omitempty"` // too
	Trust        string   `json:"trust,omitempty"`         // the fingerprint that the person confirmed
}

func (n NewHost) host() *project.Host {
	return &project.Host{Name: n.Name, Address: n.Address, Access: project.Access{User: n.User, Port: n.Port}}
}

func (a *App) sshOptions() (remote.Options, error) {
	conf, err := config.Load(config.Project, a.Dir)
	if err != nil {
		return remote.Options{}, Invalid(err)
	}
	return remote.Options{
		SSHConfig: conf.GetString(config.SSHConfig), KnownHosts: a.home.knownHosts(),
		Keep:   conf.GetBool(config.KeepHelper),
		Revise: a.revise(a.ctx),
		Share:  remote.Share{Seconds: conf.GetInt(config.SSHSeconds), Dir: a.home.sockets(), Scope: a.Dir},
	}, nil
}

// Identity asks a server who it is, before trusting it.
func (a *App) Identity(ctx context.Context, n NewHost) (remote.Identity, error) {
	if err := project.CheckAddress(n.Address, n.User); err != nil {
		return remote.Identity{}, Invalid(err)
	}
	return a.identify(ctx, n.host())
}

func (a *App) identify(ctx context.Context, h *project.Host) (remote.Identity, error) {
	o, err := a.sshOptions()
	if err != nil {
		return remote.Identity{}, err
	}
	id, err := remote.Identify(ctx, h, o)
	if err != nil {
		return id, Invalid(err)
	}
	// The files of a server are of its user, and root would take them from it.
	if a.home.Dir == service.Dir {
		for i, c := range id.Forget {
			id.Forget[i] = "sudo -u " + service.Name + " " + c
		}
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	a.seen = &id
	return id, nil
}

// confirmed is the identity that the person saw a moment ago, or a new look at
// the server when it was not in this program.
func (a *App) confirmed(ctx context.Context, n NewHost) (remote.Identity, error) {
	a.mu.Lock()
	id := a.seen
	a.seen = nil
	a.mu.Unlock()
	if id != nil && id.Fingerprint == n.Trust && id.Of(n.Address, n.Port) {
		return *id, nil
	}
	return a.Identity(ctx, n)
}

// HostIdentity is the one of a host that is in hosts.yaml already.
func (a *App) HostIdentity(ctx context.Context, name string) (remote.Identity, error) {
	h, err := a.host(name)
	if err != nil {
		return remote.Identity{}, err
	}
	return a.identify(ctx, h)
}

// TrustHost writes down the identity of a host, when it is the one that a
// person confirmed.
func (a *App) TrustHost(ctx context.Context, name, fingerprint string) error {
	id, err := a.HostIdentity(ctx, name)
	if err != nil {
		return err
	}
	return a.trust(ctx, name, id, fingerprint)
}

func (a *App) trust(ctx context.Context, name string, id remote.Identity, fingerprint string) error {
	o, err := a.sshOptions()
	if err != nil {
		return err
	}
	if err := remote.Trust(id, o, fingerprint); err != nil {
		return Invalid(err)
	}
	if id.Known {
		return nil
	}
	return a.changed(ctx, store.Change{Action: "host trust", Target: name, After: id.Fingerprint})
}

func (a *App) host(name string) (*project.Host, error) {
	p, err := a.Project()
	if err != nil {
		return nil, err
	}
	h := p.Hosts[name]
	if h == nil {
		return nil, fmt.Errorf("the host %q: %w", name, store.ErrNotFound)
	}
	return h, nil
}

// AddHost writes a host in hosts.yaml, and its passwords in the vault. The rest
// of the file stays as it is.
func (a *App) AddHost(ctx context.Context, n NewHost) error {
	return a.guarding(ctx, func() error { return a.addHost(ctx, n) })
}

func (a *App) addHost(ctx context.Context, n NewHost) error {
	if err := project.CheckAddress(n.Address, n.User); err != nil {
		return Invalid(err)
	}
	if n.Access != "" {
		if n.Password != "" {
			return Invalid(errors.New("give a credential of the vault or a password, but not both"))
		}
		if err := a.forAccess(ctx, n.Access); err != nil {
			return err
		}
	}
	text, mark, err := project.ReadText(a.Dir, project.HostsFile)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return Invalid(err)
	}
	secret := func(kind, value string) (string, error) {
		if value == "" {
			return "", nil
		}
		name := project.SecretName(kind + "_" + n.Name)
		_, _, err := a.Store.Secret(ctx, name)
		if errors.Is(err, store.ErrNotFound) {
			return name, nil
		}
		return name, cmp.Or(err, Invalid(fmt.Errorf("the vault already has a password called %s: choose another name for the host, or delete that one first", name)))
	}
	password, err := secret("ssh", n.Password)
	if err != nil {
		return err
	}
	sudo, err := secret("sudo", n.SudoPassword)
	if err != nil {
		return err
	}
	written, err := project.AddHost(a.Dir, text, project.HostEntry{Name: n.Name, Address: n.Address, User: n.User, Port: n.Port, Groups: n.Groups, Access: n.Access, Password: password, SudoPassword: sudo})
	if err != nil {
		return Invalid(err)
	}
	// Each part has its line. Without one, the host is still added, and said.
	var lost error
	missed := func(err error) error {
		if errors.Is(err, ErrUnrecorded) {
			lost, err = err, nil
		}
		return err
	}
	if n.Trust != "" {
		id, err := a.confirmed(ctx, n)
		if err != nil {
			return err
		}
		if err := missed(a.trust(ctx, n.Name, id, n.Trust)); err != nil {
			return err
		}
	}
	// The passwords first: a host without them would not work, and they alone do
	// no harm.
	for name, value := range map[string]string{password: n.Password, sudo: n.SudoPassword} {
		if name != "" {
			if err := missed(a.SetSecret(ctx, name, value)); err != nil {
				return err
			}
		}
	}
	after, _, err := project.WriteText(a.Dir, project.HostsFile, written, mark)
	if errors.Is(err, project.ErrConflict) {
		return err
	}
	if err != nil {
		return Invalid(err)
	}
	return cmp.Or(a.changed(ctx, store.Change{Action: "host create", Target: n.Name, Before: mark, After: after, Detail: n.Address + ", in " + project.HostsFile}), lost)
}
