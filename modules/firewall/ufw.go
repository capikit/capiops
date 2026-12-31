package main

import (
	"errors"
	"fmt"
	"net/netip"
	"os"
	"slices"
	"strings"

	"github.com/capikit/capiops/pkg/sdk"
)

type ufw struct{ *sdk.Request }

var ufwDefaults = "/etc/default/ufw"

func (ufw) name() string { return "ufw" }

func (u ufw) on() (bool, error) {
	out, err := u.Run("ufw", "status")
	return strings.Contains(out, "Status: active"), err
}

// setting is one of the file with the ones of ufw.
func (u ufw) setting(name string) string {
	b, _ := os.ReadFile(ufwDefaults)
	for line := range strings.Lines(string(b)) {
		if value, ok := strings.CutPrefix(strings.TrimSpace(line), name+"="); ok {
			return strings.ToLower(strings.Trim(value, `"'`))
		}
	}
	return ""
}

// ufwRule is what matters of one that `ufw show added` says. The ones of routes
// and of what goes out are not here.
type ufwRule struct {
	text  string // after "ufw", as somebody would write it
	deny  bool
	ports []ports // none is all of them
	from  netip.Prefix
	odd   bool // it is only for an interface, or an address of the host
}

func (u ufw) rules() ([]ufwRule, error) {
	out, err := u.Run("ufw", "show", "added")
	if err != nil {
		return nil, err
	}
	var all []ufwRule
	for line := range strings.Lines(out) {
		text, ok := strings.CutPrefix(strings.TrimSpace(line), "ufw ")
		if !ok {
			continue
		}
		text, _, _ = strings.Cut(text, " comment ")
		rule, in, err := u.parse(text)
		if err != nil {
			return nil, err
		}
		if in {
			all = append(all, rule)
		}
	}
	return all, nil
}

func (u ufw) parse(text string) (rule ufwRule, in bool, err error) {
	words := strings.Fields(text)
	rule.text = text
	if len(words) < 2 || !slices.Contains([]string{"allow", "limit", "deny", "reject"}, words[0]) {
		return rule, false, nil // of a route
	}
	rule.deny = words[0] == "deny" || words[0] == "reject"
	words = words[1:]
	protocol, target, app := "", "", ""
	for i := 0; i < len(words); i++ {
		next := ""
		if i+1 < len(words) {
			next = words[i+1]
		}
		switch word := words[i]; word {
		case "out":
			return rule, false, nil
		case "in", "log", "log-all":
			continue
		case "on":
			rule.odd = true
		case "from":
			if next == "any" {
				break
			}
			if rule.from, err = parseFrom(next); err != nil {
				return rule, false, fmt.Errorf("the rule %q of ufw was not understood", text)
			}
			if i+3 < len(words) && (words[i+2] == "port" || words[i+2] == "app") { // from where it leaves
				rule.odd = true
				i += 2
			}
		case "to":
			rule.odd = rule.odd || next != "any"
		case "port":
			target = next
		case "proto":
			protocol = next
		case "app":
			app = strings.Join(words[i+1:], " ")
			i = len(words)
		default: // short: 80/tcp, or the name of an application
			short, p, _ := strings.Cut(word, "/")
			if _, err := parsePorts(strings.Split(short, ",")[0], ""); err == nil {
				target, protocol = short, p
			} else {
				app = strings.Join(words[i:], " ")
				i = len(words)
			}
			continue
		}
		i++
	}
	if app != "" {
		out, err := u.Run("ufw", "app", "info", strings.Trim(app, `"'`))
		if err != nil {
			return rule, false, err
		}
		_, after, _ := strings.Cut(out, "Port")
		_, after, _ = strings.Cut(after, ":")
		for part := range strings.FieldsSeq(after) {
			list, p, _ := strings.Cut(part, "/")
			if err := rule.add(list, p); err != nil {
				return rule, false, fmt.Errorf("the rule %q of ufw was not understood", text)
			}
		}
		return rule, true, nil
	}
	if target != "" {
		if err := rule.add(target, protocol); err != nil {
			return rule, false, fmt.Errorf("the rule %q of ufw was not understood", text)
		}
	} else if protocol != "" {
		rule.ports = []ports{{1, 65535, protocol}}
	}
	return rule, true, nil
}

func (r *ufwRule) add(list, protocol string) error {
	for one := range strings.SplitSeq(list, ",") {
		p, err := parsePorts(one, protocol)
		if err != nil {
			return err
		}
		r.ports = append(r.ports, p)
	}
	return nil
}

