package app

import (
	"bytes"
	"cmp"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/capikit/capiops/internal/company"
	"github.com/capikit/capiops/internal/store"
	"go.yaml.in/yaml/v3"
)

// A company already has a place that knows its people: with OpenID Connect, as
// Keycloak and Entra ID, or a directory with LDAP, as Active Directory and
// OpenLDAP. With it, each one comes in with the account that they have there, and
// the groups of the company say what they can do here.
//
// A person is known by an identifier that never changes, and never by the name: in
// many companies people change their own. So a user that exists here is not given to
// who comes with the same name. They connect one to the other in Settings, with
// their password.
//
// Who has a password here goes on coming in with it, also when the company does not
// answer. That is how the owner is never locked out.

// Company is how to reach it. In YAML it is sign_in, of setup.yaml.
type Company struct {
	OIDC *company.OIDC `yaml:"oidc,omitempty" json:"oidc,omitempty"`
	LDAP *company.LDAP `yaml:"ldap,omitempty" json:"ldap,omitempty"`
	// Groups say what the people of each one can do. Without any, who comes in the
	// first time can do nothing until an admin says so.
	Groups []CompanyGroup `yaml:"groups,omitempty" json:"groups,omitempty"`
}

// CompanyGroup is as a user of setup.yaml: in all projects, unless it says which.
type CompanyGroup struct {
	Group    string   `yaml:"group" json:"group"`
	Role     string   `yaml:"role" json:"role"`
	Projects []string `yaml:"projects,omitempty" json:"projects,omitempty"`
	Hosts    []string `yaml:"hosts,omitempty" json:"hosts,omitempty"`
	Tasks    []string `yaml:"tasks,omitempty" json:"tasks,omitempty"`
	Vault    bool     `yaml:"vault,omitempty" json:"vault,omitempty"`
}

func (g CompanyGroup) access() []store.Access {
	return SetupUser{Role: g.Role, Projects: g.Projects, Hosts: g.Hosts, Tasks: g.Tasks, Vault: g.Vault}.access()
}

// NewCompany also has the secrets. An empty one keeps the one that is there, if it
// goes to the same place.
type NewCompany struct {
	Company
	OIDCSecret   string `json:"oidc_secret"`
	LDAPPassword string `json:"ldap_password"`
}

const (
	// companyStay is how long a browser stays in: who leaves the company is not in
	// for a whole month.
	companyStay = 12 * time.Hour
	// companyKeys is how long their keys work without them signing in again.
	companyKeys = 7 * 24 * time.Hour

	// StaleText is what the person reads, in the terminal.
	StaleText = "the company has to say again that you are of it: sign in to this server with the browser, and your keys work for 7 more days"

	aboutOIDC = "secret of the login of the company"
	aboutLDAP = "password of the directory of the company"
)

var (
	// ErrStale is for a key of who did not come in with the company for some time.
	ErrStale   = fmt.Errorf("%s: %w", StaleText, store.ErrNotFound)
	errNoGroup = denied("your account of the company came in, and none of its groups can do anything here. Ask an admin of this capiops")
	errTaken   = denied("there is already a user with your name here. If it is you, sign in with your password and connect your account of the company in Settings. If not, ask an admin")
	// ErrCompany does not tell who is outside what went wrong: that is in the log.
	ErrCompany = errors.New("the login of the company does not answer as it should now. Who runs capiops can see why in its log")
)

func (c Company) empty() bool { return c.OIDC == nil && c.LDAP == nil }

// String says which ones there are.
func (c Company) String() string {
	var out []string
	if c.OIDC != nil {
		out = append(out, "OpenID Connect, "+c.OIDC.Issuer)
	}
	if c.LDAP != nil {
		out = append(out, "LDAP, "+c.LDAP.Address)
	}
	return strings.Join(out, " and ")
}

