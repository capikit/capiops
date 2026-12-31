package app

import (
	"cmp"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/capikit/capiops/internal/core"
	"github.com/capikit/capiops/internal/project"
	"github.com/capikit/capiops/internal/remote"
	"github.com/capikit/capiops/internal/secret"
	"github.com/capikit/capiops/internal/store"
)

// SecretView is all that can be known of a secret. What is secret in it is given
// to nobody, not even to the owner.
type SecretView struct {
	store.Secret
	Refs []string      `json:"refs"` // how a task writes it, without the vault.
	Uses []project.Use `json:"uses"` // where the project needs it, read now
	// Warning is that it expired, or is going to in some days.
	Warning string `json:"warning,omitempty"`
}

// SecretEdit makes a secret or changes one. What is not in it stays as it was.
type SecretEdit struct {
	// Kind is text for a new one that says nothing. With another kind than the one
	// that it has, nothing of before stays.
	Kind secret.Kind `json:"kind,omitempty"`
	// Value is the same as the field value, for the kinds of only one.
	Value *string `json:"value,omitempty"`
	// Fields are by name. An empty one is taken out.
	Fields map[string]string `json:"fields,omitempty"`
	// Generate makes a key or a password, that nobody sees.
	Generate    bool    `json:"generate,omitempty"`
	Description *string `json:"description,omitempty"`
	Expires     *string `json:"expires,omitempty"` // a day, like 2030-01-31. Empty is never
	// Tasks lets the tasks use what is secret in an SSH key.
	Tasks *bool `json:"tasks,omitempty"`
	// New refuses to change one that exists.
	New bool `json:"new,omitempty"`
	// Force puts another private key, or another kind, in the place of a credential
	// that opens hosts. They only know the one of before.
	Force bool `json:"force,omitempty"`
}

// UsedError is for a secret that cannot go, because something needs it.
type UsedError struct {
	Name string
	Uses []project.Use
	// Another is that it would not go, but open nothing anymore.
	Another bool
}

func (e *UsedError) places() string {
	places := []string{}
	for _, u := range e.Uses {
		if p := u.String(); !slices.Contains(places, p) {
			places = append(places, p)
		}
	}
	const most = 10
	if n := len(places); n > most {
		places = append(places[:most], fmt.Sprintf("and %d more", n-most))
	}
	return strings.Join(places, ", ")
}

func (e *UsedError) Error() string {
	where := e.places()
	if e.Another {
		return fmt.Sprintf("%s opens hosts, that only know the key of now, and capiops would be locked out of all of them at once: %s. The safe way: make another one with another name, put it on the hosts, change `access` to it, and then delete this one", e.Name, where)
	}
	return fmt.Sprintf("the secret %s is used, and what uses it would stop working: %s", e.Name, where)
}

// uses are all the places that need a secret, by its name.
func (a *App) uses(ctx context.Context) (map[string][]project.Use, error) {
	out := map[string][]project.Use{}
	for _, u := range (&project.Project{Dir: a.Dir}).SecretUses() {
		out[u.Secret] = append(out[u.Secret], u)
	}
	schedules, err := a.Store.Schedules(ctx)
	if err != nil {
		return nil, err
	}
	for _, s := range schedules {
		for _, v := range s.Vars {
			for _, name := range project.SecretsIn(v) {
				out[name] = append(out[name], project.Use{Secret: name, Kind: "schedule", Name: s.Name, As: project.AsValue})
			}
		}
	}
	return out, nil
}

func viewOf(s store.Secret, uses []project.Use) SecretView {
	return SecretView{Secret: s, Refs: append([]string{}, s.About().Refs()...), Uses: append([]project.Use{}, uses...), Warning: secret.Ends(s.Expires, time.Now())}
}

// Secrets works with the vault closed.
func (a *App) Secrets(ctx context.Context) ([]SecretView, error) {
	all, err := a.Store.Secrets(ctx)
	if err != nil {
		return nil, err
	}
	uses, err := a.uses(ctx)
	out := make([]SecretView, 0, len(all))
	for _, s := range all {
		out = append(out, viewOf(s, uses[s.Name]))
	}
	return out, err
}

