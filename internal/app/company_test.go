package app

import (
	"bytes"
	"errors"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/capikit/capiops/internal/company"
	"github.com/capikit/capiops/internal/companytest"
	"github.com/capikit/capiops/internal/store"
)

type companyCase struct {
	*passCase
	p   *companytest.Provider
	log *bytes.Buffer
}

func newCompanyCase(t *testing.T, groups ...CompanyGroup) *companyCase {
	t.Helper()
	c := &companyCase{newPassCase(t), companytest.NewProvider(t), &bytes.Buffer{}}
	c.h.Log = slog.New(slog.NewTextHandler(c.log, nil))
	if err := c.h.Vault.Create(t.Context(), "correct horse battery one"); err != nil {
		t.Fatal(err)
	}
	if err := c.h.Create("shop", ""); err != nil {
		t.Fatal(err)
	}
	c.set(c.oidc(groups...))
	return c
}

func (c *companyCase) oidc(groups ...CompanyGroup) NewCompany {
	return NewCompany{Company: Company{OIDC: &company.OIDC{Title: "Acme", Issuer: c.p.URL, Client: companytest.Client, CA: c.p.CA()}, Groups: groups}, OIDCSecret: companytest.Secret}
}

func (c *companyCase) set(n NewCompany) {
	c.Helper()
	if err := c.h.SetCompany(Asking(c.Context(), Asker{Name: "ana"}), n); err != nil {
		c.Fatal(err)
	}
}

// come goes to the provider and back.
func (c *companyCase) come() (string, string, time.Time, error) {
	c.Helper()
	to, browser, err := c.h.GoCompany(c.Context(), passOrigin, "", nil, "")
	if err != nil {
		return "", "", time.Time{}, err
	}
	state, code, back := c.p.Visit(c, to)
	if back != passOrigin+CompanyPath {
		c.Error(back)
	}
	return c.h.BackCompany(c.Context(), state, code, browser, "", nil)
}

func (c *companyCase) access(name string) string {
	c.Helper()
	u, err := c.h.Store.User(c.Context(), name)
	if err != nil {
		c.Fatal(err)
	}
	return accessText(u.Access)
}

func TestCompanyGroups(t *testing.T) {
	c := newCompanyCase(t, CompanyGroup{Group: "infra", Role: "admin"}, CompanyGroup{Group: "support", Role: "viewer", Projects: []string{"shop"}})
	c.p.Who = map[string]any{"sub": "42", "preferred_username": "Maria.Silva@example.com", "groups": []string{"/support", "other"}}
	name, session, until, err := c.come()
	if err != nil || name != "maria_silva" || session == "" || time.Until(until) > companyStay {
		t.Fatal(name, until, err)
	}
	if got := c.access(name); got != "shop: viewer" {
		t.Error(got)
	}
	// Another name and another group there, and the same person here.
	c.p.Who["preferred_username"], c.p.Who["groups"] = "ana", "infra"
	if name, _, _, err = c.come(); err != nil || name != "maria_silva" || !strings.HasPrefix(c.access(name), "all: admin") {
		t.Error(name, c.access("maria_silva"), err)
	}
	// Out of the groups, they lose it all, also in a key.
	key, err := c.h.AddKey(t.Context(), Who{Name: name}, "laptop", false)
	if err != nil {
		t.Fatal(err)
	}
	c.p.Who["groups"] = []string{}
	if _, session, _, err = c.come(); CodeOf(ErrorOf(err)) != "forbidden" || session != "" {
		t.Error(err)
	}
	if who, err := c.h.WhoHas(t.Context(), Hash(key)); err != nil || who.Everywhere().Role != "" || who.In("shop").Role != "" {
		t.Errorf("%+v %v", who, err)
	}
	// Somebody new without a group is not even created.
	c.p.Who = map[string]any{"sub": "43", "preferred_username": "joao"}
	if _, _, _, err = c.come(); CodeOf(ErrorOf(err)) != "forbidden" {
		t.Error(err)
	}
	if _, err := c.h.Store.User(t.Context(), "joao"); !errors.Is(err, store.ErrNotFound) {
		t.Error(err)
	}
	// The groups can come only when the provider is asked again.
	c.p.Info = map[string]any{"sub": "43", "groups": []string{"support"}}
	if name, _, _, err = c.come(); err != nil || name != "joao" {
		t.Error(name, err)
	}
	c.p.Info["sub"] = "somebody else"
	c.p.Who["sub"] = "44"
	if _, _, _, err = c.come(); err == nil {
		t.Error("the groups of another person")
	}
}

