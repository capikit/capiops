// Package project reads a project folder: the inventory, the tasks and the
// modules, all in YAML.
package project

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"

	"github.com/capikit/capiops/internal/data"
	"github.com/capikit/capiops/internal/files"
	"go.yaml.in/yaml/v3"
)

const HostsFile = "hosts.yaml"

type Vars map[string]string

// UnmarshalYAML keeps each variable as text, because it also becomes an
// environment variable of the scripts. A list or a group is kept as JSON.
func (v *Vars) UnmarshalYAML(n *yaml.Node) error {
	if n.Kind != yaml.MappingNode {
		return fmt.Errorf("line %d: variables are a list of name: value", n.Line)
	}
	out := Vars{}
	for i := 0; i < len(n.Content); i += 2 {
		k, val := n.Content[i], n.Content[i+1]
		if err := CheckName(k.Value); err != nil {
			return fmt.Errorf("line %d: %w", k.Line, err)
		}
		if val.Kind == yaml.AliasNode {
			val = val.Alias
		}
		if val.Kind != yaml.ScalarNode {
			v, err := tree(val, asIs)
			if err != nil {
				return err
			}
			out[k.Value] = data.Text(v)
			continue
		}
		if val.Tag != "!!null" {
			out[k.Value] = val.Value
		} else {
			out[k.Value] = ""
		}
	}
	*v = out
	return nil
}

var varName = regexp.MustCompile(`^[a-z_][a-z0-9_]*$`)

// CheckVar keeps variables in lower case, so none can replace PATH or HOME.
func CheckVar(name string) error {
	if !varName.MatchString(name) {
		return fmt.Errorf("variable name %q: use only lowercase letters, numbers and _", name)
	}
	return nil
}

// Access is how to enter a server. The passwords are names of the vault, never
// the passwords themselves.
type Access struct {
	// Credential is a secret with all that it takes, instead of the key and the
	// passwords one by one.
	Credential   Credential `yaml:"access" help:"The credential of the vault to get in with: an ssh_key or a login, by its name." json:"access,omitempty"`
	User         string     `yaml:"user" help:"SSH user." json:"user,omitempty"`
	Port         int        `yaml:"port" help:"SSH port, if it is not 22." json:"port,omitempty"`
	Key          string     `yaml:"key" help:"SSH key file, relative to the project or with ~/." json:"key,omitempty"`
	Password     SecretRef  `yaml:"password" help:"SSH password, always from the vault." json:"-"`
	KeyPassword  SecretRef  `yaml:"key_password" help:"Password of the SSH key, always from the vault." json:"-"`
	SudoPassword SecretRef  `yaml:"sudo_password" help:"Sudo password, always from the vault." json:"-"`
}

// or fills what a has not set with what b says. A credential and the key with its
// passwords are two ways to get in, and the nearest one is the one: they never
// mix.
func (a Access) or(b Access) Access {
	if a.Credential != "" {
		b.Key, b.Password, b.KeyPassword = "", "", ""
	} else if a.byHand() {
		b.Credential = ""
	}
	return Access{
		Credential: cmp.Or(a.Credential, b.Credential),
		User:       cmp.Or(a.User, b.User), Port: cmp.Or(a.Port, b.Port), Key: cmp.Or(a.Key, b.Key),
		Password:     cmp.Or(a.Password, b.Password),
		KeyPassword:  cmp.Or(a.KeyPassword, b.KeyPassword),
		SudoPassword: cmp.Or(a.SudoPassword, b.SudoPassword),
	}
}

func (a Access) byHand() bool { return a.Key != "" || a.Password != "" || a.KeyPassword != "" }

// check refuses two ways to get in, together. where is a word to find the place.
func (a Access) check(file, where string) error {
	if a.Credential != "" && a.byHand() {
		return fmt.Errorf("%s: %q has `access` together with `key`, `password` or `key_password`: leave only `access`, which has all of that in the vault, or take it out", file, where)
	}
	return nil
}

// Credential is the name of a secret, as it is.
type Credential string

func (c *Credential) UnmarshalYAML(n *yaml.Node) error {
	if n.Kind != yaml.ScalarNode || !varName.MatchString(n.Value) {
		return fmt.Errorf("line %d: `access` takes only the name of a credential of the vault, as in access: production", n.Line)
	}
	*c = Credential(n.Value)
	return nil
}

// SecretRef is written ${{ vault.name }}, or with a field, and holds what goes
// after the vault.
type SecretRef string

var secretRef = regexp.MustCompile(`^\$\{\{\s*vault\.([a-z_][a-z0-9_]*(?:\.[a-z_][a-z0-9_]*)?)\s*\}\}$`)

func (s *SecretRef) UnmarshalYAML(n *yaml.Node) error {
	m := secretRef.FindStringSubmatch(n.Value)
	if m == nil {
		return fmt.Errorf("line %d: do not write the password here: save it with `cops vault set NAME` and use ${{ vault.NAME }}", n.Line)
	}
	*s = SecretRef(m[1])
	return nil
}

