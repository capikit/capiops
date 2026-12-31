package main

import (
	"errors"
	"net/netip"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/capikit/capiops/pkg/sdk"
)

// computer answers as the programs do, and keeps what was changed.
type computer struct {
	ufw       bool // installed
	firewalld bool
	on        bool
	rules     []string            // of ufw
	zones     map[string][]string // of firewalld: open ports, in both layers
	rich      []string
	sources   map[string]string
	services  string // of the zone public
	refuses   bool   // it does not turn on
	did       []string
}

func (c *computer) run(name string, args ...string) (string, error) {
	all := strings.Join(args, " ")
	no := errors.New("no")
	did := func() { c.did = append(c.did, name+" "+all) }
	has := func(x bool) (string, error) {
		if x {
			return "yes\n", nil
		}
		return "no\n", no
	}
	switch name {
	case "sh":
		return has(c.ufw && strings.HasSuffix(all, " ufw") || c.firewalld && strings.HasSuffix(all, " firewall-cmd"))
	case "id":
		return "0\n", nil
	case "ufw":
		switch {
		case all == "status":
			return map[bool]string{true: "Status: active\n", false: "Status: inactive\n"}[c.on], nil
		case all == "show added":
			out := "Added user rules (see 'ufw status' for running firewall):\n"
			for _, r := range c.rules {
				out += "ufw " + r + "\n"
			}
			return out, nil
		case all == "app info OpenSSH":
			return "Profile: OpenSSH\nTitle: Secure shell server\nDescription: OpenSSH is a free\n\nPort:\n  22/tcp\n", nil
		case all == "app info Nginx Full":
			return "Profile: Nginx Full\nTitle: Web\n\nPorts:\n  80,443/tcp\n", nil
		case args[0] == "delete":
			did()
			c.rules = slices.DeleteFunc(c.rules, func(r string) bool { return r == all[len("delete "):] })
		case all == "--force enable":
			did()
			c.on = !c.refuses
		case all == "disable":
			did()
			c.on = false
		default:
			did()
			c.rules = append(c.rules, all)
		}
		return "", nil
	case "systemctl":
		switch args[0] {
		case "is-enabled", "is-active":
			yes := map[string]string{"is-enabled": "enabled", "is-active": "active"}[args[0]]
			if !c.on {
				return "in" + yes + "\n", no
			}
			return yes + "\n", nil
		case "enable", "disable":
			did()
			c.on = args[0] == "enable" && !c.refuses
		}
		return "", nil
	case "firewall-cmd", "firewall-offline-cmd":
		if c.on != (name == "firewall-cmd") {
			return "", errors.New("the wrong program for now")
		}
		layer := ""
		if args[0] == "--permanent" || name == "firewall-offline-cmd" {
			layer = "permanent "
		}
		args = slices.DeleteFunc(slices.Clone(args), func(a string) bool { return a == "--permanent" })
		zone, _ := strings.CutPrefix(args[0], "--zone=")
		what, value, _ := strings.Cut(args[len(args)-1], "=")
		switch what {
		case "--get-default-zone":
			return "public\n", nil
		case "--list-all-zones":
			out := ""
			for _, z := range []string{"drop", "public"} {
				head, services, rich := z, "", ""
				if z == "public" {
					head, services, rich = "public (default, active)", c.services, strings.Join(c.rich, "\n\t")
				}
				var open []string
				for _, p := range c.zones[layer+z] {
					if strings.HasPrefix(p, "rule") {
						rich += "\n\t" + p
					} else {
						open = append(open, p)
					}
				}
				out += head + "\n  target: default\n  interfaces: \n  sources: " + c.sources[z] + "\n  services: " + services +
					"\n  ports: " + strings.Join(open, " ") + "\n  source-ports: \n  rich rules: \n\t" + rich + "\n\n"
			}
			return out, nil
		case "--info-service":
			return value + "\n  ports: " + map[string]string{"ssh": "22/tcp", "http": "80/tcp"}[value] + "\n  protocols: \n", nil
		case "--add-port", "--add-rich-rule":
			did()
			c.zones[layer+zone] = append(c.zones[layer+zone], value)
			return "success\n", nil
		case "--remove-port", "--remove-rich-rule":
			did()
			c.zones[layer+zone] = slices.DeleteFunc(c.zones[layer+zone], func(p string) bool { return p == value })
			return "success\n", nil
		}
	}
	return "", errors.New("nobody taught " + name + " " + all)
}