// Nobody becomes a user of here by having the same name in the company.
func TestCompanyDoesNotTakeAName(t *testing.T) {
	c := newCompanyCase(t)
	ctx := t.Context()
	c.p.Who = map[string]any{"sub": "7", "preferred_username": "ana"}
	if _, session, _, err := c.come(); CodeOf(ErrorOf(err)) != "forbidden" || session != "" {
		t.Fatal(err)
	}
	// She connects them, with her password, in her browser.
	if _, _, err := c.h.GoCompany(ctx, passOrigin, "ana", c.session, "not hers"); ErrorOf(err).Field != "password" {
		t.Error(err)
	}
	travel := func(user string, session []byte) error {
		to, browser, err := c.h.GoCompany(ctx, passOrigin, "ana", c.session, passWord)
		if err != nil {
			t.Fatal(err)
		}
		state, code, _ := c.p.Visit(t, to)
		_, opened, _, err := c.h.BackCompany(ctx, state, code, browser, user, session)
		if opened != "" {
			t.Error("it does not open another session")
		}
		return err
	}
	if err := travel("ana", []byte("another browser")); err == nil {
		t.Error("in another browser")
	}
	if err := travel("", nil); err == nil {
		t.Error("nobody is signed in")
	}
	if err := travel("ana", c.session); err != nil {
		t.Fatal(err)
	}
	if name, _, _, err := c.come(); err != nil || name != "ana" {
		t.Error(name, err)
	}
	if err := c.h.Disconnect(ctx, "ana"); err != nil {
		t.Fatal(err)
	}
	if _, _, _, err := c.come(); err == nil {
		t.Error("it was disconnected")
	}
	// Who has only the company does not stay without a way in.
	c.p.Who = map[string]any{"sub": "8", "preferred_username": "maria"}
	if _, _, _, err := c.come(); err != nil {
		t.Fatal(err)
	}
	if err := c.h.Disconnect(ctx, "maria"); err == nil {
		t.Error("she has no password")
	}
}

func TestCompanyAnswerIsChecked(t *testing.T) {
	c := newCompanyCase(t)
	ctx := t.Context()
	c.p.Who = map[string]any{"sub": "7", "preferred_username": "maria"}
	for name, change := range map[string]func(map[string]any){
		"another client":  func(m map[string]any) { m["aud"] = "other" },
		"another issuer":  func(m map[string]any) { m["iss"] = "https://evil.example.com" },
		"old":             func(m map[string]any) { m["exp"] = time.Now().Add(-time.Hour).Unix() },
		"another request": func(m map[string]any) { m["nonce"] = "x" },
		"nobody":          func(m map[string]any) { m["sub"] = "" },
	} {
		c.p.Change = change
		if _, session, _, err := c.come(); !errors.Is(err, ErrCompany) || session != "" {
			t.Errorf("%s: %v", name, err)
		}
	}
	c.p.Change = nil
	to, browser, err := c.h.GoCompany(ctx, passOrigin, "", nil, "")
	if err != nil {
		t.Fatal(err)
	}
	state, code, _ := c.p.Visit(t, to)
	if _, _, _, err := c.h.BackCompany(ctx, state, code, "another browser", "", nil); err == nil {
		t.Error("somebody sent their own answer to another person")
	}
	if _, _, _, err := c.h.BackCompany(ctx, state, code, browser, "", nil); err == nil {
		t.Error("twice")
	}
	c.p.Broken = true
	if _, _, _, err := c.come(); !errors.Is(err, ErrCompany) {
		t.Error(err)
	}
	if strings.Contains(c.log.String(), companytest.Secret) || !strings.Contains(c.log.String(), "503") {
		t.Error(c.log)
	}
	if _, _, _, err := c.h.SignIn(ctx, "ana", passWord, ""); err != nil {
		t.Error("the owner stayed outside", err)
	}
}

