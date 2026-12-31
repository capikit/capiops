package main

import (
	"errors"
	"fmt"
	"net/netip"
	"slices"
	"strings"

	"github.com/capikit/capiops/pkg/sdk"
)

// firewalld takes near half a second to answer anything, so what it said is
// kept until something changes.
type firewalld struct {
	*sdk.Request
	known map[string]string
}

func (*firewalld) name() string { return "firewalld" }

func (f *firewalld) ask(name string, args ...string) (string, error) {
	key := name + " " + strings.Join(args, " ")
	if said, ok := f.known[key]; ok {
		return said, nil
	}
	said, err := f.Run(name, args...)
	said = strings.TrimSpace(said)
	if err == nil {
		f.known[key] = said
	}
	return said, err
}

// tell is for what changes something.
func (f *firewalld) tell(name string, args ...string) error {
	f.known = map[string]string{}
	_, err := f.Run(name, args...)
	return err
}

func (f *firewalld) running() bool {
	said, _ := f.ask("systemctl", "is-active", "firewalld")
	return said == "active"
}

// on is also that it starts with the host: otherwise it is on only until then.
func (f *firewalld) on() (bool, error) {
	said, _ := f.ask("systemctl", "is-enabled", "firewalld")
	return said == "enabled" && f.running(), nil
}

// layer is how to talk to the configuration in use, or to the one that stays
// for the next start.
type layer []string

func (f *firewalld) layers() []layer {
	if f.running() {
		return []layer{{"firewall-cmd", "--permanent"}, {"firewall-cmd"}}
	}
	return []layer{{"firewall-offline-cmd"}}
}

func (l layer) with(args ...string) []string { return append(slices.Clone(l[1:]), args...) }

func (f *firewalld) defaultZone() (string, error) {
	program := "firewall-offline-cmd"
	if f.running() {
		program = "firewall-cmd"
	}
	return f.ask(program, "--get-default-zone")
}

// zone is what matters of one.
type zone struct {
	open     []opened // for everyone
	rules    []string
	denies   string // one of the rules, if any
	networks bool   // it has some
	sources  []string
}

type opened struct {
	ports ports
	how   string // empty when it is a port
}

func (z *zone) opens(p ports) bool {
	return slices.ContainsFunc(z.open, func(o opened) bool { return o.ports.contains(p) })
}

func (f *firewalld) zones(l layer) (map[string]*zone, error) {
	text, err := f.ask(l[0], l.with("--list-all-zones")...)
	if err != nil {
		return nil, err
	}
	all := map[string]*zone{}
	z := &zone{}
	for line := range strings.Lines(text) {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		if line[0] != ' ' && line[0] != '\t' { // public (default, active)
			z = &zone{}
			all[strings.Fields(line)[0]] = z
			continue
		}
		if strings.HasPrefix(trimmed, "rule ") {
			z.rules = append(z.rules, trimmed)
			if strings.Contains(trimmed, " reject") || strings.Contains(trimmed, " drop") {
				z.denies = trimmed
			}
			continue
		}
		what, value, _ := strings.Cut(trimmed, ":")
		value = strings.TrimSpace(value)
		switch what {
		case "target":
			if value == "ACCEPT" {
				z.open = append(z.open, opened{ports{1, 65535, ""}, "the zone itself, that lets everything in,"})
			}
		case "interfaces":
			z.networks = value != ""
		case "sources":
			z.sources = strings.Fields(value)
		case "ports":
			err = errors.Join(err, z.add(value, ""))
		case "services":
			for _, service := range strings.Fields(value) {
				said, wrong := f.ask(l[0], l.with("--info-service="+service)...)
				err = errors.Join(err, wrong)
				for line := range strings.Lines(said) {
					if list, ok := strings.CutPrefix(strings.TrimSpace(line), "ports:"); ok {
						err = errors.Join(err, z.add(list, "the service "+service))
					}
				}
			}
		}
	}
	return all, err
}

func (z *zone) add(list, how string) error {
	for text := range strings.FieldsSeq(list) {
		number, protocol, _ := strings.Cut(text, "/")
		p, err := parsePorts(number, protocol)
		if err != nil {
			return err
		}
		z.open = append(z.open, opened{p, how})
	}
	return nil
}

// rule is an opening only for some.
func rule(p ports, from netip.Prefix) string {
	family := "ipv4"
	if from.Addr().Is6() {
		family = "ipv6"
	}
	number, _, _ := strings.Cut(p.String(), "/")
	return fmt.Sprintf(`rule family="%s" source address="%s" port port="%s" protocol="%s" accept`, family, short(from), number, p.protocol)
}

func opening(p ports, from netip.Prefix) string {
	if from.IsValid() {
		return "rich-rule=" + rule(p, from)
	}
	return "port=" + p.String()
}

// look gives the default zone in each layer.
func (f *firewalld) look() (name string, layers []layer, zones []*zone, err error) {
	if name, err = f.defaultZone(); err != nil {
		return name, nil, nil, err
	}
	layers = f.layers()
	for _, l := range layers {
		all, err := f.zones(l)
		if err != nil {
			return name, nil, nil, err
		}
		if all[name] == nil {
			return name, nil, nil, fmt.Errorf("firewalld does not say what its zone %s has", name)
		}
		zones = append(zones, all[name])
	}
	return name, layers, zones, nil
}

