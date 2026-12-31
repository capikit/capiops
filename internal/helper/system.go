package helper

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/capikit/capiops/internal/proto"
)

// manager is one way of installing packages. Each package is asked about by itself.
type manager struct {
	bin       string
	installed []string // asks for the version of a package, and fails without it
	refresh   []string
	install   []string
	upgrade   []string // of packages that are already installed
	remove    []string
}

var (
	// The host may be updating itself: wait for it, up to two minutes.
	aptWait    = "DPkg::Lock::Timeout=120"
	aptInstall = []string{"apt-get", "install", "-y", "-o", aptWait, "-o", "Dpkg::Options::=--force-confold"}
	rpm        = []string{"rpm", "-q", "--whatprovides"}
	managers   = []manager{
		{"apt-get", []string{"dpkg-query", "-W", "-f=${db:Status-Status} ${Version}"}, []string{"apt-get", "update"},
			aptInstall, aptInstall, []string{"apt-get", "remove", "-y", "-o", aptWait}},
		{"dnf", rpm, nil, []string{"dnf", "install", "-y"}, []string{"dnf", "upgrade", "-y"}, []string{"dnf", "remove", "-y"}},
		{"yum", rpm, nil, []string{"yum", "install", "-y"}, []string{"yum", "update", "-y"}, []string{"yum", "remove", "-y"}},
		{"zypper", rpm, []string{"zypper", "-n", "refresh"}, []string{"zypper", "-n", "install"}, []string{"zypper", "-n", "update"},
			[]string{"zypper", "-n", "remove"}},
		{"apk", []string{"apk", "list", "-I"}, []string{"apk", "update"}, []string{"apk", "add"}, []string{"apk", "add", "-u"}, []string{"apk", "del"}},
		{"pacman", []string{"pacman", "-Q"}, nil, []string{"pacman", "-S", "--noconfirm", "--needed"},
			[]string{"pacman", "-S", "--noconfirm", "--needed"}, []string{"pacman", "-R", "--noconfirm"}},
	}
)

func (s *session) pkg(p proto.Package) (changed bool, detail, output string, err error) {
	var m *manager
	for i := range managers {
		if _, err := exec.LookPath(managers[i].bin); err == nil {
			m = &managers[i]
			break
		}
	}
	if m == nil {
		return false, "", "", errors.New("no known package manager found")
	}

	all, done := s.lasting()
	defer done()
	absent, latest := p.State == "removed", p.State == "latest"
	var todo, old, fine []string
	before := map[string]string{}
	for _, name := range p.Names {
		before[name] = m.version(all, name)
		switch {
		case (before[name] == "") != absent:
			todo = append(todo, name)
		case latest:
			old = append(old, name)
		default:
			fine = append(fine, name)
		}
	}
	verb, past, how, cmd := "install", "installed", "already there", m.install
	if absent {
		verb, past, how, cmd = "remove", "removed", "not there", m.remove
	}
	if len(todo) > 0 {
		names := " " + strings.Join(todo, ", ")
		detail = s.did(past+names, verb+names) + s.rest(fine, how)
	}
	if len(todo) == 0 && !latest {
		return false, "", "", nil
	}
	if s.check {
		if len(old) > 0 { // knowing would need a new list of packages, which is a change
			detail = strings.TrimPrefix(detail+"; would update "+strings.Join(old, ", ")+" if there is a new version", "; ")
		}
		return true, detail, "", nil
	}

	// Not tied to the connection: stopping a package manager halfway can leave
	// the server's package database broken. Only a time_limit, that somebody
	// wrote, stops it.
	env := map[string]string{"DEBIAN_FRONTEND": "noninteractive", "LC_ALL": "C"}
	run := func(c []string, names ...string) (string, error) {
		return command(all, env, c[0], append(c[1:len(c):len(c)], names...)...)
	}
	refresh := func() error {
		out, err := patient(s.ctx, time.Second, func() (string, error) { return run(m.refresh) })
		if err != nil {
			output = out
			return fmt.Errorf("updating the package list: %w", err)
		}
		return nil
	}
	if latest && m.refresh != nil {
		if err := refresh(); err != nil {
			return false, "", output, err
		}
	}
	if len(todo) > 0 {
		if absent {
			todo = m.real(all, todo)
		}
		output, err = run(cmd, todo...)
		if err != nil && all.Err() == nil && p.State == "installed" && m.refresh != nil {
			// Usually an old package list: update it and try once more.
			if err := refresh(); err != nil {
				return false, "", output, err
			}
			output, err = run(cmd, todo...)
		}
	}
	if err == nil && len(old) > 0 {
		var out string
		out, err = run(m.upgrade, m.real(all, old)...)
		output = strings.TrimSpace(output + "\n" + out)
	}
	if err != nil {
		return false, "", output, fmt.Errorf("%s %s: %w", verb, strings.Join(p.Names, ", "), err)
	}
	var newer []string
	for _, name := range old {
		if m.version(all, name) != before[name] {
			newer = append(newer, name)
		}
	}
	if len(newer) > 0 {
		detail = strings.TrimPrefix(detail+"; updated "+strings.Join(newer, ", "), "; ")
	}
	return detail != "", detail, output, nil
}