func TestSetCompany(t *testing.T) {
	c := newCompanyCase(t)
	ctx := t.Context()
	kept := func() store.Company {
		k, err := c.h.Store.Company(ctx)
		if err != nil {
			t.Fatal(err)
		}
		return k
	}
	if k := kept(); bytes.Contains(k.OIDCSecret, []byte(companytest.Secret)) || strings.Contains(k.Settings, companytest.Secret) {
		t.Error("the secret is not closed")
	}
	same := c.oidc()
	same.OIDCSecret = ""
	c.set(same)
	if kept().OIDCSecret == nil {
		t.Error("the secret was lost")
	}
	// The secret of a place never goes to another one.
	same.OIDC.Client = "other"
	c.set(same)
	if kept().OIDCSecret != nil {
		t.Error("the secret went to another client")
	}
	for name, change := range map[string]func(*NewCompany){
		"http":         func(n *NewCompany) { n.OIDC.Issuer = "http://example.com" },
		"no client":    func(n *NewCompany) { n.OIDC.Client = "" },
		"nobody there": func(n *NewCompany) { n.OIDC.Issuer = "https://127.0.0.1:1" },
		"ca":           func(n *NewCompany) { n.OIDC.CA = "x" },
		"unknown ca":   func(n *NewCompany) { n.OIDC.CA = "" },
		"role":         func(n *NewCompany) { n.Groups = []CompanyGroup{{Group: "a", Role: "king"}} },
		"project": func(n *NewCompany) {
			n.Groups = []CompanyGroup{{Group: "a", Role: "viewer", Projects: []string{"none"}}}
		},
		"ldap password": func(n *NewCompany) { n.LDAP = &company.LDAP{Address: "ldaps://127.0.0.1:1", Account: "a", Base: "b"} },
	} {
		n := c.oidc()
		change(&n)
		if err := c.h.SetCompany(ctx, n); ErrorOf(err).Code != "invalid" || ErrorOf(err).Field == "" {
			t.Errorf("%s: %v", name, err)
		}
	}
	c.set(NewCompany{})
	if k := kept(); k.Settings != "" || k.OIDCSecret != nil {
		t.Errorf("%+v", k)
	}
	if _, _, err := c.h.GoCompany(ctx, passOrigin, "", nil, ""); ErrorOf(err).Code != "invalid" {
		t.Error(err)
	}
}

const mariaDN = "uid=maria,ou=people,dc=example,dc=com"

