// Command firewall opens and closes ports with the firewall that the host
// already has, ufw or firewalld, and turns it on. Whatever it is asked, the SSH
// port in use stays open.
package main

import (
	"errors"
	"fmt"
	"net/netip"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/capikit/capiops/pkg/sdk"
)

func main() {
	// Not everybody who comes in has the directories of these programs.
	_ = os.Setenv("PATH", os.Getenv("PATH")+":/usr/sbin:/sbin")
	sdk.Main(func(r *sdk.Request) error { return run(r, findSSH(r, "/proc", os.Getpid())) })
}

// ports are one, when both are the same, or a range.
type ports struct {
	from, to int
	protocol string
}

func (p ports) text(between string) string {
	if p.from == p.to {
		return strconv.Itoa(p.from) + "/" + p.protocol
	}
	return fmt.Sprintf("%d%s%d/%s", p.from, between, p.to, p.protocol)
}

func (p ports) String() string { return p.text("-") }

// meets is whether some port is in both. Without protocol, it is any of them.
func (p ports) meets(o ports) bool {
	return p.from <= o.to && o.from <= p.to && (p.protocol == o.protocol || p.protocol == "" || o.protocol == "")
}

func (p ports) contains(o ports) bool {
	return p.from <= o.from && o.to <= p.to && (p.protocol == o.protocol || p.protocol == "")
}

func parsePorts(text, protocol string) (p ports, err error) {
	a, b, many := strings.Cut(strings.ReplaceAll(text, ":", "-"), "-")
	if !many {
		b = a
	}
	from, err1 := strconv.Atoi(strings.TrimSpace(a))
	to, err2 := strconv.Atoi(strings.TrimSpace(b))
	if err1 != nil || err2 != nil || from < 1 || to > 65535 || from > to {
		return p, fmt.Errorf("port: %q is not a port, from 1 to 65535, or a range like 8000-8010", text)
	}
	return ports{from, to, protocol}, nil
}

func tcp(port int) ports { return ports{port, port, "tcp"} }

// parseFrom takes an address or a network. The zero value is from anywhere.
func parseFrom(text string) (netip.Prefix, error) {
	if text == "" {
		return netip.Prefix{}, nil
	}
	if a, err := netip.ParseAddr(text); err == nil && a.Zone() == "" {
		return netip.PrefixFrom(a.Unmap(), a.Unmap().BitLen()), nil
	}
	p, err := netip.ParsePrefix(text)
	if err != nil {
		return p, fmt.Errorf("from: %q is not an address, like 10.0.0.5, or a network, like 10.0.0.0/8", text)
	}
	return p.Masked(), nil
}

// short is as the firewalls write it: without the size when it is one address.
func short(p netip.Prefix) string {
	if p.IsSingleIP() {
		return p.Addr().String()
	}
	return p.String()
}

// firewall is one of the programs.
type firewall interface {
	name() string
	on() (bool, error)
	// open and close leave alone what is already right.
	open(p ports, from netip.Prefix) error
	close(p ports, from netip.Prefix) error
	// turnOn comes only after the SSH ports are open in it.
	turnOn(s ssh) error
}

func run(r *sdk.Request, s ssh) error {
	texts, err := r.List("port")
	if err != nil {
		return err
	}
	protocol := r.Text("protocol")
	if protocol == "" {
		protocol = "tcp"
	}
	if protocol != "tcp" && protocol != "udp" {
		return fmt.Errorf("protocol: use tcp or udp, and not %q", protocol)
	}
	var all []ports
	for _, text := range texts {
		p, err := parsePorts(text, protocol)
		if err != nil {
			return err
		}
		all = append(all, p)
	}
	from, err := parseFrom(r.Text("from"))
	if err != nil {
		return err
	}
	enable, err := r.Flag("enabled")
	if err != nil {
		return err
	}
	state := r.Text("state")
	switch {
	case len(all) == 0 && (state != "" || from.IsValid()):
		return errors.New("say which port")
	case len(all) == 0 && !enable:
		return errors.New("nothing to do: say a port, or enabled: true to turn the firewall on")
	case len(all) > 0 && state != "open" && state != "closed":
		return errors.New("state: say open or closed")
	}
	if state == "closed" {
		if err := s.refuse(all); err != nil {
			return err
		}
	}
	f, err := find(r)
	if err != nil || f == nil {
		return err
	}
	on, err := f.on()
	if err != nil {
		return err
	}
	for _, p := range all {
		if state == "open" {
			err = f.open(p, from)
		} else {
			err = f.close(p, from)
		}
		if err != nil {
			return err
		}
	}
	if on {
		return nil
	}
	if !enable {
		r.Say(f.name() + " is off, so nothing is blocked: `enabled: true` turns it on")
		return nil
	}
	if len(s.ports) == 0 {
		return errors.New("the SSH port of this host was not found, so " + f.name() + " was not turned on: it could lock you out")
	}
	return f.turnOn(s)
}

// find gives the firewall that the host uses. Nil is that there is none yet, and
// this is only a check: an earlier step could be the one that installs it.
func find(r *sdk.Request) (firewall, error) {
	has := func(program string) bool {
		_, err := r.Run("sh", "-c", "command -v "+program)
		return err == nil
	}
	var all, active []firewall
	if has("ufw") {
		all = append(all, ufw{r})
	}
	if has("firewall-cmd") {
		all = append(all, &firewalld{r, map[string]string{}})
	}
	if len(all) > 0 {
		if id, err := r.Run("id", "-u"); err != nil || strings.TrimSpace(id) != "0" {
			return nil, errors.New("changing the firewall needs root: use sudo: true")
		}
	}
	for _, f := range all {
		on, err := f.on()
		if err != nil {
			return nil, err
		}
		if on {
			active = append(active, f)
		}
	}
	switch {
	case len(active) > 1:
		return nil, errors.New("ufw and firewalld are both on in this host, and one undoes the other: turn one of them off first")
	case len(active) == 1:
		return active[0], nil
	case len(all) > 0:
		return all[0], nil
	}
	const none = "this host has no firewall program. Install one in an earlier step, with the module package: ufw in Debian and Ubuntu, firewalld in Rocky and others like it"
	if r.Check {
		r.Say(none)
		return nil, nil
	}
	return nil, errors.New(none)
}

// ssh is by where people come in.
type ssh struct {
	ports  []int
	client netip.Addr // of this connection, when it is known
}

// refuse is for ports that would be closed.
func (s ssh) refuse(all []ports) error {
	udp := !slices.ContainsFunc(all, func(p ports) bool { return p.protocol == "tcp" })
	if udp {
		return nil
	}
	if len(s.ports) == 0 {
		return errors.New("the SSH port of this host was not found, so nothing was closed: it could be this one")
	}
	for _, p := range all {
		for _, port := range s.ports {
			if p.meets(tcp(port)) {
				return fmt.Errorf("%s was not closed: SSH uses the port %d, and you would be locked out of this host", p, port)
			}
		}
	}
	return nil
}

// reaches is whether an opening only for some is also for who is connected.
func (s ssh) reaches(from netip.Prefix) bool {
	return !from.IsValid() || s.client.IsValid() && from.Contains(s.client)
}
