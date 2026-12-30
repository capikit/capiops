package project

import (
	"strings"
	"testing"
)

func TestAddHost(t *testing.T) {
	web := HostEntry{Name: "web2", Address: "192.0.2.10", User: "root", Port: 2222, Groups: []string{"web"}, Password: "ssh_web2", SudoPassword: "sudo_web2"}
	full := func(in string) string {
		return in + "web2:\n" + in + "  address: 192.0.2.10\n" + in + "  user: root\n" + in + "  port: 2222\n" + in + "  groups: [web]\n" + in + "  password: ${{ vault.ssh_web2 }}\n" + in + "  sudo_password: ${{ vault.sudo_web2 }}\n"
	}
	for name, c := range map[string][2]string{
		"empty":         {"", "hosts:\n" + full("  ")},
		"comments":      {"# mine\n", "# mine\n\nhosts:\n" + full("  ")},
		"no hosts":      {"vars: {a: 1}\n", "vars: {a: 1}\n\nhosts:\n" + full("  ")},
		"hosts, empty":  {"hosts:\n# later\n", "hosts:\n" + full("  ") + "# later\n"},
		"after":         {"hosts:\n    # one\n    web1:   {groups: [web]} # why\n\nvars:\n  a: 1\n", "hosts:\n    # one\n    web1:   {groups: [web]} # why\n" + full("    ") + "\nvars:\n  a: 1\n"},
		"a long value":  {"hosts:\n  web1:\n    vars:\n      a: |\n        x\n        y\nvars: {b: 1}\n", "hosts:\n  web1:\n    vars:\n      a: |\n        x\n        y\n" + full("  ") + "vars: {b: 1}\n"},
		"without a \\n": {"hosts:\n  a:", "hosts:\n  a:\n" + full("  ")},
	} {
		got, err := AddHost(t.TempDir(), c[0], web)
		if err != nil || got != c[1] {
			t.Errorf("%s: %v\n%s", name, err, got)
		}
	}
	for name, c := range map[string]struct {
		text string
		e    HostEntry
		want string
	}{
		"there already": {"hosts: {a: }", HostEntry{Name: "a", Address: "x"}, "already"},
		"in one line":   {"hosts: {a: }", HostEntry{Name: "b", Address: "x"}, "in the text"},
		"a bad name":    {"", HostEntry{Name: "a: b", Address: "x"}, "not a valid host name"},
		"all":           {"", HostEntry{Name: "all", Address: "x"}, "not a valid host name"},
		"a bad group":   {"", HostEntry{Name: "a", Address: "x", Groups: []string{"a]\n  b: {}\n#"}}, "could not add"},
		"a bad port":    {"", HostEntry{Name: "a", Address: "x", Port: 70000}, "port"},
		"a broken file": {"hosts: [", HostEntry{Name: "a", Address: "x"}, ""},
	} {
		if got, err := AddHost(t.TempDir(), c.text, c.e); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v\n%s", name, err, got)
		}
	}
}

func TestCheckAddress(t *testing.T) {
	for _, good := range []string{"192.0.2.10", "web1.example.com", "2001:db8::1", "[2001:db8::1]", "::1", "fe80::1%eth0", "my_host"} {
		if err := CheckAddress(good, "deploy"); err != nil {
			t.Error(err)
		}
	}
	for _, bad := range [][2]string{{"", ""}, {"-oProxyCommand=id", ""}, {"a b", ""}, {"a\nb", ""}, {"a;id", ""}, {"a", "-l"}, {"a", "x y"}, {"a", "$(id)"}} {
		if CheckAddress(bad[0], bad[1]) == nil {
			t.Errorf("%q was accepted", bad)
		}
	}
}