// readCompany finds the mistakes of sign_in, with their lines.
func readCompany(n *yaml.Node) (c *Company, err error) {
	part, err := fields(n, "sign_in", "oidc", "ldap", "groups")
	if err != nil {
		return nil, err
	}
	c = &Company{}
	if x := part["oidc"]; x != nil {
		if _, err := fields(x, "oidc", "issuer", "client", "title", "groups_claim", "ca"); err != nil {
			return nil, err
		}
		c.OIDC = &company.OIDC{}
		if err := x.Decode(c.OIDC); err != nil {
			return nil, wrongAt(x.Line, "the fields of oidc are texts")
		}
		if err := c.OIDC.Check(); err != nil {
			return nil, wrongAt(x.Line, "%w", err)
		}
	}
	if x := part["ldap"]; x != nil {
		if _, err := fields(x, "ldap", "address", "account", "base", "login", "ca"); err != nil {
			return nil, err
		}
		c.LDAP = &company.LDAP{}
		if err := x.Decode(c.LDAP); err != nil {
			return nil, wrongAt(x.Line, "the fields of ldap are texts")
		}
		if err := c.LDAP.Check(); err != nil {
			return nil, wrongAt(x.Line, "%w", err)
		}
	}
	if c.empty() {
		return nil, wrongAt(n.Line, "say where the people of the company are: oidc, ldap, or both")
	}
	all, err := items(part["groups"], "groups")
	if err != nil {
		return nil, err
	}
	for _, x := range all {
		if _, err := fields(x, "a group", "group", "role", "projects", "hosts", "tasks", "vault"); err != nil {
			return nil, err
		}
		var g CompanyGroup
		if err := x.Decode(&g); err != nil {
			return nil, wrongAt(x.Line, "group and role are texts, projects, hosts and tasks are lists like [one, two], and vault is true or false")
		}
		if err := g.check(); err != nil {
			return nil, wrongAt(x.Line, "%w", err)
		}
		c.Groups = append(c.Groups, g)
	}
	return c, nil
}

// ReadCompany reads the text that an admin edits: what is in sign_in.
func ReadCompany(text []byte) (*Company, error) {
	var doc yaml.Node
	if err := yaml.Unmarshal(text, &doc); err != nil {
		return nil, Invalid(errors.New(strings.TrimPrefix(err.Error(), "yaml: ")))
	}
	if len(doc.Content) == 0 {
		return &Company{}, nil // all of it was taken out
	}
	c, err := readCompany(doc.Content[0])
	if err != nil {
		return nil, Invalid(errors.New(strings.TrimPrefix(err.Error(), "setup.yaml, ")))
	}
	return c, nil
}

func (g CompanyGroup) check() error {
	if strings.TrimSpace(g.Group) == "" {
		return errors.New("say the name of the group")
	}
	if !slices.Contains(Roles, Role(g.Role)) {
		return fmt.Errorf("say what %s can do: role: viewer, operator or admin", g.Group)
	}
	return nil
}

// Company is how it is now, without the secrets.
func (h *Home) Company(ctx context.Context) (Company, error) {
	c, _, err := h.company(ctx)
	return c, err
}

func (h *Home) company(ctx context.Context) (c Company, kept store.Company, err error) {
	if kept, err = h.Store.Company(ctx); err != nil || kept.Settings == "" {
		return c, kept, err
	}
	return c, kept, json.Unmarshal([]byte(kept.Settings), &c)
}

