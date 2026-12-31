package remote

import (
	"slices"
	"strings"
	"testing"

	"github.com/capikit/capiops/internal/project"
)

func TestTerminal(t *testing.T) {
	t.Setenv("CAPIOPS_MASTER_PASSWORD", "never")
	h := &project.Host{Name: "a", Address: "192.0.2.1"}
	h.User, h.Port = "ana", 2222
	s, err := Terminal(t.Context(), h, Options{}, []string{"-L", "1:b:2"})
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(s.Args, " "); got != "ssh -p 2222 -l ana -o ConnectTimeout=10 -o ServerAliveInterval=15 192.0.2.1 -L 1:b:2" {
		t.Error(got)
	}
	if s.Needs() || slices.ContainsFunc(s.Env, func(s string) bool { return strings.Contains(s, "CAPIOPS") || strings.HasPrefix(s, "SSH_ASKPASS") }) {
		t.Error("without a password, ssh asks by itself")
	}
	s, err = Terminal(t.Context(), h, Options{Password: "p4ss", KeyPassword: "k3y"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	all := strings.Join(append(s.Args, s.Env...), " ")
	if !s.Needs() || strings.Contains(all, "p4ss") || strings.Contains(all, "k3y") || strings.Contains(all, "never") {
		t.Error("a password goes neither in the arguments nor in the environment")
	}
}