func newLDAPCase(t *testing.T) (*companyCase, *companytest.Directory) {
	t.Helper()
	d := companytest.NewDirectory(t,
		companytest.Entry{DN: mariaDN, Password: "password of maria", Has: map[string][]string{"uid": {"maria"}, "displayName": {"Maria Silva"}, "mail": {"Maria@example.com"}, "entryUUID": {"u-1"}, "memberOf": {"cn=infra,ou=groups,dc=example,dc=com"}}},
		companytest.Entry{DN: "uid=ana,ou=people,dc=example,dc=com", Password: "of another ana", Has: map[string][]string{"uid": {"ana"}, "entryUUID": {"u-2"}}},
		companytest.Entry{DN: "uid=rita,ou=people,dc=example,dc=com", Password: "password of rita", Has: map[string][]string{"uid": {"rita@example.com"}, "entryUUID": {"u-3"}, "memberOf": {"cn=infra,ou=groups,dc=example,dc=com"}}},
		companytest.Entry{DN: "uid=jo,ou=people,dc=example,dc=com", Password: "password of jo", Has: map[string][]string{"uid": {"jo"}, "entryUUID": {"u-4"}}},
		companytest.Entry{DN: "cn=support,ou=groups,dc=example,dc=com", Has: map[string][]string{"cn": {"support"}, "member": {"uid=jo,ou=people,dc=example,dc=com"}}})
	c := newCompanyCase(t)
	c.set(NewCompany{Company: Company{LDAP: &company.LDAP{Address: d.Address, Account: companytest.Reader, Base: "dc=example,dc=com", CA: d.CA},
		Groups: []CompanyGroup{{Group: "cn=infra,ou=groups,dc=example,dc=com", Role: "admin"}, {Group: "support", Role: "viewer"}}}, LDAPPassword: companytest.Secret})
	return c, d
}

func TestLDAP(t *testing.T) {
	c, d := newLDAPCase(t)
	before := d.Asked() // when an admin saved it
	ctx := t.Context()
	for name, password := range map[string]string{"maria": "password of maria", "jo": "password of jo"} {
		who, session, until, err := c.h.SignIn(ctx, name, password, "")
		if err != nil || who != name || session == "" || time.Until(until) > companyStay {
			t.Error(who, until, err)
		}
	}
	if m, j := c.access("maria"), c.access("jo"); !strings.HasPrefix(m, "all: admin") || !strings.HasPrefix(j, "all: viewer") {
		t.Error(m, j)
	}
	for name, password := range map[string]string{
		"maria": "not hers", "jo": "", "nobody": "x", "*": "password of maria", "mar*": "password of maria",
		"maria)(uid=*": "password of maria", "reader": companytest.Secret,
	} {
		if _, session, _, err := c.h.SignIn(ctx, name, password, ""); !errors.Is(err, ErrSignIn) || session != "" {
			t.Errorf("%q: %v", name, err)
		}
	}
	if asked := strings.TrimPrefix(d.Asked(), before); strings.Contains(asked, "(uid=*)") {
		t.Error(asked)
	}
	// Who has a password here uses that one, and not the one of who has the same name.
	if _, _, _, err := c.h.SignIn(ctx, "ana", "of another ana", ""); !errors.Is(err, ErrSignIn) {
		t.Error(err)
	}
	if who, _, _, err := c.h.SignIn(ctx, "ana", passWord, ""); err != nil || who != "ana" {
		t.Error(err)
	}
	// Out of the company.
	d.Set()
	if _, _, _, err := c.h.SignIn(ctx, "maria", "password of maria", ""); !errors.Is(err, ErrSignIn) {
		t.Error(err)
	}
}

