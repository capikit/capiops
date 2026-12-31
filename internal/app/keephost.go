package app

import (
	"context"
	"errors"
	"fmt"
	"io/fs"

	"github.com/capikit/capiops/internal/project"
	"github.com/capikit/capiops/internal/proto"
	"github.com/capikit/capiops/internal/remote"
	"github.com/capikit/capiops/internal/store"
)

// keepHost is the step `host`: a host of the project in a file of its own. What
// a person wrote is never changed.
func (a *App) keepHost(ctx context.Context, h proto.Host, check bool) (changed bool, detail string, err error) {
	a.hosting.Lock() // many hosts can get here together
	defer a.hosting.Unlock()
	p, err := a.Project()
	if err != nil {
		return false, "", err
	}
	file, now := project.HostFile(h.Name), p.Hosts[h.Name]
	if now != nil && now.File != file {
		return false, "", fmt.Errorf("the host %s is in %s, that this step does not change: it only looks after the ones that it creates", h.Name, now.File)
	}
	text, mark, err := project.ReadText(a.Dir, file)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return false, "", err
	}
	if mark != "" && !project.MadeByTask(text) {
		return false, "", fmt.Errorf("%s was written by a person, so this step does not change it", file)
	}
	if h.Absent {
		return a.dropHost(ctx, p, h.Name, mark, check)
	}
	entry := project.HostEntry{Name: h.Name, Address: h.Address, User: h.User, Port: h.Port, Key: h.Key, Access: h.Access, Groups: h.Groups}
	if h.Access != "" {
		if err := a.forAccess(ctx, h.Access); err != nil {
			return false, "", err
		}
	}
	want := project.HostText(entry)
	if check && want != text {
		return true, "in " + file, nil
	}
	if h.Trust {
		id, err := a.identify(ctx, &project.Host{Name: h.Name, Address: h.Address, Access: project.Access{User: h.User, Port: h.Port}})
		if err != nil {
			return false, "", err
		}
		if err := id.Err(); err != nil {
			return false, "", err
		}
		if changed = !id.Known; changed && !check {
			if err := a.trust(ctx, h.Name, id, id.Fingerprint); err != nil {
				return false, "", err
			}
		}
		if changed {
			detail = "trusted " + id.Fingerprint
		}
	}
	if want == text {
		return changed, detail, nil
	}
	if err := a.agentGuard(ctx, file, want); err != nil {
		return false, "", err
	}
	return true, "in " + file, a.guarding(ctx, func() error {
		after, _, err := project.WriteText(a.Dir, file, want, mark)
		if err != nil {
			return err
		}
		action := "host create"
		if mark != "" {
			action = "host edit"
		}
		return a.changed(ctx, store.Change{Action: action, Target: h.Name, Before: mark, After: after, Detail: h.Address + ", in " + file})
	})
}

func (a *App) dropHost(ctx context.Context, p *project.Project, name, mark string, check bool) (bool, string, error) {
	h, file := p.Hosts[name], project.HostFile(name)
	if mark == "" {
		return false, "", nil
	}
	if check {
		return true, "from " + file, nil
	}
	if err := a.agentGuard(ctx, file, ""); err != nil {
		return false, "", err
	}
	err := a.guarding(ctx, func() error {
		if err := project.RemoveHosts(a.Dir, file, mark); err != nil {
			return err
		}
		return a.changed(ctx, store.Change{Action: "host delete", Target: name, Before: mark, Detail: "from " + file})
	})
	if err != nil || h == nil {
		return err == nil, "from " + file, err
	}
	// The next one with this address is another host, with another identity.
	for _, x := range p.Hosts {
		if x != h && samePlace(x, h) {
			return true, "from " + file, nil
		}
	}
	o, err := a.sshOptions()
	if err != nil {
		return false, "", err
	}
	return true, "from " + file, remote.Forget(ctx, h, o)
}
