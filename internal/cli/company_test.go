package cli

import (
	"strings"
	"testing"

	"github.com/capikit/capiops/internal/companytest"
)

func TestSignInSetting(t *testing.T) {
	onlyHome(t)
	h, server, print := far(t)
	if err := h.Vault.Serve(t.Context()); err != nil {
		t.Fatal(err)
	}
	if out, err := typed(t, ownerToken, "login", server, "--trust", print); err != nil {
		t.Fatal(out, err)
	}
	p := companytest.NewProvider(t)
	text := "oidc:\n  title: Acme\n  issuer: " + p.URL + "\n  client: capiops\n  ca: |\n    " + strings.ReplaceAll(strings.TrimSpace(p.CA()), "\n", "\n    ") + "\ngroups:\n  - {group: infra, role: admin}\n"
	t.Setenv(envOIDCSecret, companytest.Secret)
	out, err := typed(t, text, "config", "edit", "sign_in")
	if err != nil || !strings.Contains(out, "sign_in: OpenID Connect, "+p.URL) || !strings.Contains(out, "/auth/callback") || strings.Contains(out, companytest.Secret) {
		t.Fatal(out, err)
	}
	if kept, _ := h.Store.Company(t.Context()); kept.OIDCSecret == nil {
		t.Error("without the secret")
	}
	if out, err = typed(t, "", "config", "list", "-o", "json"); err != nil || !strings.Contains(out, `"sign_in"`) || !strings.Contains(out, "OpenID Connect, "+p.URL) {
		t.Error(out, err)
	}
	// The same again, in data, keeps the secret that is there.
	if out, err = typedApart(t, text, "config", "edit", "sign_in", "-o", "json"); err != nil || !strings.Contains(out, `"result": "saved"`) || !strings.Contains(out, `"group": "infra"`) {
		t.Error(out, err)
	}
	if kept, _ := h.Store.Company(t.Context()); kept.OIDCSecret == nil {
		t.Error("the secret was lost")
	}
	for text, want := range map[string]string{
		"":                  "cops config reset sign_in",
		"oidc: {client: a}": "line 1: issuer is the address",
		"ldap: {address: 'ldaps://127.0.0.1:1', account: a, base: b}": envLDAPPassword,
	} {
		if out, err := typed(t, text, "config", "edit", "sign_in"); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: %s %v", text, out, err)
		}
	}
	if out, err = typed(t, "", "config", "reset", "sign_in"); err != nil {
		t.Error(out, err)
	}
	if c, err := h.Company(t.Context()); err != nil || c.OIDC != nil {
		t.Error(c, err)
	}
}