func TestReadCompany(t *testing.T) {
	c, err := ReadCompany([]byte("oidc:\n  issuer: https://id.example.com\n  client: capiops\ngroups:\n  - {group: infra, role: admin}\n"))
	if err != nil || c.OIDC.Title != "id.example.com" || c.OIDC.GroupsClaim != "groups" || len(c.Groups) != 1 {
		t.Fatalf("%+v %v", c, err)
	}
	text, err := CompanyText(*c)
	if err != nil {
		t.Fatal(err)
	}
	if again, err := ReadCompany(text); err != nil || *again.OIDC != *c.OIDC {
		t.Errorf("%s %v", text, err)
	}
	if text, _ = CompanyText(Company{}); len(text) == 0 {
		t.Error("no example")
	}
	if c, err := ReadCompany(text); err != nil || !c.empty() {
		t.Error("the example is not a company", err)
	}
	// And it is good when the # is taken out.
	var full []string
	for _, l := range strings.Split(string(text), "\n") {
		if rest, ok := strings.CutPrefix(l, "# "); ok && (strings.HasPrefix(rest, " ") || strings.HasSuffix(rest, ":")) {
			full = append(full, rest)
		}
	}
	if c, err := ReadCompany([]byte(strings.Join(full, "\n"))); err != nil || c.OIDC == nil || c.LDAP == nil || len(c.Groups) != 2 {
		t.Errorf("%v\n%s", err, strings.Join(full, "\n"))
	}
	for text, want := range map[string]string{
		"oidc:\n  issuer: https://a.example.com\n  secret: x\n": "line 3: unknown field",
		"groups: []\n": "line 1: say where",
		"ldap: {address: \"http://x\", account: a, base: b}\n":                                   "address is the one of the directory",
		"ldap: {address: \"ldaps://x\", account: a, base: b, login: \"a)(b\"}\n":                 "login is the attribute",
		"oidc: {issuer: \"https://a.example.com\", client: a}\ngroups:\n  - {group: x, role: y}": "line 3: say what x can do",
	} {
		if _, err := ReadCompany([]byte(text)); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: %v", text, err)
		}
	}
}

func TestUserName(t *testing.T) {
	for in, want := range map[string]string{"Maria.Silva@example.com": "maria_silva", "joao-b": "joao_b", "7up": "_7up", "": "", "@x": "", "..": "", strings.Repeat("a", 41): ""} {
		if got, err := userName(in); got != want || (err == nil) != (want != "") {
			t.Errorf("%q: %q %v", in, got, err)
		}
	}
}

// old makes the last time that the company spoke of somebody be long ago.
func (c *companyCase) old(name string) {
	c.Helper()
	now, err := c.h.Store.Company(c.Context())
	if err != nil {
		c.Fatal(err)
	}
	if err := c.h.Store.SetCompany(c.Context(), now, []store.Follow{{User: store.User{Name: name}, Out: true}}); err != nil {
		c.Fatal(err)
	}
}

// Who leaves the company cannot sign in there, so nothing that they have here goes
// on for long.
func TestCompanyKeysEnd(t *testing.T) {
	infra := CompanyGroup{Group: "infra", Role: "admin"}
	c := newCompanyCase(t, infra)
	ctx := t.Context()
	c.p.Who = map[string]any{"sub": "1", "preferred_username": "maria", "groups": []string{"infra"}}
	name, session, _, err := c.come()
	if err != nil {
		t.Fatal(err)
	}
	key, err := c.h.AddKey(ctx, Who{Name: name}, "laptop", false)
	if err != nil {
		t.Fatal(err)
	}
	role := func() (string, error) {
		who, err := c.h.WhoHas(ctx, Hash(key))
		return string(who.Everywhere().Role), err
	}
	if r, err := role(); err != nil || r != "admin" {
		t.Fatal(r, err)
	}
	c.old(name)
	if _, err := role(); !errors.Is(err, ErrStale) {
		t.Error(err)
	}
	if _, session, _, err = c.come(); err != nil {
		t.Fatal(err)
	}
	if _, err := role(); err != nil {
		t.Error("they are of the company again", err)
	}
	// The admin gives the group less, and it counts at once.
	c.set(c.oidc(CompanyGroup{Group: "infra", Role: "viewer"}))
	if r, err := role(); err != nil || r != "viewer" {
		t.Error(r, err)
	}
	c.set(NewCompany{})
	if _, err := role(); !errors.Is(err, ErrStale) {
		t.Error(err)
	}
	if _, err := c.h.WhoIn(ctx, Hash(session)); !errors.Is(err, store.ErrNotFound) {
		t.Error("the browser stayed in", err)
	}
}

