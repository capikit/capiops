package cli

import (
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/capikit/capiops/internal/app"
	"github.com/capikit/capiops/internal/project"
)

// A server that nobody confirmed is not written down, unless who types asks
// for it.
func TestHostCreate(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", t.TempDir())
	t.Setenv(envHome, dir)
	h, err := app.OpenHome(dir, "")
	if err != nil {
		t.Fatal(err)
	}
	if err := h.Create("shop", ""); err != nil {
		t.Fatal(err)
	}
	h.Close()
	// Something answers there, but it is not an SSH server.
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			_, _ = c.Write([]byte("hello\r\n"))
			_ = c.Close()
		}
	}()
	_, port, _ := net.SplitHostPort(l.Addr().String())
	create := func(args ...string) error {
		c := hostCreateCmd(&options{quiet: true})
		c.SilenceErrors, c.SilenceUsage = true, true
		c.SetArgs(args)
		return c.ExecuteContext(t.Context())
	}
	hosts := func() string {
		t.Helper()
		b, err := os.ReadFile(filepath.Join(dir, "projects", "shop", project.HostsFile))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	t.Chdir(filepath.Join(dir, "projects", "shop"))
	before := hosts()
	for want, args := range map[string][]string{
		"say the name":  {"web1"},
		"--no-check":    {"web1", "127.0.0.1", "--port", port},
		"none of the o": {"web1", "127.0.0.1", "--no-check", "--trust", "SHA256:x"},
	} {
		if err := create(args...); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%v: %v", args, err)
		}
	}
	if hosts() != before {
		t.Errorf("something was written:\n%s", hosts())
	}
	if err := create("web1", "192.0.2.10", "--user", "root", "--group", "web,shop", "--no-check"); err != nil {
		t.Fatal(err)
	}
	if want := "  web1:\n    address: 192.0.2.10\n    user: root\n    groups: [web, shop]\n"; !strings.Contains(hosts(), want) {
		t.Errorf("%s", hosts())
	}
}
