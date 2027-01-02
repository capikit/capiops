package cli

import (
	"bufio"
	"context"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A container has the same command every time, and the file is read only once. No
// code goes to its log.
func TestRunWithSetup(t *testing.T) {
	user := onlyHome(t)
	file := filepath.Join(user, "setup.yaml")
	put(t, file, "users:\n  - {name: ana, role: admin}\n  - {name: rui, role: viewer}\nprojects: [{name: shop}]\n")
	dir := filepath.Join(user, "data")
	t.Setenv(envHome, dir)
	t.Setenv("CAPIOPS_LISTEN", "127.0.0.1:0")
	open := func() string {
		t.Helper()
		r, w, err := os.Pipe()
		if err != nil {
			t.Fatal(err)
		}
		ctx, stop := context.WithCancel(t.Context())
		defer stop()
		said := make(chan string)
		go func() {
			var all strings.Builder
			for lines := bufio.NewScanner(r); lines.Scan(); {
				all.WriteString(lines.Text() + "\n")
				if strings.Contains(lines.Text(), "fingerprint") { // it is open
					stop()
				}
			}
			said <- all.String()
		}()
		old := os.Stdout
		os.Stdout = w
		err = (&server{page: http.NotFoundHandler(), setup: file}).open(ctx)
		os.Stdout = old
		_ = w.Close()
		if err != nil {
			t.Error(err)
		}
		return <-said
	}
	if out := open(); !strings.Contains(out, "Projects: shop") || !strings.Contains(out, "The administrator, ana, did not choose") || strings.Contains(out, "CODE") {
		t.Error(out)
	}
	if out := open(); !strings.Contains(out, "was not read") {
		t.Error(out)
	}
	if out, err := typed(t, "", "server", "setup"); err != nil || !strings.Contains(out, "The administrator here is ana") {
		t.Error(out, err)
	}
}

func TestSetupNeeds(t *testing.T) {
	user := onlyHome(t)
	file := filepath.Join(user, "setup.yaml")
	refused := func(text, want string) {
		t.Helper()
		put(t, file, text)
		if _, err := readBeginning(file, ""); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%v, and not %q", err, want)
		}
	}
	const ana = "users: [{name: ana, role: admin}]\n"
	refused(ana+"domain: a", "CAPIOPS_DNS_TOKEN")
	refused(ana+"sign_in: {oidc: {issuer: 'https://id.example.com', client: capiops}}", "CAPIOPS_OIDC_SECRET")
	refused(ana+"sign_in: {ldap: {address: 'ldaps://x', account: a, base: b}}", "CAPIOPS_LDAP_PASSWORD")
	refused("restore: b.age", "b.age")
	put(t, filepath.Join(user, "b.age"), "x")
	refused("restore: b.age", "CAPIOPS_MASTER_PASSWORD")
	t.Setenv(envGitToken, "secret")
	refused(ana+"projects: [{name: a, from: 'https://one.example/a'}, {name: b, from: 'https://two.example/b'}]", "one.example and two.example")
	if os.Getenv(envGitToken) != "" {
		t.Error("the tasks would get the token")
	}
	t.Setenv(envDNSToken+"_FILE", filepath.Join(user, "b.age"))
	put(t, file, ana+"domain: a")
	if b, err := readBeginning(file, ""); err != nil || b.Secrets.DNSToken != "x" {
		t.Error(err)
	}
}