// SetCompany tries it first, so that what is kept works. An empty one takes it out.
func (h *Home) SetCompany(ctx context.Context, in NewCompany) error {
	before, kept, err := h.company(ctx)
	if err != nil {
		return err
	}
	c := in.Company
	if c.empty() {
		if before.empty() {
			return nil
		}
		after, said, err := h.followAll(ctx, c)
		if err != nil {
			return err
		}
		return h.changing(ctx, store.Change{Action: "sign in login delete", Before: before.String(), Detail: strings.TrimPrefix(said, "; ")}, func(ctx context.Context) error { return h.Store.SetCompany(ctx, store.Company{}, after) })
	}
	var next store.Company
	if o := c.OIDC; o != nil {
		if err := o.Check(); err != nil {
			return Wrong("oidc", err)
		}
		if in.OIDCSecret != "" {
			if next.OIDCSecret, err = h.Vault.Seal(ctx, []byte(in.OIDCSecret), aboutOIDC); err != nil {
				return err
			}
		} else if b := before.OIDC; b != nil && b.Issuer == o.Issuer && b.Client == o.Client && b.CA == o.CA {
			next.OIDCSecret = kept.OIDCSecret
		}
		if err := o.Try(ctx); err != nil {
			return Wrong("oidc", fmt.Errorf("the provider did not answer as one of OpenID Connect: %w", err))
		}
	}
	if l := c.LDAP; l != nil {
		if err := l.Check(); err != nil {
			return Wrong("ldap", err)
		}
		password := in.LDAPPassword
		if password != "" {
			if next.LDAPPassword, err = h.Vault.Seal(ctx, []byte(password), aboutLDAP); err != nil {
				return err
			}
		} else if b := before.LDAP; b != nil && b.Address == l.Address && b.Account == l.Account && b.CA == l.CA && kept.LDAPPassword != nil {
			next.LDAPPassword = kept.LDAPPassword
			was, err := h.Vault.Unseal(ctx, kept.LDAPPassword, aboutLDAP)
			if err != nil {
				return err
			}
			password = string(was)
		} else {
			return Wrong("ldap_password", errors.New("the password of the account of the directory is missing"))
		}
		if err := l.Try(ctx, password); err != nil {
			return Wrong("ldap", err)
		}
	}
	for _, g := range c.Groups {
		if err := g.check(); err != nil {
			return Wrong("groups", err)
		}
		if c.LDAP != nil && c.OIDC == nil && g.needsWhole() {
			return Wrong("groups", fmt.Errorf("the group %s gives much, so write all of its name, as in cn=%s,ou=groups,%s: another one in the directory can have the same short name", g.Group, g.Group, c.LDAP.Base))
		}
		if err := h.checkAccess(g.access(), nil); err != nil {
			return Wrong("groups", fmt.Errorf("the group %s: %w", g.Group, err))
		}
	}
	text, err := json.Marshal(c)
	if err != nil {
		return err
	}
	next.Settings = string(text)
	after, said, err := h.followAll(ctx, c)
	if err != nil {
		return err
	}
	what := store.Change{Action: "sign in login set", Before: before.String(), After: c.String(), Detail: groupsText(c.Groups) + said}
	return h.changing(ctx, what, func(ctx context.Context) error { return h.Store.SetCompany(ctx, next, after) })
}

func groupsText(all []CompanyGroup) string {
	var out []string
	for _, g := range all {
		out = append(out, g.Group+" ("+accessText(g.access())+")")
	}
	return cmp.Or(strings.Join(out, "; "), "no groups")
}

// sameGroup compares as people write them: a directory does not care about big
// letters, and Keycloak begins with a /.
func sameGroup(a, b string) bool {
	return strings.EqualFold(strings.TrimPrefix(a, "/"), strings.TrimPrefix(b, "/"))
}

// has says whether somebody can come in now with this provider.
func (c Company) has(provider string) bool {
	return c.OIDC != nil && provider == c.OIDC.Provider() || c.LDAP != nil && provider == c.LDAP.Provider()
}

// needsWhole is for a group that gives much. In a directory, who looks after only a
// part of it can make another group with the same short name there.
func (g CompanyGroup) needsWhole() bool {
	return (Role(g.Role) == Admin || g.Vault) && !strings.Contains(g.Group, "=")
}

// accessFor is what the groups of somebody give. When two of them speak of the same
// project, the first of the list of the admin is the one that counts. A project that
// is not here anymore does not get in the way.
func (h *Home) accessFor(c Company, provider string, groups []string) []store.Access {
	out := []store.Access{}
	for _, g := range c.Groups {
		if !slices.ContainsFunc(groups, func(x string) bool { return sameGroup(x, g.Group) }) || g.needsWhole() && strings.HasPrefix(provider, "ldap ") {
			continue
		}
		for _, a := range g.access() {
			if slices.ContainsFunc(out, func(o store.Access) bool { return o.Project == a.Project }) {
				continue
			}
			if a.Project != All {
				if _, err := h.Project(a.Project); err != nil {
					continue
				}
			}
			if Role(a.Role) == Operator && len(a.Tasks) == 0 {
				a.Tasks = []string{All}
			}
			out = append(out, a)
		}
	}
	return out
}

