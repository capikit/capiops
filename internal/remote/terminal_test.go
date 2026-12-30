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
	args, env := Terminal(t.Context(), h, Options{}, []string{"-L", "1:b:2"})
	if got := strings.Join(args, " "); got != "ssh -p 2222 -l ana -o ConnectTimeout=10 -o ServerAliveInterval=15 192.0.2.1 -L 1:b:2" {
		t.Error(got)
	}
	if slices.ContainsFunc(env, func(s string) bool { return strings.Contains(s, "CAPIOPS") || strings.HasPrefix(s, "SSH_ASKPASS") }) {
		t.Error("without a password, ssh asks by itself")
	}
	args, env = Terminal(t.Context(), h, Options{Password: "p4ss"}, nil)
	if strings.Contains(strings.Join(args, " "), "p4ss") || !slices.Contains(env, envPassword+"=p4ss") || strings.Contains(strings.Join(env, " "), "never") {
		t.Error("the password goes only in the environment")
	}
}