// patient tries again while another program updates the package list, as Ubuntu
// does by itself after it starts: apt-get only waits by itself to install.
func patient(ctx context.Context, pause time.Duration, update func() (string, error)) (string, error) {
	for tries := 1; ; tries++ {
		out, err := update()
		if err == nil || tries > 120 || !strings.Contains(out, "Could not get lock /var/lib/apt/lists/") {
			return out, err
		}
		select {
		case <-ctx.Done():
			return out, ctx.Err()
		case <-time.After(pause):
		}
	}
}

// real gives the names of the packages that are installed: with rpm, curl can
// be the one called curl-minimal.
func (m *manager) real(ctx context.Context, names []string) []string {
	if m.installed[0] != "rpm" {
		return names
	}
	args := append([]string{"-q", "--whatprovides", "--qf", "%{NAME}\n"}, names...)
	out, err := command(ctx, map[string]string{"LC_ALL": "C"}, "rpm", args...)
	if err != nil {
		return names
	}
	return strings.Fields(out)
}

// version is empty for a package that is not installed.
func (m *manager) version(ctx context.Context, name string) string {
	out, err := command(ctx, map[string]string{"LC_ALL": "C"}, m.installed[0], append(m.installed[1:len(m.installed):len(m.installed)], name)...)
	if err != nil {
		return ""
	}
	if m.bin == "apt-get" {
		state, version, _ := strings.Cut(out, " ")
		if state != "installed" {
			return ""
		}
		return version
	}
	return out
}

// did is how each verb of systemctl is told.
var did = map[string][2]string{
	"enable":  {"set it to start at boot", "set it to start at boot"},
	"disable": {"set it not to start at boot", "set it not to start at boot"},
	"start":   {"started it", "start it"},
	"stop":    {"stopped it", "stop it"},
	"restart": {"restarted it", "restart it"},
	"reload":  {"reloaded it", "reload it"},
}

func (s *session) service(v proto.Service) (changed bool, detail, output string, err error) {
	if _, err := exec.LookPath("systemctl"); err != nil {
		return false, "", "", errors.New("this host does not use systemd")
	}
	ask := func(verb string) string {
		out, _ := command(s.ctx, nil, "systemctl", verb, v.Name)
		return out
	}

	var todo []string
	if v.Boot != "" && (ask("is-enabled") == "enabled") != (v.Boot == "enable") {
		todo = append(todo, v.Boot)
	}
	active := ask("is-active") == "active"
	switch v.State {
	case "running":
		if !active {
			todo = append(todo, "start")
		}
	case "stopped":
		if active {
			todo = append(todo, "stop")
		}
	case "restarted":
		todo = append(todo, "restart")
	case "reloaded":
		if active {
			todo = append(todo, "reload")
		} else {
			todo = append(todo, "start")
		}
	}
	if len(todo) == 0 {
		return false, "", "", nil
	}
	for i, verb := range todo {
		words := did[verb]
		if i == 0 {
			detail = s.did(words[0], words[1])
		} else {
			detail += " and " + words[map[bool]int{true: 1, false: 0}[s.check]]
		}
	}
	if s.check {
		return true, detail, "", nil
	}
	for _, verb := range todo {
		if output, err = command(s.ctx, nil, "systemctl", verb, v.Name); err != nil {
			return false, "", output, fmt.Errorf("systemctl %s %s: %w", verb, v.Name, err)
		}
	}
	return true, detail, output, nil
}