var here = ssh{[]int{22}, netip.MustParseAddr("10.0.0.7")}

// do runs a step twice: the second time nothing can change.
func (c *computer) do(t *testing.T, s ssh, params map[string]string) (string, error) {
	t.Helper()
	ask := func(check bool) (bool, string, error) {
		r := sdk.New(check, params)
		r.Exec = c.run
		err := run(r, s)
		changed, said := r.Result()
		return changed, said, err
	}
	c.did = nil
	would, plan, early := ask(true)
	if len(c.did) > 0 {
		t.Errorf("--check did %q", c.did)
	}
	changed, said, err := ask(false)
	if err == nil && (early != nil || would != changed || plan != said) {
		t.Errorf("--check said %v %q %v, and it was %v %q", would, plan, early, changed, said)
	}
	if err == nil {
		did := len(c.did)
		if again, what, err := ask(false); again || err != nil || len(c.did) != did {
			t.Errorf("the second time: %q %v %q", what, err, c.did[did:])
		}
	}
	return said, err
}

func (c *computer) wants(t *testing.T, s ssh, params map[string]string, said, failed string) {
	t.Helper()
	got, err := c.do(t, s, params)
	if got != said || (err == nil) != (failed == "") || err != nil && !strings.Contains(err.Error(), failed) {
		t.Errorf("%v: %q %v", params, got, err)
	}
}