func (a *App) Secret(ctx context.Context, name string) (*SecretView, error) {
	s, _, err := a.Store.Secret(ctx, name)
	if err != nil {
		return nil, fmt.Errorf("the secret %q: %w", name, err)
	}
	uses, err := a.uses(ctx)
	v := viewOf(*s, uses[name])
	return &v, err
}

var errAgentKey = denied("an AI agent does not send a private key: it would stay in the conversation, and with who runs the model. Ask capiops to generate one, or a person saves it with `cops vault set NAME --kind ssh_key`")

// SaveSecret makes or changes a secret, for somebody that looks after the vault.
func (a *App) SaveSecret(ctx context.Context, by Caller, name string, e SecretEdit) (*SecretView, error) {
	if err := project.CheckVar(name); err != nil {
		return nil, Invalid(err)
	}
	given := maps.Clone(e.Fields)
	if given == nil {
		given = map[string]string{}
	}
	if e.Value != nil {
		if _, both := given[secret.Value]; both {
			return nil, Invalid(errors.New("give the value only once"))
		}
		given[secret.Value] = *e.Value
	}
	agent := askerOf(ctx).Agent
	if agent {
		for f, v := range given {
			if f == secret.PrivateKey || secret.IsPrivateKey(v) {
				return nil, errAgentKey
			}
		}
	}
	was, sealed, err := a.Store.Secret(ctx, name)
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		return nil, err
	}
	if was != nil && e.New {
		return nil, Invalid(fmt.Errorf("the vault already has a secret called %s: choose another name", name))
	}
	next := store.Secret{Name: name, Kind: e.Kind}
	all := map[string]string{}
	if next.Kind == "" {
		next.Kind = secret.Text
		if was != nil {
			next.Kind = was.Kind
		}
	}
	info := secret.InfoOf(next.Kind)
	if info == nil {
		return nil, Invalid(fmt.Errorf("unknown kind %q: use %s", next.Kind, strings.Join(secret.Names(), ", ")))
	}
	if was != nil {
		next.Description, next.Expires = was.Description, was.Expires
		// With another value, nothing of a text stays, and it does not have to open.
		if another := e.Value != nil || e.Generate || given[secret.Value] != ""; was.Kind == next.Kind && (was.Kind != secret.Text || !another) {
			next.Tasks = was.Tasks
			_, hidden, now, err := a.Vault.Reveal(ctx, name)
			if err != nil {
				return nil, err
			}
			sealed = now
			maps.Copy(all, hidden)
			for f, v := range was.Fields {
				if known := info.Field(f); known == nil || !known.Made {
					all[f] = v
				}
			}
		}
	}
	if e.Generate {
		if info.Generates == "" {
			return nil, Invalid(fmt.Errorf("a %s cannot be generated", next.Kind))
		}
		if given[info.Generates] != "" {
			return nil, Invalid(fmt.Errorf("give the %s or generate it, but not both", info.Generates))
		}
		if next.Kind == secret.SSHKey {
			if given[secret.Password] != "" {
				return nil, Invalid(errors.New("a key that capiops generates has no password: the vault encrypts it, and nobody else has it"))
			}
			if given[secret.PrivateKey], err = secret.NewKey(); err != nil {
				return nil, err
			}
		} else {
			given[info.Generates] = secret.NewPassword()
		}
	}
	if next.Kind == secret.SSHKey && given[secret.PrivateKey] != "" {
		delete(all, secret.Password) // it was of the one before
	}
	for f, v := range given {
		if v == "" {
			delete(all, f)
		} else {
			all[f] = v
		}
		if info.Field(f) == nil && !info.Free {
			all[f] = v // for the check to say which ones there are
		}
	}
	content, err := secret.Check(next.Kind, all)
	if err != nil {
		return nil, Invalid(err)
	}
	next.Fields = content.Public
	same := was != nil && was.Kind == next.Kind && was.Fields[secret.Fingerprint] == next.Fields[secret.Fingerprint]
	if !same {
		next.Tasks = false // that was for another key
	}
	forced := ""
	if was != nil && !same && was.About().ForAccess() == nil {
		uses, err := a.uses(ctx)
		if err != nil {
			return nil, err
		}
		opens := slices.DeleteFunc(uses[name], func(u project.Use) bool { return u.As != project.AsAccess })
		if len(opens) > 0 {
			used := &UsedError{Name: name, Uses: opens, Another: true}
			if !e.Force || agent { // a person sees where before
				return nil, used
			}
			forced = ", even with it in use: " + used.places()
		}
	}
	if err := describe(&next, e, content.Expires); err != nil {
		return nil, Invalid(err)
	}
	if e.Tasks != nil {
		if next.Kind != secret.SSHKey {
			return nil, Invalid(errors.New("only an ssh_key is closed to the tasks: they can already use the others"))
		}
		// Who looks after the vault never sees a value, and with this and a task they
		// could. Of a key that they bring now, they know it already.
		brings := !e.Generate && given[secret.PrivateKey] != ""
		if *e.Tasks && !next.Tasks && (agent || !by.Role.Includes(Admin) && !brings) {
			return nil, denied("only an admin, and not an AI agent, lets the tasks use a private key that they did not bring themselves")
		}
		next.Tasks = *e.Tasks
	}
	next.UpdatedBy = store.Change{By: askerOf(ctx).Name, Agent: agent}.Who()
	if was == nil {
		sealed = nil
	}
	if err := a.Vault.Save(ctx, next, content.Secret, sealed); err != nil {
		return nil, err
	}
	c := store.Change{Action: "vault set", Target: name, Detail: "new, " + string(next.Kind)}
	if was != nil {
		c.Detail = "changed: " + cmp.Or(changedIn(*was, next, given, e.Generate), "nothing") + forced
	}
	lost := a.changed(ctx, c)
	if had := was != nil && was.Tasks; had != next.Tasks {
		c := store.Change{Action: "vault allow", Target: name, Before: forTasks(had), After: forTasks(next.Tasks)}
		lost = errors.Join(lost, a.changed(ctx, c))
	}
	if lost != nil {
		return nil, ErrUnrecorded
	}
	return a.Secret(ctx, name)
}