// Somebody who tries many passwords does not close the account of a person in the
// whole company.
func TestLDAPDoesNotCloseAccounts(t *testing.T) {
	c, d := newLDAPCase(t)
	ctx := t.Context()
	if _, _, _, err := c.h.SignIn(ctx, "maria", "password of maria", ""); err != nil {
		t.Fatal(err)
	}
	before := d.Wrong()
	for range 3 * mostWrong {
		_, _, _, _ = c.h.SignIn(ctx, "maria", "x", "")
	}
	if n := d.Wrong() - before; n != mostWrong {
		t.Error(n, "wrong passwords got there")
	}
	if _, _, _, err := c.h.SignIn(ctx, "maria", "password of maria", ""); ErrorOf(err).Code != "rate_limited" {
		t.Error(err)
	}
	// In her browser she still comes in, and it begins again.
	if c.h.KnownBrowser(ctx, "Maria@example.com") == "" || c.h.KnownBrowser(ctx, "nobody") != "" {
		t.Error("no browser is known")
	}
	if _, _, _, err := c.h.SignIn(Asking(ctx, Asker{Known: true}), "maria", "password of maria", ""); err != nil {
		t.Error(err)
	}
	if _, _, _, err := c.h.SignIn(ctx, "maria", "password of maria", ""); err != nil {
		t.Error(err)
	}
}

// In a directory, a short name can be of two groups.
func TestShortGroupGivesLittle(t *testing.T) {
	c, d := newLDAPCase(t)
	n := NewCompany{Company: Company{LDAP: &company.LDAP{Address: d.Address, Account: companytest.Reader, Base: "dc=example,dc=com", CA: d.CA},
		Groups: []CompanyGroup{{Group: "support", Role: "admin"}}}, LDAPPassword: companytest.Secret}
	if err := c.h.SetCompany(t.Context(), n); ErrorOf(err).Field != "groups" {
		t.Error(err)
	}
	both := Company{Groups: n.Groups}
	if a := c.h.accessFor(both, n.LDAP.Provider(), []string{"support"}); len(a) != 0 {
		t.Error(a)
	}
	if a := c.h.accessFor(both, "oidc https://id.example.com", []string{"support"}); len(a) != 1 {
		t.Error(a)
	}
}

// Who connected an account of a company that is not used anymore is not told that
// they can come in with it.
func TestConnectedNeedsTheCompany(t *testing.T) {
	c := newCompanyCase(t)
	ctx := t.Context()
	_, kept, err := c.h.company(ctx)
	if err != nil {
		t.Fatal(err)
	}
	id := store.Identity{Provider: c.oidc().OIDC.Provider(), Subject: "1", User: "ana", Known: newKnown(), Settings: kept.Settings}
	_, hash, err := c.h.Store.UserPassword(ctx, "ana")
	if err != nil {
		t.Fatal(err)
	}
	if err := c.h.Store.Connect(ctx, id, hash); err != nil {
		t.Fatal(err)
	}
	for _, want := range []bool{true, false} {
		me, err := c.h.For(By{Who: Who{Name: "ana", Owner: true}}).Me(ctx)
		if err != nil || me.Connected != want {
			t.Error(me.Connected, err)
		}
		c.set(NewCompany{})
	}
}

// An invitation takes what the company gave, so the keys do not go on without
// anybody saying that the person is still there.
func TestInviteEndsKeysOfTheCompany(t *testing.T) {
	c := newCompanyCase(t, CompanyGroup{Group: "infra", Role: "admin"})
	ctx := Asking(t.Context(), Asker{Name: "ana"})
	c.p.Who = map[string]any{"sub": "1", "preferred_username": "maria", "groups": []string{"infra"}}
	name, _, _, err := c.come()
	if err != nil {
		t.Fatal(err)
	}
	key, err := c.h.AddKey(ctx, Who{Name: name}, "laptop", false)
	if err != nil {
		t.Fatal(err)
	}
	c.old(name)
	if err := c.h.Store.Invite(ctx, name, hashCode("x"), time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if who, err := c.h.WhoHas(ctx, Hash(key)); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("%+v %v", who, err)
	}
}