func (f *firewalld) open(p ports, from netip.Prefix) error {
	name, layers, zones, err := f.look()
	if err != nil {
		return err
	}
	var without []layer
	for i, z := range zones {
		if z.opens(p) || from.IsValid() && slices.Contains(z.rules, rule(p, from)) {
			continue
		}
		if z.denies != "" {
			return fmt.Errorf("the zone %s of firewalld has a rule that comes first and could keep %s closed: %s", name, p, z.denies)
		}
		without = append(without, layers[i])
	}
	return f.each(without, "opened "+said(p, from), "--zone="+name, "--add-"+opening(p, from))
}

func (f *firewalld) each(all []layer, what string, args ...string) error {
	if len(all) == 0 {
		return nil
	}
	return f.Change(what, func() error {
		for _, l := range all {
			if err := f.tell(l[0], l.with(args...)...); err != nil {
				return err
			}
		}
		return nil
	})
}

func (f *firewalld) close(p ports, from netip.Prefix) error {
	name, layers, zones, err := f.look()
	if err != nil {
		return err
	}
	var with []layer
	for i, z := range zones {
		// First what this cannot close, so that it is not done by half.
		for _, o := range z.open {
			switch {
			case !o.ports.meets(p):
			case o.how != "":
				return fmt.Errorf("in the zone %s of firewalld, %s also opens %s, so it was not closed", name, o.how, said(p, from))
			case from.IsValid() || o.ports != p:
				return fmt.Errorf("in the zone %s of firewalld, %s is open, and that is not the same as %s, so it was not closed. To close it, say exactly what is open", name, o.ports, said(p, from))
			default:
				with = append(with, layers[i])
			}
		}
		if from.IsValid() && slices.Contains(z.rules, rule(p, from)) {
			with = append(with, layers[i])
		}
	}
	return f.each(with, "closed "+said(p, from), "--zone="+name, "--remove-"+opening(p, from))
}

func (f *firewalld) turnOn(s ssh) error {
	base, err := f.defaultZone()
	if err != nil {
		return err
	}
	given := f.networkManager()
	need := map[string][]layer{} // what to open, and where
	var order [][2]string        // the zone and the port
	for _, l := range f.layers() {
		all, err := f.zones(l)
		if err != nil {
			return err
		}
		for name, z := range all {
			network := name == base || z.networks || slices.Contains(given, name)
			if !network && len(z.sources) == 0 {
				continue // nobody comes in by it
			}
			if network && z.denies != "" {
				return fmt.Errorf("firewalld was not turned on: a rule of its zone %s can close SSH: %s", name, z.denies)
			}
			for _, port := range s.ports {
				p := tcp(port)
				if z.opens(p) {
					continue
				}
				if !network && !s.outside(z.sources) {
					return fmt.Errorf("firewalld was not turned on: its zone %s, for %s, does not let SSH in by the port %d, and you could be there", name, strings.Join(z.sources, " "), port)
				}
				if network {
					key := [2]string{name, p.String()}
					if need[name+" "+p.String()] == nil {
						order = append(order, key)
					}
					need[name+" "+p.String()] = append(need[name+" "+p.String()], l)
				}
			}
		}
	}
	slices.SortFunc(order, func(a, b [2]string) int { return slices.Compare(a[:], b[:]) })
	for _, x := range order {
		what := "opened " + x[1] + " for SSH"
		if x[0] != base {
			what += " in the zone " + x[0]
		}
		if err := f.each(need[x[0]+" "+x[1]], what, "--zone="+x[0], "--add-port="+x[1]); err != nil {
			return err
		}
	}
	return f.Change("turned firewalld on", func() error {
		err := f.tell("systemctl", "enable", "--now", "firewalld")
		if err == nil {
			err = f.checkSSH(s, base)
		}
		if err != nil {
			_ = f.tell("systemctl", "disable", "--now", "firewalld")
		}
		return err
	})
}

// checkSSH looks at what is in use, and not only at what was written.
func (f *firewalld) checkSSH(s ssh, base string) error {
	if !f.running() {
		return errors.New("firewalld did not turn on")
	}
	all, err := f.zones(layer{"firewall-cmd"})
	if err != nil {
		return err
	}
	for _, port := range s.ports {
		if all[base] == nil || !all[base].opens(tcp(port)) {
			return fmt.Errorf("firewalld did not open the port %d of SSH, so it was turned off again", port)
		}
	}
	return nil
}

// networkManager are the zones that it will give to the networks.
func (f *firewalld) networkManager() (zones []string) {
	all, _ := f.ask("nmcli", "-g", "UUID", "connection", "show")
	for id := range strings.FieldsSeq(all) {
		if zone, _ := f.ask("nmcli", "-g", "connection.zone", "connection", "show", id); zone != "" {
			zones = append(zones, zone)
		}
	}
	return zones
}

// outside is whether who is connected is surely in none of these.
func (s ssh) outside(sources []string) bool {
	return s.client.IsValid() && !slices.ContainsFunc(sources, func(text string) bool {
		p, err := parseFrom(text)
		return err != nil || p.Contains(s.client)
	})
}