func forTasks(yes bool) string {
	if yes {
		return "the tasks can use the private key"
	}
	return "the tasks cannot use the private key"
}

// changedIn says what somebody gave, by name and never by value: a list of what
// is really different would tell if a guess is right.
func changedIn(was, now store.Secret, given map[string]string, generated bool) string {
	var out []string
	if was.Kind != now.Kind {
		out = append(out, "the kind, from "+string(was.Kind)+" to "+string(now.Kind))
	}
	for _, f := range slices.Sorted(maps.Keys(given)) {
		switch {
		case given[f] == "":
			f += " (taken out)"
		case generated && f == secret.InfoOf(now.Kind).Generates:
			f += " (generated)"
		}
		out = append(out, f)
	}
	if was.Description != now.Description {
		out = append(out, "description")
	}
	if (was.Expires == nil) != (now.Expires == nil) || was.Expires != nil && !was.Expires.Equal(*now.Expires) {
		out = append(out, "expires")
	}
	return strings.Join(out, ", ")
}

const maxDescription = 300

// describe puts in a secret what is said about it. of is until when it is good,
// when it is written in itself.
func describe(s *store.Secret, e SecretEdit, of *time.Time) error {
	if e.Description != nil {
		s.Description = strings.TrimSpace(*e.Description)
		if len([]rune(s.Description)) > maxDescription || strings.ContainsFunc(s.Description, func(r rune) bool { return !unicode.IsPrint(r) }) {
			return fmt.Errorf("the description has to be one line, of up to %d characters", maxDescription)
		}
		if secret.IsPrivateKey(s.Description) {
			return errors.New("the description is not secret, and this has a private key")
		}
	}
	if of != nil {
		if e.Expires != nil {
			return errors.New("the certificate already says when it expires")
		}
		at := of.UTC()
		s.Expires = &at
		return nil
	}
	if s.Kind == secret.Certificate || e.Expires == nil {
		return nil
	}
	if *e.Expires == "" {
		s.Expires = nil
		return nil
	}
	day, err := time.ParseInLocation(time.DateOnly, *e.Expires, time.Local)
	if err != nil {
		return fmt.Errorf("%q is not a day: write it like 2030-01-31", *e.Expires)
	}
	end := day.AddDate(0, 0, 1).Add(-time.Second) // all of that day is good
	if end.Before(time.Now()) {
		return fmt.Errorf("%s is already in the past", *e.Expires)
	}
	s.Expires = &end
	return nil
}