// userName makes one of here from the name in the company: Maria.Silva@example.com
// is maria_silva.
func userName(theirs string) (string, error) {
	name, _, _ := strings.Cut(strings.ToLower(strings.TrimSpace(theirs)), "@")
	name = strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
			return r
		}
		return '_'
	}, name)
	if name != "" && name[0] >= '0' && name[0] <= '9' {
		name = "_" + name
	}
	if strings.Trim(name, "_") == "" || checkName(name) != nil {
		return "", denied("your account of the company has no name that is good here: it has letters and numbers, and at most %d of them", longestName)
	}
	return name, nil
}

// come opens the door for somebody that the company knows.
// Settings are the ones that the company was asked with.
func (h *Home) come(ctx context.Context, c Company, settings string, p company.Person) (name, session string, until time.Time, err error) {
	defer func() {
		if errors.Is(err, store.ErrCompanyChanged) {
			err = errTrip
		}
	}()
	if needs, err := h.NeedsOwner(ctx); err != nil || needs {
		return "", "", until, cmp.Or(err, ErrRegister)
	}
	access := h.accessFor(c, p.Provider, p.Groups)
	id, err := h.Store.Identity(ctx, p.Provider, p.Subject)
	switch {
	case errors.Is(err, store.ErrNotFound):
		if len(c.Groups) > 0 && len(access) == 0 {
			return "", "", until, errNoGroup
		}
		if name, err = userName(p.Name); err != nil {
			return "", "", until, err
		}
		u := store.User{Name: name, Access: access}
		// What the company says is only a start: the door does not close for it.
		u.FullName, _ = cleanFullName(p.FullName)
		u.Email, _ = cleanEmail(p.Email)
		id = store.Identity{Provider: p.Provider, Subject: p.Subject, User: name, Made: true, Known: newKnown(), Settings: settings}
		what := store.Change{Action: "user create", Target: name, After: accessText(access), Detail: "they came in " + p.How}
		err = h.changing(as(ctx, name), what, func(ctx context.Context) error {
			return h.Store.AddCompanyUser(ctx, u, id)
		})
		if errors.Is(err, store.ErrName) {
			return "", "", until, errTaken
		}
		if err == nil {
			h.out.set(outUser(name), false) // there was one with this name before
		}
	case err == nil && id.Made && len(c.Groups) > 0:
		err = h.follow(ctx, id.User, access, settings, p.How)
	}
	if err != nil {
		return id.User, "", until, err
	}
	id.Groups, id.Settings = p.Groups, settings
	session, until, err = h.openSession(ctx, id.User, p.How, companyStay, store.Proof{Identity: &id})
	return id.User, session, until, err
}

func newKnown() []byte {
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	return b
}

// followAll is for who came in with the company, when an admin changes how: the
// groups count at once, and who has no way to come in anymore is out.
func (h *Home) followAll(ctx context.Context, c Company) (out []store.Follow, said string, err error) {
	all, err := h.Store.Identities(ctx, "")
	if err != nil {
		return nil, "", err
	}
	var changed, gone []string
	for _, i := range all {
		if !i.Made {
			continue
		}
		u, err := h.Store.User(ctx, i.User)
		if err != nil {
			return nil, "", err
		}
		f := store.Follow{User: store.User{Name: i.User, Access: u.Access}}
		f.Out = !c.has(i.Provider)
		if f.Out {
			gone = append(gone, i.User)
		} else if len(c.Groups) > 0 {
			access := h.accessFor(c, i.Provider, i.Groups)
			if f.Access = accessText(u.Access) != accessText(access); f.Access {
				f.User.Access, changed = access, append(changed, i.User)
			}
		}
		if f.Out || f.Access {
			out = append(out, f)
		}
	}
	if len(changed) > 0 {
		said += "; changes what they can do: " + strings.Join(changed, ", ")
	}
	if len(gone) > 0 {
		said += "; cannot come in anymore: " + strings.Join(gone, ", ")
	}
	return out, said, nil
}