type Host struct {
	Name    string `yaml:"-" json:"name"`
	Address string `yaml:"address" help:"IP or domain. Without it, the name is used." json:"address"`
	Access  `yaml:",inline"`
	Groups  []string `yaml:"groups" ref:"group" help:"Groups that it belongs to." json:"groups"`
	Vars    Vars     `yaml:"vars" help:"Variables of this host only." json:"vars,omitempty"`

	File string `yaml:"-" json:"file,omitempty"` // where it is written

	// Here is that it is no host, but the computer where capiops is running.
	Here bool `yaml:"-" json:"-"`
}

// Here is the name of this computer in `hosts:`. A host or a group of the project
// with the same name wins, and `all` never has it.
const Here = "here"

// IsHere says whether a target is this computer.
func (p *Project) IsHere(target string) bool {
	_, group := p.Groups[target]
	return target == Here && p.Hosts[target] == nil && !group
}

type Group struct {
	Access `yaml:",inline"`
	Vars   Vars `yaml:"vars" help:"Variables of the hosts in the group."`
}

type Project struct {
	Dir    string
	Vars   Vars
	Hosts  map[string]*Host
	Groups map[string]Group

	// Confined is for who runs the tasks and does not write them: a value of
	// theirs cannot take a file of this computer that is not of the project.
	Confined bool

	// Blind is for a --check that runs none of the programs of the project, not
	// even the ones that say that they only look.
	Blind bool

	once  sync.Once
	tasks []TaskRef // read by Tasks

	dirs struct { // read by moduleDirs
		once sync.Once
		all  []string
	}

	sources sources
	used    used
	origins struct { // read by Installed
		once sync.Once
		all  map[string]Installed
		err  error
	}
}

var hostName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)

// ErrNoProject means that there is no project in a folder nor above it.
var ErrNoProject = errors.New("there is no project here")

// Find looks for the project in dir and in the folders above it. One without
// servers yet is known by the folder of the program.
func Find(dir string) (string, error) {
	dir, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	// Nothing in the private folder is a project, not even a copy of its files.
	sep := string(filepath.Separator)
	if outside, _, ok := strings.Cut(dir+sep, sep+files.Private+sep); ok {
		dir = cmp.Or(outside, sep)
	}
	for d := dir; ; d = filepath.Dir(d) {
		for _, mark := range []string{HostsFile, files.Private + "/" + files.Database} {
			if exists(filepath.Join(d, mark)) {
				return d, nil
			}
		}
		if d == filepath.Dir(d) {
			return "", ErrNoProject
		}
	}
}

func Load(dir string) (*Project, error) {
	all, err := hostSources(dir)
	if err != nil {
		return nil, err
	}
	return parse(dir, all)
}

type hostsDoc struct {
	Defaults Access           `yaml:"defaults" help:"Used by every host that does not say otherwise."`
	Vars     Vars             `yaml:"vars" help:"Variables of every host."`
	Hosts    map[string]*Host `yaml:"hosts" help:"The hosts. A name on its own uses what is in ~/.ssh/config."`
	Groups   map[string]Group `yaml:"groups" help:"Options and variables for a whole group."`
}

// moreHostsDoc is the other files.
type moreHostsDoc struct {
	Hosts map[string]*Host `yaml:"hosts" help:"More hosts, as in hosts.yaml. The defaults, vars and groups are only there."`
}

func parse(dir string, all []hostsText) (*Project, error) {
	raw, err := readHosts(all)
	if err != nil {
		return nil, err
	}
	p := &Project{Dir: dir, Vars: raw.Vars, Hosts: raw.Hosts, Groups: raw.Groups}
	if p.Hosts == nil {
		p.Hosts = map[string]*Host{}
	}
	if p.Groups == nil {
		p.Groups = map[string]Group{}
	}
	if err := raw.Defaults.check(HostsFile, "defaults"); err != nil {
		return nil, err
	}
	for _, name := range slices.Sorted(maps.Keys(p.Groups)) {
		if err := p.Groups[name].check(HostsFile, name); err != nil {
			return nil, err
		}
	}
	for name, h := range p.Hosts {
		if err := h.check(h.File, name); err != nil {
			return nil, err
		}
		if name == "all" || !hostName.MatchString(name) {
			return nil, fmt.Errorf("%s: %q is not a valid host name", h.File, name)
		}
		h.Name = name
		if h.Groups == nil {
			h.Groups = []string{}
		}
		if h.Address == "" {
			h.Address = name
		}
		if strings.HasPrefix(h.Address, "-") {
			return nil, fmt.Errorf("%s: invalid address in %s", h.File, name)
		}
		for _, g := range h.Groups {
			if _, ok := p.Groups[g]; !ok {
				p.Groups[g] = Group{}
			}
		}
	}
	for _, h := range p.Hosts {
		// The same order as the variables: the last group wins.
		if d := hostDirOf(dir, h.File); d != "" { // its key is next to it
			h.Key = keyIn(filepath.Dir(d), h.Key)
		}
		for _, g := range slices.Backward(h.Groups) {
			h.Access = h.or(p.Groups[g].Access)
		}
		h.Access = h.or(raw.Defaults)
		h.Key = keyIn(dir, h.Key) // of the project, wherever the command runs
		if strings.HasPrefix(h.User, "-") {
			return nil, fmt.Errorf("%s: invalid user in %s", h.File, h.Name)
		}
	}
	for g := range p.Groups {
		if h, clash := p.Hosts[g]; clash || g == "all" {
			file := HostsFile
			if clash {
				file = h.File
			}
			return nil, fmt.Errorf("%s: %q is the name of both a group and a host", file, g)
		}
	}
	return p, nil
}