// Who can only make groups in a part of the directory does not write there the name
// of another one.
func TestGroupWithTheNameOfAnother(t *testing.T) {
	c, d := newLDAPCase(t)
	d.Set(companytest.Entry{DN: "uid=eva,ou=part,dc=example,dc=com", Password: "password of eva", Has: map[string][]string{"uid": {"eva"}, "entryUUID": {"u-9"},
		"memberOf": {`cn=cn\=infra\,ou\=groups\,dc\=example\,dc\=com,ou=part,dc=example,dc=com`}}})
	if who, session, _, err := c.h.SignIn(t.Context(), "eva", "password of eva", ""); CodeOf(ErrorOf(err)) != "forbidden" || session != "" {
		t.Error(who, err)
	}
}

// Without what never changes of a person there is only a name, that another one can
// have later.
func TestLDAPNeedsWhatNeverChanges(t *testing.T) {
	c, d := newLDAPCase(t)
	n := NewCompany{Company: Company{LDAP: &company.LDAP{Address: d.Address, Account: companytest.Reader, Base: "dc=example,dc=com", CA: d.CA}}, LDAPPassword: companytest.Secret}
	d.Set(companytest.Entry{DN: mariaDN, Password: "password of maria", Has: map[string][]string{"uid": {"maria"}}})
	if _, session, _, err := c.h.SignIn(t.Context(), "maria", "password of maria", ""); !errors.Is(err, ErrCompany) || session != "" {
		t.Error(err)
	}
	if !strings.Contains(c.log.String(), "entryUUID") {
		t.Error("the log does not say why", c.log)
	}
	if err := c.h.SetCompany(t.Context(), n); ErrorOf(err).Field != "ldap" {
		t.Error(err)
	}
}

// An admin changes the login while somebody is on the way back from the company.
func TestCompanyChangesMeanwhile(t *testing.T) {
	infra := CompanyGroup{Group: "infra", Role: "admin"}
	c := newCompanyCase(t, infra)
	ctx := t.Context()
	before, kept, err := c.h.company(ctx)
	if err != nil {
		t.Fatal(err)
	}
	maria := company.Person{Provider: before.OIDC.Provider(), Subject: "1", Name: "maria", Groups: []string{"infra"}, How: "with Acme"}
	c.set(NewCompany{})
	if _, session, _, err := c.h.come(ctx, before, kept.Settings, maria); !errors.Is(err, errTrip) || session != "" {
		t.Error(err)
	}
	if _, err := c.h.Store.User(ctx, "maria"); !errors.Is(err, store.ErrNotFound) {
		t.Error("she was created", err)
	}
	// And the same for who was here before, with a group that gives less now.
	c.set(c.oidc(infra))
	if before, kept, err = c.h.company(ctx); err != nil {
		t.Fatal(err)
	}
	if _, _, _, err := c.h.come(ctx, before, kept.Settings, maria); err != nil {
		t.Fatal(err)
	}
	c.set(c.oidc(CompanyGroup{Group: "infra", Role: "viewer"}))
	if _, session, _, err := c.h.come(ctx, before, kept.Settings, maria); !errors.Is(err, errTrip) || session != "" {
		t.Error(err)
	}
	if got := c.access("maria"); !strings.HasPrefix(got, "all: viewer") {
		t.Error(got)
	}
	if err := c.h.connect(ctx, "ana", "x", kept.Settings, company.Person{Provider: maria.Provider, Subject: "2"}); !errors.Is(err, errTrip) {
		t.Error(err)
	}
}

// What the provider says about the person is as secret as the rest.
func TestProviderIsAllEncrypted(t *testing.T) {
	c := newCompanyCase(t)
	c.p.InfoAt = "http://id.example.com/me"
	if err := c.h.SetCompany(t.Context(), c.oidc()); ErrorOf(err).Field != "oidc" {
		t.Error(err)
	}
}