// isStale is for the keys of who has no password here: they are good while the
// company goes on saying that they are of it. Who left cannot sign in there, and
// their keys end by themselves.
func (h *Home) isStale(ctx context.Context, u store.User) (bool, error) {
	if u.Owner || u.HasPassword {
		return false, nil
	}
	all, err := h.Store.Identities(ctx, u.Name)
	return len(all) > 0 && !slices.ContainsFunc(all, func(i store.Identity) bool { return time.Since(i.Seen) < companyKeys }), err
}

// follow makes what somebody can do here be what the groups say today. Who is in
// none of them loses it all, also in their keys.
func (h *Home) follow(ctx context.Context, name string, access []store.Access, settings, how string) error {
	u, err := h.Store.User(ctx, name)
	if err != nil || u.Owner {
		return err
	}
	if was, is := accessText(u.Access), accessText(access); was != is {
		c := store.Change{Action: "user edit", Target: name, Before: was, After: is, Detail: "by the groups of the company"}
		err = h.changing(as(ctx, name), c, func(ctx context.Context) error {
			return h.Store.FollowCompany(ctx, store.User{Name: name, Access: access}, settings)
		})
	}
	if err == nil && len(access) == 0 {
		err = errNoGroup
	}
	return err
}

// offline keeps in the log why, and tells the person only that it is not their
// fault.
func (h *Home) offline(what string, err error) error {
	if h.Log != nil {
		h.Log.Error("the login of the company", "with", what, "error", err)
	}
	return ErrCompany
}

// Disconnect takes the company out of how somebody comes in, who has a password.
func (h *Home) Disconnect(ctx context.Context, user string) error {
	err := h.changing(ctx, store.Change{Action: "company disconnect", Target: user}, func(ctx context.Context) error { return h.Store.Disconnect(ctx, user) })
	if errors.Is(err, store.ErrNotFound) {
		return Invalid(errors.New("you have no password here, so this is how you come in"))
	}
	return err
}

// connect is for who proved here and in the company that they are the same.
func (h *Home) connect(ctx context.Context, user, password, settings string, p company.Person) error {
	if id, err := h.Store.Identity(ctx, p.Provider, p.Subject); err == nil && id.User != user {
		return Invalid(fmt.Errorf("this account of the company is already the one of the user %s here", id.User))
	} else if err != nil && !errors.Is(err, store.ErrNotFound) {
		return err
	}
	id := store.Identity{Provider: p.Provider, Subject: p.Subject, User: user, Groups: p.Groups, Known: newKnown(), Settings: settings}
	err := h.changing(ctx, store.Change{Action: "company connect", Target: user, Detail: oneLine(p.Name) + ", " + p.How}, func(ctx context.Context) error {
		return h.Store.Connect(ctx, id, password)
	})
	if errors.Is(err, store.ErrCompanyChanged) {
		return errTrip
	}
	if errors.Is(err, store.ErrNotFound) {
		return Invalid(errors.New("your password changed meanwhile: begin again"))
	}
	return err
}

// CompanyText is sign_in as an admin edits it.
func CompanyText(c Company) ([]byte, error) {
	if c.empty() {
		return []byte(companyTemplate), nil
	}
	var b bytes.Buffer
	enc := yaml.NewEncoder(&b)
	enc.SetIndent(2)
	err := errors.Join(enc.Encode(c), enc.Close())
	return b.Bytes(), err
}

const companyTemplate = `# How the people of a company sign in here, with the account that they have there.
# Use oidc, ldap, or both. No secret goes here: capiops asks for it after you save.

# oidc:
#   title: My company                  # the button says: Sign in with My company
#   issuer: https://keycloak.example.com/realms/company
#   client: capiops

# ldap:
#   address: ldaps://ldap.example.com
#   account: cn=reader,dc=example,dc=com
#   base: dc=example,dc=com
#   login: uid                         # sAMAccountName in Active Directory

# What each group can do. Without groups, an admin says it for each person.
# groups:
#   - group: infra
#     role: admin
#   - group: support
#     role: operator
#     projects: [shop]
#     tasks: [restart]
`