// SetSecret keeps a text, new or in the place of another.
func (a *App) SetSecret(ctx context.Context, name, value string) error {
	_, err := a.SaveSecret(ctx, Owner.In(a.Name), name, SecretEdit{Kind: secret.Text, Value: &value})
	return err
}

// DeleteSecret refuses one that is used, unless it is even so.
func (a *App) DeleteSecret(ctx context.Context, name string, even bool) error {
	uses, err := a.uses(ctx)
	if err != nil {
		return err
	}
	if _, _, err := a.Store.Secret(ctx, name); err != nil {
		return fmt.Errorf("the secret %q: %w", name, err)
	}
	c := store.Change{Action: "vault delete", Target: name}
	if used := uses[name]; len(used) > 0 {
		// An agent would lock capiops out of the hosts, as when it replaces the key.
		opens := slices.ContainsFunc(used, func(u project.Use) bool { return u.As == project.AsAccess })
		if !even || opens && askerOf(ctx).Agent {
			return &UsedError{Name: name, Uses: used}
		}
		c.Detail = (&UsedError{Name: name, Uses: used}).Error()
	}
	if err := a.Store.DeleteSecret(ctx, name); err != nil {
		return err
	}
	return a.changed(ctx, c)
}

// opened are the secrets that a run used, by name.
type opened struct {
	mu    sync.Mutex
	names map[string]bool
}

func (o *opened) add(name string) {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.names == nil {
		o.names = map[string]bool{}
	}
	o.names[name] = true
}

func (o *opened) all() []string {
	o.mu.Lock()
	defer o.mu.Unlock()
	return append([]string{}, slices.Sorted(maps.Keys(o.names))...)
}

// secret opens what a task or a host asks for, and notes it in used.
func (a *App) secret(ctx context.Context, used *opened) project.Secrets {
	return func(ref string) (string, error) {
		v, err := a.Vault.Get(ctx, ref)
		if err == nil {
			name, _ := secret.Split(ref)
			used.add(name)
		}
		return v, err
	}
}

// shown says whether what a reference gives is not secret.
func (a *App) shown(ctx context.Context) func(string) bool {
	return func(ref string) bool {
		name, field := secret.Split(ref)
		s, _, err := a.Store.Secret(ctx, name)
		return err == nil && field != "" && s.Fields[field] != "" && !s.About().Hides(field)
	}
}

// revision is another each time that a secret is written, and says nothing of
// what is inside, because each time that it is sealed it is different.
func revision(sealed []byte) string { return fmt.Sprintf("%x", sha256.Sum256(sealed)) }

// revise gives the one of what a reference names, or nothing if it is not there.
func (a *App) revise(ctx context.Context) func(ref string) string {
	return func(ref string) string {
		name, _ := secret.Split(ref)
		_, sealed, err := a.Store.Secret(ctx, name)
		if err != nil {
			return ""
		}
		return revision(sealed)
	}
}