func setUfw(t *testing.T, text string) {
	t.Helper()
	before := ufwDefaults
	ufwDefaults = filepath.Join(t.TempDir(), "ufw")
	t.Cleanup(func() { ufwDefaults = before })
	if err := os.WriteFile(ufwDefaults, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
}

type values = map[string]string

const off = "is off, so nothing is blocked: `enabled: true` turns it on"

func TestUfw(t *testing.T) {
	setUfw(t, "IPV6=yes\nDEFAULT_INPUT_POLICY=\"DROP\"\n")
	c := &computer{ufw: true}
	c.wants(t, here, values{"port": "80, 443", "state": "open"}, "opened 80/tcp, opened 443/tcp, ufw "+off, "")
	c.wants(t, here, values{"enabled": "true"}, "opened 22/tcp for SSH, turned ufw on", "")
	if want := []string{"ufw allow 22/tcp", "ufw --force enable"}; !slices.Equal(c.did, want) {
		t.Errorf("SSH has to come first: %q", c.did)
	}
	c.wants(t, here, values{"port": `["8000-8010"]`, "protocol": "udp", "state": "open"}, "opened 8000-8010/udp", "")
	c.wants(t, here, values{"port": "5432", "from": "10.0.0.9/8", "state": "open"}, "opened 5432/tcp from 10.0.0.0/8", "")
	c.wants(t, here, values{"port": "5432", "from": "10.1.2.3", "state": "open"}, "", "")
	c.wants(t, here, values{"port": "5432", "from": "10.0.0.0/8", "state": "closed"}, "closed 5432/tcp from 10.0.0.0/8", "")
	c.wants(t, here, values{"port": "80", "state": "closed"}, "closed 80/tcp", "")
	c.wants(t, here, values{"port": "80", "from": "10.0.0.1", "state": "closed"}, "", "")
	c.wants(t, here, values{"port": "443", "from": "10.0.0.1", "state": "closed"}, "", `the rule "allow 443/tcp" of ufw also opens 443/tcp from 10.0.0.1`)
	c.rules = append(c.rules, "allow 'Nginx Full'", "deny 25", "allow in on eth0 to any port 9000 proto tcp", "limit 7000/tcp")
	c.wants(t, here, values{"port": "80", "state": "closed"}, "", "ufw delete allow 'Nginx Full'")
	c.wants(t, here, values{"port": "9000", "state": "closed"}, "", "allow in on eth0")
	c.wants(t, here, values{"port": "9000", "state": "open"}, "opened 9000/tcp", "")
	c.wants(t, here, values{"port": "25", "state": "open"}, "", `the rule "deny 25"`)
	c.wants(t, here, values{"port": "7000", "state": "closed"}, "closed 7000/tcp", "")

	setUfw(t, "DEFAULT_INPUT_POLICY=\"ACCEPT\"\n")
	c.wants(t, here, values{"port": "81", "state": "closed"}, "", "default deny incoming")
}

// Nothing that the step says can lock people out.
func TestSSHStaysOpen(t *testing.T) {
	setUfw(t, "IPV6=no\n")
	nobody := ssh{}
	both := ssh{ports: []int{22, 2222}}
	for _, c := range []*computer{{ufw: true}, {ufw: true, on: true}, {firewalld: true}, {firewalld: true, on: true}} {
		c.zones = map[string][]string{}
		for port, s := range map[string]ssh{"22": here, "20-30": here, "2222": both, "80,2000-3000": both, "80": nobody} {
			if _, err := c.do(t, s, values{"port": port, "state": "closed"}); err == nil || len(c.did) > 0 {
				t.Errorf("%s: %v %q", port, err, c.did)
			}
		}
	}
	for name, c := range map[string]*computer{
		"nobody knows the port": {ufw: true},
		"a rule closes it":      {ufw: true, rules: []string{"deny 22/tcp"}},
		"a rule closes all":     {ufw: true, rules: []string{"deny from 10.0.0.0/8"}},
		"a rich rule":           {firewalld: true, rich: []string{`rule family="ipv4" source address="10.0.0.0/8" reject`}},
		"a zone of some":        {firewalld: true, sources: map[string]string{"drop": "10.0.0.0/8"}},
		"a zone of a list":      {firewalld: true, sources: map[string]string{"drop": "ipset:bad"}},
	} {
		c.zones = map[string][]string{}
		s := here
		if strings.HasPrefix(name, "nobody") {
			s = nobody
		}
		if _, err := c.do(t, s, values{"enabled": "true"}); err == nil || c.on || slices.Contains(c.did, "ufw --force enable") {
			t.Errorf("%s: %v %q", name, err, c.did)
		}
	}
	six := ssh{[]int{22}, netip.MustParseAddr("2001:db8::1")}
	(&computer{ufw: true}).wants(t, six, values{"enabled": "true"}, "", "IPV6=no")

	// Both ports, and only what is missing. Being open for others is not enough.
	c := &computer{ufw: true, rules: []string{"allow OpenSSH"}}
	c.wants(t, both, values{"enabled": "true"}, "opened 2222/tcp for SSH, turned ufw on", "")
	c = &computer{ufw: true, rules: []string{"allow from 10.0.0.0/8 to any port 22 proto tcp"}}
	c.wants(t, here, values{"enabled": "true"}, "turned ufw on", "")
	c = &computer{ufw: true, rules: []string{"allow from 192.168.0.0/16 to any port 22 proto tcp"}}
	c.wants(t, here, values{"enabled": "true"}, "opened 22/tcp for SSH, turned ufw on", "")

	// When it does not turn on, it is not left by half.
	for _, c := range []*computer{{ufw: true, refuses: true}, {firewalld: true, refuses: true, zones: map[string][]string{}}} {
		if _, err := c.do(t, here, values{"enabled": "true"}); err == nil || c.on || !strings.Contains(c.did[len(c.did)-1], "disable") {
			t.Error(err, c.did)
		}
	}
}

func TestFirewalld(t *testing.T) {
	c := &computer{firewalld: true, services: "ssh http", zones: map[string][]string{}, sources: map[string]string{"drop": "192.0.2.0/24"}}
	c.wants(t, here, values{"port": "443", "state": "open"}, "opened 443/tcp, firewalld "+off, "")
	c.zones["public"] = []string{"443/tcp"} // what it reads when it starts
	c.wants(t, here, values{"enabled": "true"}, "turned firewalld on", "")
	c.wants(t, here, values{"port": "80", "state": "open"}, "", "")
	c.wants(t, here, values{"port": "53", "protocol": "udp", "state": "open"}, "opened 53/udp", "")
	if want := []string{"firewall-cmd --permanent --zone=public --add-port=53/udp", "firewall-cmd --zone=public --add-port=53/udp"}; !slices.Equal(c.did, want) {
		t.Errorf("%q", c.did)
	}
	c.wants(t, here, values{"port": "5432", "from": "10.0.0.0/8", "state": "open"}, "opened 5432/tcp from 10.0.0.0/8", "")
	if last := c.did[len(c.did)-1]; !strings.HasSuffix(last, `--add-rich-rule=rule family="ipv4" source address="10.0.0.0/8" port port="5432" protocol="tcp" accept`) {
		t.Error(last)
	}
	c.wants(t, here, values{"port": "5432", "from": "10.0.0.0/8", "state": "closed"}, "closed 5432/tcp from 10.0.0.0/8", "")
	c.wants(t, here, values{"port": "80", "state": "closed"}, "", "the service http")
	c.wants(t, here, values{"port": "443", "from": "10.0.0.0/8", "state": "closed"}, "", "443/tcp is open, and that is not")
	c.wants(t, here, values{"port": "443", "state": "closed"}, "closed 443/tcp", "")

	c = &computer{firewalld: true, services: "ssh", zones: map[string][]string{}}
	other := ssh{ports: []int{2222}}
	if _, err := c.do(t, other, values{"enabled": "true"}); err == nil || c.on {
		t.Error("the port of SSH is not in what is in use, and it stayed on", err)
	}
	if c.did[0] != "firewall-offline-cmd --zone=public --add-port=2222/tcp" {
		t.Errorf("%q", c.did)
	}
}

func TestWhatIsAsked(t *testing.T) {
	c := &computer{ufw: true}
	for _, p := range []values{
		{}, {"port": "80"}, {"state": "open"}, {"port": "80", "state": "on"}, {"port": "0", "state": "open"},
		{"port": "70000", "state": "open"}, {"port": "9-8", "state": "open"}, {"port": "http", "state": "open"},
		{"port": "80", "state": "open", "protocol": "icmp"}, {"port": "80", "state": "open", "from": "here"},
		{"enabled": "yes"},
	} {
		if _, err := c.do(t, here, p); err == nil {
			t.Error(p)
		}
	}
	if len(c.did) > 0 {
		t.Error(c.did)
	}

	r := sdk.New(true, values{"enabled": "true"})
	r.Exec = (&computer{}).run
	if err := run(r, here); err != nil {
		t.Error("an earlier step can be the one that installs it:", err)
	}
	(&computer{}).wants(t, here, values{"enabled": "true"}, "", "with the module package")
	(&computer{ufw: true, firewalld: true, on: true}).wants(t, here, values{"enabled": "true"}, "", "both on")
}

func TestFindSSH(t *testing.T) {
	proc := t.TempDir()
	for name, text := range map[string]string{
		"30/stat": "30 (firewall) S 20 1", "30/environ": "PATH=/bin\x00",
		"20/stat": "20 (sh ) x) S 1 1", "20/environ": "A=b\x00SSH_CONNECTION=::ffff:10.0.0.7 5000 10.0.0.1 2200\x00",
		"1/stat": "1 (init) S 0 1", "1/environ": "",
	} {
		if err := errors.Join(os.MkdirAll(filepath.Dir(filepath.Join(proc, name)), 0o755), os.WriteFile(filepath.Join(proc, name), []byte(text), 0o600)); err != nil {
			t.Fatal(err)
		}
	}
	r := sdk.New(true, nil)
	r.Exec = func(name string, args ...string) (string, error) {
		switch {
		case name == "sshd":
			return "port 22\naddressfamily any\nlistenaddress [::]:2022\n", nil
		case name == "systemctl" && args[1] == "ssh.socket":
			return "ActiveState=active\nListen=0.0.0.0:2300 (Stream)\nListen=[::]:2301 (Stream)\n", nil
		case name == "systemctl":
			return "ActiveState=inactive\nListen=[::]:2400 (Stream)\n", nil
		case name == "ss":
			return "LISTEN 0 128 0.0.0.0:2500 0.0.0.0:* users:((\"sshd\",pid=1,fd=3))\nLISTEN 0 1 0.0.0.0:80 0.0.0.0:* users:((\"web\",pid=2,fd=3))\n", nil
		}
		return "", errors.New("no")
	}
	s := findSSH(r, proc, 30)
	if !slices.Equal(s.ports, []int{22, 2022, 2200, 2300, 2301, 2500}) || s.client != here.client {
		t.Error(s)
	}
	r.Exec = func(string, ...string) (string, error) { return "", errors.New("no") }
	if s := findSSH(r, t.TempDir(), 30); len(s.ports) != 0 {
		t.Error(s)
	}
}
