// Package secret says what the vault can keep: the kinds, the fields of each
// one, and what makes one good. It knows nothing about files, hosts or databases.
package secret

import (
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"
)

// Kind is what a secret is.
type Kind string

const (
	Text        Kind = "text"
	Token       Kind = "token"
	Login       Kind = "login"
	SSHKey      Kind = "ssh_key"
	Certificate Kind = "certificate"
	Fields      Kind = "fields"
)

// The names of the fields that the program itself looks for.
const (
	Value       = "value"
	User        = "user"
	Password    = "password"
	PrivateKey  = "private_key"
	PublicKey   = "public_key"
	Fingerprint = "fingerprint"
	Chain       = "chain"
)

// Field is one of a kind, so that a form can be made from it.
type Field struct {
	Name string `json:"name"`
	Help string `json:"help"`
	// Secret is one that never comes back. The others can be shown.
	Secret   bool `json:"secret"`
	Required bool `json:"required,omitempty"`
	Made     bool `json:"made,omitempty"`  // by capiops, from the others: nobody gives it
	Lines    bool `json:"lines,omitempty"` // it has several lines, as a file
}

// Info is what there is to know about a kind.
type Info struct {
	Kind   Kind    `json:"kind"`
	Help   string  `json:"help"`
	Fields []Field `json:"fields"`
	// Free is that the fields have the names that the person gives, all secret.
	Free bool `json:"free,omitempty"`
	// Generates is the field that capiops can make, so that nobody sees it.
	Generates string `json:"generates,omitempty"`
	// Access is that a host can be entered with it.
	Access bool `json:"access,omitempty"`
}

// Kinds are all of them, in the order of a list.
var Kinds = []Info{
	{Kind: Text, Help: "One secret text, like the password of a database. It can be a whole file.", Generates: Value,
		Fields: []Field{{Name: Value, Help: "The text.", Secret: true, Required: true, Lines: true}}},
	{Kind: Token, Help: "The key of an API.", Generates: Value,
		Fields: []Field{{Name: Value, Help: "The token.", Secret: true, Required: true}}},
	{Kind: Login, Help: "A user and a password.", Generates: Password, Access: true,
		Fields: []Field{{Name: User, Help: "The name of the user.", Required: true}, {Name: Password, Help: "The password.", Secret: true, Required: true}}},
	{Kind: SSHKey, Help: "A private SSH key, to get in the hosts.", Generates: PrivateKey, Access: true,
		Fields: []Field{
			{Name: User, Help: "Who gets in with it, for the hosts that do not say a user."},
			{Name: PrivateKey, Help: "The whole file of the private key.", Secret: true, Required: true, Lines: true},
			{Name: Password, Help: "The password of the key, if it has one.", Secret: true},
			{Name: PublicKey, Help: "The line for the authorized_keys of the hosts.", Made: true},
			{Name: Fingerprint, Help: "The fingerprint of the key.", Made: true},
		}},
	{Kind: Certificate, Help: "A certificate for HTTPS, with its key.",
		Fields: []Field{
			{Name: string(Certificate), Help: "The certificate, in PEM.", Required: true, Lines: true},
			{Name: PrivateKey, Help: "The private key of the certificate, in PEM and without a password.", Secret: true, Required: true, Lines: true},
			{Name: Chain, Help: "The certificates between this one and the authority, in PEM.", Lines: true},
		}},
	{Kind: Fields, Help: "Several secrets together, with the names that you choose.", Free: true, Fields: []Field{}},
}

// InfoOf is the one of a kind, or nil.
func InfoOf(k Kind) *Info {
	for i := range Kinds {
		if Kinds[i].Kind == k {
			return &Kinds[i]
		}
	}
	return nil
}

// Names are the ones of the kinds.
func Names() (out []string) {
	for _, k := range Kinds {
		out = append(out, string(k.Kind))
	}
	return out
}

// Field is one of the kind, or nil.
func (i *Info) Field(name string) *Field {
	for n := range i.Fields {
		if i.Fields[n].Name == name {
			return &i.Fields[n]
		}
	}
	return nil
}

// About is what can be known of one, by anybody who can see the list.
type About struct {
	Name   string
	Kind   Kind
	Public map[string]string // the fields that are not secret
	Has    []string          // the names of the secret ones
	Tasks  bool              // whoever saved this SSH key lets the tasks use it
}

// Split divides what goes after `vault.`: the name and, for some kinds, a field.
func Split(ref string) (name, field string) {
	name, field, _ = strings.Cut(ref, ".")
	return name, field
}

// Refs are the ways to write it in a task, in the order of the kind.
func (a About) Refs() (out []string) {
	for _, f := range a.fields() {
		if f == Value && a.Kind != Fields {
			out = append(out, a.Name)
		} else if a.lets(f) {
			out = append(out, a.Name+"."+f)
		}
	}
	return out
}

