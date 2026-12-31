package cli

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/cookiejar"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/capikit/capiops/internal/app"
	"github.com/capikit/capiops/internal/lan"
)

// The browser comes in by itself, once, and nobody else does. A port in use is
// not a problem.
func TestUI(t *testing.T) {
	onlyHome(t)
	busy, err := net.Listen("tcp", "127.0.0.1:7070")
	if err == nil {
		defer busy.Close()
	}
	opened := make(chan string, 1)
	old := openBrowser
	defer func() { openBrowser = old }()
	openBrowser = func(link string) bool { opened <- link; return true }
	ctx, stop := context.WithCancel(t.Context())
	ended := make(chan error, 1)
	go func() { ended <- (&server{token: app.NewToken(), page: http.NotFoundHandler()}).open(ctx) }()
	var link string
	select {
	case link = <-opened:
	case err := <-ended:
		t.Fatal(err)
	case <-time.After(10 * time.Second):
		t.Fatal("it did not open")
	}
	at, token, _ := strings.Cut(link, "/#token=")
	if strings.HasSuffix(at, ":7070") {
		t.Error("that port was busy", at)
	}
	jar, _ := cookiejar.New(nil)
	c := &http.Client{Jar: jar}
	enter := func() int {
		r, _ := http.NewRequest(http.MethodPost, at+"/api/v1/auth/login", strings.NewReader(`{"token":"`+token+`"}`))
		r.Header.Set("X-Requested-With", "capiops")
		res, err := c.Do(r)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		return res.StatusCode
	}
	if first, again := enter(), enter(); first != http.StatusOK || again != http.StatusUnauthorized {
		t.Error(first, again)
	}
	res, err := c.Get(at + "/api/v1/auth/me")
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(res.Body)
	_ = res.Body.Close()
	if !strings.Contains(string(b), `"owner":true`) || !strings.Contains(string(b), `"central":false`) {
		t.Error(string(b))
	}
	stop()
	if err := <-ended; err != nil {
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
		if err != nil || found == nil || !strings.Contains(out, want) || !strings.Contains(out, "http://127.0.0.1:7070/\n") || strings.Contains(out, "#") {
			t.Fatal(out, err)
		}
		return found[1]
	}
	const password = "a good password"
	if out, err := typed(t, "", "server", "setup", "--missing"); err != nil || !strings.Contains(out, "no administrator yet") || code.MatchString(out) {
		t.Error(out, err)
	}
	one := give("Register the administrator")
	two := give("Register the administrator")
	if err := h.Register(t.Context(), "ana", one, password); !errors.Is(err, app.ErrCode) {
		t.Error("the one before has to stop:", err)
	}
	if err := h.Register(t.Context(), "ana", two, password); err != nil {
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