// credential opens what a host names in `access`.
func (a *App) credential(ctx context.Context, used *opened) core.Credentials {
	return func(name string) (out core.Credential, err error) {
		if _, _, err := a.Store.Secret(ctx, name); errors.Is(err, store.ErrNotFound) {
			return out, project.NoCredentialError(name)
		}
		s, hidden, sealed, err := a.Vault.Reveal(ctx, name)
		if err != nil {
			return out, err
		}
		if err := s.About().ForAccess(); err != nil {
			return out, err
		}
		out.User = s.Fields[secret.User]
		if err := project.CheckAddress("x", out.User); err != nil {
			return out, fmt.Errorf("the credential %q: %w", name, err)
		}
		if s.Kind == secret.SSHKey {
			key, err := secret.OpenKey(hidden[secret.PrivateKey], hidden[secret.Password])
			if err != nil {
				return out, fmt.Errorf("the credential %q: %w", name, err)
			}
			out.Key = &key
		} else {
			out.Password = hidden[secret.Password]
		}
		out.Hide = slices.Collect(maps.Values(hidden))
		out.Revision = revision(sealed)
		used.add(name)
		return out, nil
	}
}

// forAccess says whether a name can be in the `access` of a host.
func (a *App) forAccess(ctx context.Context, name string) error {
	s, _, err := a.Store.Secret(ctx, name)
	if errors.Is(err, store.ErrNotFound) {
		return Invalid(project.NoCredentialError(name))
	}
	if err != nil {
		return err
	}
	if err := s.About().ForAccess(); err != nil {
		return Invalid(err)
	}
	return nil
}

// Try is a credential to be tried in an address, that does not have to be of a
// host yet.
type Try struct {
	Address string `json:"address"`
	Port    int    `json:"port,omitempty"`
	User    string `json:"user,omitempty"` // instead of the one of the credential
	Access  string `json:"access"`
	// Trust is the fingerprint that the person confirmed, for a server that is not
	// known yet. It is not kept.
	Trust string `json:"trust,omitempty"`
}

// Tried is how it went.
type Tried struct {
	OK      bool   `json:"ok"`
	Message string `json:"message,omitempty"` // why not
}

// TryAccess gets in a server and out. Only an admin does it: who looks after the
// vault could send the password of a login to a server of theirs. The identity of the server is checked
// before: a password would go to whoever answers there.
func (a *App) TryAccess(ctx context.Context, t Try) (*Tried, error) {
	if err := project.CheckAddress(t.Address, t.User); err != nil {
		return nil, Invalid(err)
	}
	if err := a.forAccess(ctx, t.Access); err != nil {
		return nil, err
	}
	n := NewHost{Name: t.Address, Address: t.Address, User: t.User, Port: t.Port, Trust: t.Trust}
	id, err := a.Identity(ctx, n)
	if err != nil {
		return nil, err
	}
	o, err := a.sshOptions()
	if err != nil {
		return nil, err
	}
	if !id.Known {
		if err := id.Err(); err != nil {
			return nil, Invalid(err)
		}
		if t.Trust == "" {
			return nil, Invalid(fmt.Errorf("nobody confirmed the identity of this server yet. It shows %s: check it, and send it in trust", id.Fingerprint))
		}
		dir, err := os.MkdirTemp("", "capiops-try-")
		if err != nil {
			return nil, err
		}
		defer os.RemoveAll(dir)
		if err := os.Mkdir(filepath.Join(dir, "x"), 0o700); err != nil {
			return nil, err
		}
		o.KnownHosts = filepath.Join(dir, "x", "known_hosts")
		if err := remote.Trust(id, o, t.Trust); err != nil {
			return nil, Invalid(err)
		}
	}
	h := n.host()
	h.Credential = project.Credential(t.Access)
	used := &opened{}
	if o, err = core.Access(h, o, a.secret(ctx, used), a.credential(ctx, used)); err != nil {
		return nil, Invalid(err)
	}
	// Written before: from here on, that server knows who tried.
	if err := a.changed(ctx, store.Change{Action: "vault try", Target: t.Access, Detail: "on " + id.Address()}); err != nil {
		return nil, errors.New("the credential was not tried, because that could not be written in the audit: who runs capiops can see why in its log")
	}
	complain(a.Store.UseSecrets(ctx, used.all()))
	if err := remote.Try(ctx, h, o); err != nil {
		return &Tried{Message: err.Error()}, nil
	}
	return &Tried{OK: true}, nil
}