func (r ufwRule) meets(p ports) bool {
	return len(r.ports) == 0 || slices.ContainsFunc(r.ports, p.meets)
}

func (r ufwRule) contains(p ports) bool {
	return len(r.ports) == 0 || slices.ContainsFunc(r.ports, func(o ports) bool { return o.contains(p) })
}

// words are how to ask for a rule, after allow.
func (ufw) words(p ports, from netip.Prefix) []string {
	if !from.IsValid() {
		return []string{p.text(":")}
	}
	port, _, _ := strings.Cut(p.text(":"), "/")
	return []string{"from", short(from), "to", "any", "port", port, "proto", p.protocol}
}

func (u ufw) change(what string, args ...string) error {
	return u.Change(what, func() error { _, err := u.Run("ufw", args...); return err })
}

func (u ufw) open(p ports, from netip.Prefix) error {
	rules, err := u.rules()
	if err != nil {
		return err
	}
	for _, x := range rules {
		if x.deny && x.meets(p) && !x.same(p, from) && (!x.from.IsValid() || from.IsValid() && x.from.Overlaps(from)) {
			return fmt.Errorf("ufw has the rule %q, that comes first and would keep %s closed. To take it out: ufw delete %s", x.text, p, x.text)
		}
	}
	if slices.ContainsFunc(rules, func(x ufwRule) bool { return !x.deny && !x.odd && x.contains(p) && wider(x.from, from) }) {
		return nil
	}
	return u.change("opened "+said(p, from), append([]string{"allow"}, u.words(p, from)...)...)
}

// same is a rule that ufw itself changes, instead of having the two.
func (r ufwRule) same(p ports, from netip.Prefix) bool {
	return !r.odd && len(r.ports) == 1 && r.ports[0] == p && r.from == from
}

// wider is whether an opening for a is also for all of b.
func wider(a, b netip.Prefix) bool {
	return !a.IsValid() || b.IsValid() && a.Bits() <= b.Bits() && a.Contains(b.Addr())
}

func said(p ports, from netip.Prefix) string {
	if from.IsValid() {
		return p.String() + " from " + short(from)
	}
	return p.String()
}

func (u ufw) close(p ports, from netip.Prefix) error {
	rules, err := u.rules()
	if err != nil {
		return err
	}
	if policy := u.setting("DEFAULT_INPUT_POLICY"); policy == "accept" {
		return errors.New("ufw lets in all that no rule denies, so taking an opening out closes nothing. To change it: ufw default deny incoming")
	}
	// First what this cannot close, so that it is not done by half.
	mine := ""
	for _, x := range rules {
		switch {
		case x.deny || !x.meets(p) || !wider(x.from, from):
		case x.same(p, from):
			mine = x.text
		default:
			return fmt.Errorf("the rule %q of ufw also opens %s, and more than that. To take it out: ufw delete %s", x.text, said(p, from), x.text)
		}
	}
	if mine == "" {
		return nil
	}
	return u.change("closed "+said(p, from), append([]string{"delete"}, strings.Fields(mine)...)...)
}

func (u ufw) turnOn(s ssh) error {
	if s.client.Is6() && u.setting("IPV6") == "no" {
		return errors.New("you are connected by IPv6, and ufw is set to block all of it (IPV6=no in /etc/default/ufw), so it was not turned on")
	}
	rules, err := u.rules()
	if err != nil {
		return err
	}
	for _, port := range s.ports {
		p := tcp(port)
		open := false
		for _, x := range rules {
			if x.meets(p) && x.deny {
				return fmt.Errorf("ufw was not turned on: its rule %q can close SSH, that uses the port %d. To take it out: ufw delete %s", x.text, port, x.text)
			}
			open = open || !x.odd && x.contains(p) && s.reaches(x.from)
		}
		if !open {
			if err := u.change("opened "+p.String()+" for SSH", "allow", p.text(":")); err != nil {
				return err
			}
		}
	}
	return u.Change("turned ufw on", func() error {
		_, err := u.Run("ufw", "--force", "enable")
		if on, wrong := u.on(); err == nil && (wrong != nil || !on) {
			err = errors.Join(errors.New("ufw did not turn on"), wrong)
		}
		if err != nil {
			_, _ = u.Run("ufw", "disable") // never by half
		}
		return err
	})
}
