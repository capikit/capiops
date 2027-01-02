package cli

import (
	"errors"
	"net"
	"net/http"
	"regexp"
	"strings"
	"syscall"
	"testing"

	"github.com/capikit/capiops/internal/app"
	"github.com/capikit/capiops/internal/lan"
	"github.com/capikit/capiops/internal/store"
)

// Two servers never run the same schedules: the second one does not open.
func TestAddressTaken(t *testing.T) {
	onlyHome(t)
	busy, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer busy.Close()
	t.Setenv("CAPIOPS_LISTEN", busy.Addr().String())
	if err := (&server{page: http.NotFoundHandler()}).open(t.Context()); !errors.Is(err, syscall.EADDRINUSE) {
		t.Error(err)
	}
}

// Where it opens can be chosen before there is any project, as when installing.
func TestListenFirst(t *testing.T) {
	onlyHome(t)
	if out, err := typed(t, "", "config", "edit", "listen", "192.0.2.10:7070"); err != nil {
		t.Error(out, err)
	}
	if addr, err := (&server{conf: ".config/capiops"}).address(); err != nil || addr != "192.0.2.10:7070" {
		t.Error(addr, err)
	}
}

// The link of the owner opens a server, and the one before it does not anymore.
func TestServerSetup(t *testing.T) {
	onlyHome(t)
	h, _, _ := far(t)
	t.Setenv(envHome, h.Dir)
	t.Setenv("CAPIOPS_LISTEN", "0.0.0.0:7070")
	code := regexp.MustCompile(`(?m)^  ((?:[2-9A-Z]{4}-){3}[2-9A-Z]{4})$`)
	give := func(want string) string {
		t.Helper()
		out, err := typed(t, "", "server", "setup")
		found := code.FindStringSubmatch(out)
		if err != nil || found == nil || !strings.Contains(out, want) || strings.Count(out, "://") != 1 || !strings.Contains(out, ":7070/\n") || strings.Contains(out, "ssh-ed25519") {
			t.Fatal(out, err)
		}
		return found[1]
	}
	if out, err := typed(t, "", "server", "status"); err != nil || !strings.Contains(out, ":7070/\n") || code.MatchString(out) {
		t.Error(out, err)
	}
	const password = "a good password"
	if out, err := typed(t, "", "server", "setup", "--missing"); err != nil || !code.MatchString(out) {
		t.Error(out, err)
	}
	one := give("choose your name and your password")
	two := give("choose your name and your password")
	if err := h.Register(t.Context(), store.User{Name: "ana"}, one, password); !errors.Is(err, app.ErrCode) {
		t.Error("the one before has to stop:", err)
	}
	if err := h.Register(t.Context(), store.User{Name: "ana"}, two, password); err != nil {
		t.Fatal(err)
	}
	if out, err := typed(t, "", "server", "setup", "--missing"); err != nil || out != "" {
		t.Error(out, err)
	}
	if err := h.Accept(t.Context(), "ana", give("The administrator here is ana"), "another password"); err != nil {
		t.Error(err)
	}
}

func TestWhereToListen(t *testing.T) {
	home, vpn, internet := lan.Place{IP: net.ParseIP("192.168.0.5")}, lan.Place{IP: net.ParseIP("100.72.0.9")}, lan.Place{IP: net.ParseIP("203.0.113.7")}
	for _, all := range [][]lan.Place{nil, {home}, {home, vpn}} {
		if got, err := whereToListen(all); err != nil || got != "0.0.0.0:7070" {
			t.Error(all, got, err)
		}
	}
	for _, all := range [][]lan.Place{{internet}, {home, internet}} {
		if got, err := whereToListen(all); err == nil || !strings.Contains(err.Error(), "--listen") {
			t.Error("it opened to the internet by itself", got, err)
		}
	}
}