// fields are the ones that it has.
func (a About) fields() (out []string) {
	info := InfoOf(a.Kind)
	if info == nil || info.Free {
		return slices.Sorted(slices.Values(a.Has))
	}
	for _, f := range info.Fields {
		if slices.Contains(a.Has, f.Name) || a.Public[f.Name] != "" {
			out = append(out, f.Name)
		}
	}
	return out
}

func (a About) lets(field string) bool {
	return a.Kind != SSHKey || a.Tasks || field != PrivateKey && field != Password
}

// Hides says whether a field is secret.
func (a About) Hides(field string) bool { return slices.Contains(a.Has, field) }

// Refer finds the field that a task asked for, which can be none.
func (a About) Refer(field string) (string, error) {
	all := a.fields()
	if field == "" && slices.Contains(all, Value) && a.Kind != Fields {
		return Value, nil
	}
	refs := make([]string, 0, len(all))
	for _, r := range a.Refs() {
		refs = append(refs, "${{ vault."+r+" }}")
	}
	switch {
	case field == "":
		return "", fmt.Errorf("the secret %q has more than one field, so say which one: %s", a.Name, strings.Join(refs, ", "))
	case !slices.Contains(all, field):
		return "", fmt.Errorf("the secret %q has no field %q. It has: %s", a.Name, field, strings.Join(refs, ", "))
	case !a.lets(field):
		return "", fmt.Errorf("%s of the secret %q is not for tasks: this key only gets in the hosts, with `access: %s`. Who saves a key can allow it, with --allow-tasks", field, a.Name, a.Name)
	}
	return field, nil
}

// ForAccess says why a host cannot be entered with it, if it cannot.
func (a About) ForAccess() error {
	if info := InfoOf(a.Kind); info == nil || !info.Access {
		return fmt.Errorf("the secret %q is of the kind %s, and `access` needs an ssh_key or a login", a.Name, a.Kind)
	}
	return nil
}

// Content is a secret that is good to keep.
type Content struct {
	Public  map[string]string
	Secret  map[string]string
	Expires *time.Time // when it says it itself, as a certificate
}

// Most is how much one can have, in bytes, and mostFields how many names.
const (
	Most       = 512 << 10
	mostFields = 50
)

var name = regexp.MustCompile(`^[a-z_][a-z0-9_]{0,62}$`)

// CheckField refuses what a reference could not name.
func CheckField(s string) error {
	if !name.MatchString(s) {
		return fmt.Errorf("the name of a field, %q: use only lowercase letters, numbers and _", s)
	}
	return nil
}

// Check looks at everything that one is going to have, and completes it.
func Check(kind Kind, all map[string]string) (Content, error) {
	out := Content{Public: map[string]string{}, Secret: map[string]string{}}
	info := InfoOf(kind)
	if info == nil {
		return out, fmt.Errorf("unknown kind %q: use %s", kind, strings.Join(Names(), ", "))
	}
	size := 0
	for _, f := range slices.Sorted(maps.Keys(all)) {
		v := all[f]
		if size += len(v); size > Most {
			return out, fmt.Errorf("this is too big for the vault, that takes up to %d KB", Most>>10)
		}
		if info.Free {
			if err := CheckField(f); err != nil {
				return out, err
			}
			if v == "" {
				return out, fmt.Errorf("the field %q is empty", f)
			}
			out.Secret[f] = v
			continue
		}
		known := info.Field(f)
		switch {
		case known == nil || known.Made:
			return out, fmt.Errorf("a %s has no field %q to give. It has: %s", kind, f, strings.Join(info.given(), ", "))
		case v == "":
		case known.Secret:
			out.Secret[f] = v
		default:
			out.Public[f] = v
		}
	}
	for _, f := range info.Fields {
		if f.Required && all[f.Name] == "" {
			if f.Name == Value {
				return out, errors.New("the value is empty")
			}
			return out, fmt.Errorf("a %s needs the field %s", kind, f.Name)
		}
	}
	if info.Free && (len(all) == 0 || len(all) > mostFields) {
		return out, fmt.Errorf("give from 1 to %d fields, each with a name", mostFields)
	}
	if err := checkUser(out.Public[User]); err != nil {
		return out, err
	}
	switch kind {
	case SSHKey:
		return out, out.sshKey()
	case Certificate:
		return out, out.certificate()
	}
	return out, nil
}

func (i *Info) given() (out []string) {
	for _, f := range i.Fields {
		if !f.Made {
			out = append(out, f.Name)
		}
	}
	return out
}

// checkUser keeps out what would play with a screen: it is shown in lists.
func checkUser(s string) error {
	if len(s) > 256 || strings.TrimSpace(s) != s || strings.ContainsFunc(s, func(r rune) bool { return !unicode.IsPrint(r) }) {
		return errors.New("the user has to be one short line, without spaces around it")
	}
	return nil
}