func keyIn(dir, key string) string {
	if key == "" || filepath.IsAbs(key) || strings.HasPrefix(key, "~/") {
		return key
	}
	return filepath.Join(dir, key)
}

// CheckTargets refuses an empty name, which a program gives by mistake.
func CheckTargets(targets []string) error {
	for _, t := range targets {
		if strings.TrimSpace(t) == "" {
			return fmt.Errorf("there is an empty name (%q) in the list of hosts: give hosts, groups or all", t)
		}
	}
	return nil
}

// Select turns names of servers and groups, or "all", into servers, in the order
// that they were said. The ones of a group go by their name. With web+production,
// they are only the ones that are in both.
func (p *Project) Select(targets []string) ([]*Host, error) {
	if err := CheckTargets(targets); err != nil {
		return nil, err
	}
	if len(p.Hosts) == 0 && !slices.ContainsFunc(targets, p.IsHere) {
		return nil, fmt.Errorf("this project has no hosts yet: add them to %s", HostsFile)
	}
	picked, place := map[string]*Host{}, map[string]int{}
	pick := func(i int, h *Host) {
		if picked[h.Name] == nil {
			picked[h.Name], place[h.Name] = h, i
		}
	}
	for i, t := range targets {
		if h, ok := p.Hosts[t]; ok {
			pick(i, h)
			continue
		}
		if p.IsHere(t) {
			pick(i, &Host{Name: Here, Address: "localhost", Here: true})
			continue
		}
		parts, err := p.parts(t)
		if err != nil {
			return nil, err
		}
		for _, h := range p.Hosts {
			if !slices.ContainsFunc(parts, func(name string) bool { return !h.is(name) }) {
				pick(i, h)
			}
		}
	}
	if len(picked) == 0 {
		return nil, fmt.Errorf("no hosts in %s", strings.Join(targets, ", "))
	}
	out := make([]*Host, 0, len(picked))
	for _, h := range picked {
		out = append(out, h)
	}
	slices.SortFunc(out, func(a, b *Host) int {
		return cmp.Or(cmp.Compare(place[a.Name], place[b.Name]), cmp.Compare(a.Name, b.Name))
	})
	return out, nil
}

// parts are the names of a target like web+production, all of them known. A
// group that already has a + in its name is still that group.
func (p *Project) parts(target string) ([]string, error) {
	parts := strings.Split(target, "+")
	if _, ok := p.Groups[target]; ok {
		parts = []string{target}
	}
	for i, name := range parts {
		parts[i] = strings.TrimSpace(name)
		if parts[i] == "" {
			return nil, fmt.Errorf("%q needs a name on each side of the +, as in web+production", target)
		}
		_, group := p.Groups[parts[i]]
		if !group && p.Hosts[parts[i]] == nil && parts[i] != "all" {
			return nil, fmt.Errorf("unknown host or group %q", parts[i])
		}
	}
	return parts, nil
}

// is says whether this host is the one of a name, or in the group of it.
func (h *Host) is(name string) bool {
	return name == "all" || h.Name == name || slices.Contains(h.Groups, name)
}

// VarsFor joins the variables of a server. The most specific one wins:
// project, groups in the order written, server, then each extra.
func (p *Project) VarsFor(h *Host, extra ...Vars) Vars {
	out := Vars{}
	add := func(v Vars) {
		for k, x := range v {
			out[k] = x
		}
	}
	add(p.Vars)
	for _, g := range h.Groups {
		add(p.Groups[g].Vars)
	}
	add(h.Vars)
	for _, v := range extra {
		add(v)
	}
	add(about(h.Name, h.Address, h.Groups))
	return out
}

func decode(name string, b []byte, into any) error {
	dec := yaml.NewDecoder(bytes.NewReader(b))
	dec.KnownFields(true) // a typo is an error, not a silent no-op
	if err := dec.Decode(into); err != nil && !errors.Is(err, io.EOF) {
		return fmt.Errorf("%s: %w", name, plain(err))
	}
	return nil
}

func names(dir string, take func(fs.DirEntry) string) []string {
	entries, _ := os.ReadDir(dir)
	var out []string
	for _, e := range entries {
		if n := take(e); n != "" {
			out = append(out, n)
		}
	}
	return out
}
