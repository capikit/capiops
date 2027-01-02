// Package config is config.yaml: read by Viper, together with the environment,
// and changed one value at a time without touching the rest of the file.
package config

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/capikit/capiops/internal/files"
	"github.com/spf13/viper"
	"go.yaml.in/yaml/v3"
)

const File = "config.yaml"

const (
	// Agents is the most that an AI agent can do in a server.
	Agents = "agents"
	// Approval are the hosts where nothing runs before another person says yes.
	Approval = "approval"
	// AuditDays is how long a line of the audit stays.
	AuditDays = "audit_days"
	Forks     = "forks"
	// KeepHelper leaves the helper in the hosts for the next execution.
	KeepHelper = "keep_helper"
	KeepRuns   = "keep_runs"
	HostDirs   = "host_dirs"
	ModuleDirs = "module_dirs"
	LintIgnore = "lint_ignore"
	Listen     = "listen"
	LogLevel   = "log_level"
	// RunHere lets a task run on the server of capiops itself.
	RunHere    = "run_here"
	SSHConfig  = "ssh_config"
	SSHSeconds = "ssh_seconds"
	TaskDirs   = "task_dirs"

	VaultMinutes = "vault_minutes"
)

// The rules of `cops lint` about how a task is written. The other mistakes
// have no name, because they would stop an execution.
const (
	RulePipe       = "pipe"
	RuleScript     = "script"
	RuleSecretFile = "secret-file"
	RuleUnused     = "unused"
	RuleWritable   = "writable"
)

var Rules = []string{RulePipe, RuleScript, RuleSecretFile, RuleUnused, RuleWritable}

// Scope is which config.yaml: the one of a project, or the one of all of them.
type Scope string

const (
	Project Scope = "project"
	Home    Scope = "home"
)

type option struct {
	scope      Scope
	name, help string
	value      any
	check      func(string) error
}

// Off is for no agent at all.
const Off = "off"

var levels = []string{"admin", "operator", "viewer", Off}

var options = []option{
	{Home, Agents, "In a server, the most that an AI agent can do through /api/v1/mcp: admin, operator or viewer. It never does more than the person who let it in. With off, none comes in", "admin", agents},
	{Home, AuditDays, "How many days the audit keeps who changed what, from 30 on", 365, auditDays},
	{Project, Forks, "How many hosts at the same time", 50, positive},
	{Project, KeepHelper, "The helper, a program of capiops, stays in a temporary directory of each host, so only the first execution sends it. With false, it is deleted at the end", true, boolean},
	{Project, KeepRuns, "How many executions stay in the history", 200, positive},
	{Project, Approval, "In a server, the hosts and groups that are protected, separated by commas: what runs on them waits until another person, an admin, approves it", []string{}, nil},
	{Project, LintIgnore, "What `cops lint` does not say in this project, separated by commas: " + strings.Join(Rules, ", "), []string{}, rule},
	{Home, Listen, "Where the web interface opens: 127.0.0.1:7070 is only this computer, 0.0.0.0:7070 is also the network", "127.0.0.1:7070", address},
	{Home, LogLevel, "How much the web interface tells in its terminal, or a server in its log: debug, info, warn or error. With debug, also each request", "info", level},
	{Home, RunHere, "In a server, whether a task with `hosts: here` can run, on the server itself", false, boolean},
	{Project, SSHConfig, "Another file instead of ~/.ssh/config", "", nil},
	{Project, SSHSeconds, "How many seconds the connection to a host stays open for the next command, since its last use. 0 always closes it", 60, seconds},
	{Project, TaskDirs, "More directories with tasks, besides `tasks/`, separated by commas: ~/shared/tasks, /srv/tasks", []string{}, nil},
	{Project, HostDirs, "More directories with files of hosts, besides `hosts/`, separated by commas: ~/shared/hosts, /srv/hosts", []string{}, nil},
	{Project, ModuleDirs, "More directories with modules, besides `modules/`, separated by commas: ~/shared/modules, /srv/modules", []string{}, nil},
	{Home, VaultMinutes, "How many minutes the terminal remembers the open vault, since its last use. 0 always asks for the master password", 15, minutes},
}

// of are the options of a file.
func of(s Scope) (out []option) {
	for _, o := range options {
		if o.scope == s {
			out = append(out, o)
		}
	}
	return out
}

// Setting is one option with the value that is worth now.
type Setting struct {
	Scope   Scope  `json:"scope"`
	Name    string `json:"name"`
	Value   string `json:"value"`
	Default string `json:"default"`
	Help    string `json:"help"`
	// Values are the only ones that it takes, when they are few.
	Values []string `json:"values,omitempty"`
	// Env is the variable that wins over the file, when there is one.
	Env string `json:"env,omitempty"`
}

// Load joins, from the strongest: environment (CAPIOPS_FORKS), the file and
// the defaults. The options of a command come before all of them.
func Load(s Scope, dir string) (*viper.Viper, error) {
	text, err := os.ReadFile(filepath.Join(dir, File))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	if err := Check(s, text); err != nil {
		return nil, err
	}
	v := viper.New()
	v.SetEnvPrefix("CAPIOPS")
	v.AutomaticEnv()
	for _, o := range of(s) {
		v.SetDefault(o.name, o.value)
	}
	v.SetConfigType("yaml")
	if err := v.ReadConfig(bytes.NewReader(text)); err != nil {
		return nil, fmt.Errorf("%s: %w", File, err)
	}
	for _, o := range of(s) {
		if name := o.env(); name != "" && o.check != nil {
			if err := o.check(v.GetString(o.name)); err != nil {
				return nil, fmt.Errorf("%s: %w", name, err)
			}
		}
	}
	return v, nil
}

func (o option) env() string {
	name := "CAPIOPS_" + strings.ToUpper(o.name)
	if os.Getenv(name) == "" {
		return ""
	}
	return name
}

// Options are the known ones, with their defaults as values.
func Options(s Scope) []Setting {
	out := make([]Setting, 0, len(options))
	for _, o := range of(s) {
		out = append(out, Setting{Scope: o.scope, Name: o.name, Value: shown(o.value), Default: shown(o.value), Help: o.help, Values: o.values()})
	}
	return out
}

func Settings(s Scope, dir string) ([]Setting, error) {
	v, err := Load(s, dir)
	if err != nil {
		return nil, err
	}
	out := make([]Setting, 0, len(options))
	for _, o := range of(s) {
		out = append(out, Setting{Scope: o.scope, Name: o.name, Value: shown(v.Get(o.name)), Default: shown(o.value), Help: o.help, Values: o.values(), Env: o.env()})
	}
	return out, nil
}

// sections are the parts of the file, in the order of who opens it for the
// first time: what is changed most comes first.
var sections = []struct {
	title string
	names []string
}{
	{"Executions", []string{Forks, KeepRuns, Approval}},
	{"SSH connection", []string{SSHConfig, SSHSeconds, KeepHelper}},
	{"Tasks", []string{LintIgnore}},
	{"Shared with other projects", []string{TaskDirs, HostDirs, ModuleDirs}},
	{"Web interface and server", []string{Listen, LogLevel, RunHere}},
	{"Users and AI agents", []string{AuditDays, Agents}},
	{"Vault", []string{VaultMinutes}},
}

// examples are of the settings whose default does not show how to write them.
var examples = map[string]string{
	Approval:   "[production]",
	SSHConfig:  "~/work/ssh_config",
	TaskDirs:   "[~/shared/tasks, /srv/tasks]",
	HostDirs:   "[~/shared/hosts, /srv/hosts]",
	ModuleDirs: "[~/shared/modules, /srv/modules]",
	LintIgnore: "[" + RulePipe + ", " + RuleUnused + "]",
	Listen:     "0.0.0.0:7070",
}

// more is what helps to choose a value, for who is reading the file with time.
var more = map[string]string{
	Forks:      "With more, a task ends sooner when there are many hosts, and uses more of this computer.",
	Approval:   "Without any, nothing waits. On your own computer it does nothing, because there is only you.",
	KeepRuns:   "The oldest ones are deleted when a new one starts.",
	SSHConfig:  "Useful when the hosts of this project have a file only for them.",
	SSHSeconds: "While it is open, the next command does not have to connect again, so it is faster.",
	AuditDays:  "The older ones are deleted when a new one is written.",
	Listen:     "On the network, everybody still needs a token to get in.",
	RunHere:    "Such a task can use every module there, with the user of capiops. On your own computer it is always allowed.",
}

const ruler = "## ----------------------------------------------------------------------------\n"

// Template is a file with every option at its default, all of them as comments.
func Template(s Scope) string {
	var b strings.Builder
	about := "Settings of this project"
	if s == Home {
		about = "Settings of capiops, for all projects"
	}
	b.WriteString(ruler + "## " + about + "\n" + ruler + `##
## Every setting is here, with its default value. To change one, take out the
## "# " at the start of its line and write the new value, or use the command:
##
##     cops config edit NAME VALUE
##
## It counts right away: there is nothing to restart. The lines with ## are only
## explanations.
`)
	for _, part := range sections {
		first := true
		for _, name := range part.names {
			o, err := find(s, name)
			if err != nil {
				continue // of the other file
			}
			if first {
				b.WriteString("\n\n" + ruler + "## " + part.title + "\n" + ruler)
				first = false
			}
			b.WriteString("\n" + wrapped(strings.TrimSpace(o.help+". "+more[name])))
			if all := o.values(); len(all) > 0 {
				b.WriteString("## Values:  " + strings.Join(all, ", ") + "\n")
			}
			if x := examples[name]; x != "" {
				b.WriteString("## Example: " + name + ": " + x + "\n")
			}
			fmt.Fprintf(&b, "# %s: %s\n", o.name, scalar(o.value))
		}
	}
	return b.String()
}

// wrapped is a text as comments that fit in a terminal.
func wrapped(text string) string {
	var b strings.Builder
	line := "##"
	for word := range strings.FieldsSeq(text) {
		if len(line)+1+len(word) > 80 {
			b.WriteString(line + "\n")
			line = "##"
		}
		line += " " + word
	}
	return b.String() + line + "\n"
}

// Check refuses a file with something that is not known or not valid.
func Check(s Scope, text []byte) error {
	_, err := read(s, text)
	return err
}

func read(s Scope, text []byte) (*yaml.Node, error) {
	bad := func(line int, format string, args ...any) error {
		return fmt.Errorf("%s: line %d: %w", File, line, fmt.Errorf(format, args...))
	}
	var doc yaml.Node
	if err := yaml.Unmarshal(text, &doc); err != nil {
		return nil, fmt.Errorf("%s: invalid YAML: %w", File, err)
	}
	if doc.Kind == 0 || doc.Content[0].Tag == "!!null" {
		return nil, nil // empty, or only comments
	}
	root := doc.Content[0]
	if root.Kind != yaml.MappingNode {
		return nil, bad(root.Line, "each line is written as `name: value`")
	}
	seen := map[string]bool{}
	for i := 0; i < len(root.Content); i += 2 {
		k, v := root.Content[i], root.Content[i+1]
		o, err := find(s, k.Value)
		if err != nil {
			return nil, bad(k.Line, "%w", err)
		}
		if seen[o.name] {
			return nil, bad(k.Line, "%s appears twice", o.name)
		}
		seen[o.name] = true
		if o.list() {
			if !isList(v) {
				return nil, bad(v.Line, "%s is a list, like [one, two]", o.name)
			}
			for _, x := range v.Content {
				if o.check == nil {
					break
				}
				if err := o.check(x.Value); err != nil {
					return nil, bad(x.Line, "%s: %w", o.name, err)
				}
			}
			continue
		}
		if v.Kind != yaml.ScalarNode {
			return nil, bad(v.Line, "%s must be a simple value", o.name)
		}
		if o.check != nil {
			if err := o.check(v.Value); err != nil {
				return nil, bad(k.Line, "%s: %w", o.name, err)
			}
		}
	}
	return root, nil
}

// ScopeOf says which file has an option.
func ScopeOf(name string) Scope {
	for _, o := range options {
		if o.name == name {
			return o.scope
		}
	}
	return Project
}

func find(s Scope, name string) (option, error) {
	if name == "domain" {
		return option{}, errors.New("domain does not go in this file, because it needs a token: use `cops config edit domain NAME`")
	}
	i := slices.IndexFunc(options, func(o option) bool { return o.name == name })
	if i >= 0 && options[i].scope != s {
		if s == Project {
			return option{}, fmt.Errorf("%s is for all projects: it goes in another %s, that `cops status` tells, or use `cops config edit %s VALUE`", name, File, name)
		}
		return option{}, fmt.Errorf("%s is of each project: it goes in the %s of the project", name, File)
	}
	if i < 0 {
		var names []string
		for _, o := range of(s) {
			names = append(names, o.name)
		}
		return option{}, fmt.Errorf("unknown option %q (known: %s)", name, strings.Join(names, ", "))
	}
	return options[i], nil
}

// ErrInvalid marks a value or a name that is wrong.
var ErrInvalid = errors.New("invalid setting")

type invalid struct{ error }

func (invalid) Is(target error) bool { return target == ErrInvalid }

// Set changes one value and keeps everything else as it is written, with the
// comments. An empty value goes back to the default. The file is read inside
// the lock, which is in another directory, so two changes at the same time are
// both kept. It says what the file had before, and has now.
func Set(s Scope, dir, lock, name, value string) (before, after string, err error) {
	o, err := find(s, name)
	if err != nil {
		return "", "", invalid{err}
	}
	if value == "" {
		value = shown(o.value)
	}
	if o.check != nil {
		if err := o.check(value); err != nil {
			return "", "", invalid{fmt.Errorf("%s: %w", name, err)}
		}
	}
	unlock, err := files.Lock(lock)
	if err != nil {
		return "", "", err
	}
	defer unlock()
	root, err := os.OpenRoot(dir)
	if err != nil {
		return "", "", err
	}
	defer root.Close()
	text, err := root.ReadFile(File)
	if errors.Is(err, fs.ErrNotExist) {
		text, err = []byte(Template(s)), nil
	}
	if err != nil {
		return "", "", err
	}
	out, err := change(string(text), o, value)
	if err != nil {
		return "", "", invalid{err}
	}
	return o.in(text), o.in([]byte(out)), files.Replace(root, File, []byte(out), 0o644)
}

// in is the value that a file gives to an option, without the environment.
func (o option) in(text []byte) string {
	root, err := read(o.scope, text)
	for i := 0; err == nil && root != nil && i < len(root.Content); i += 2 {
		if root.Content[i].Value == o.name {
			return valueOf(root.Content[i+1])
		}
	}
	return shown(o.value)
}

func change(text string, o option, value string) (string, error) {
	root, err := read(o.scope, []byte(text))
	if err != nil {
		return "", err
	}
	written := scalar(value)
	if _, number := o.value.(int); number {
		written = strings.TrimSpace(value)
	}
	if o.list() {
		written = flow(split(value))
		value = shown(split(value))
	}
	line := o.name + ": " + written
	out := strings.TrimRight(text, "\n") + "\n" + line + "\n"
	// In the place of the comment of the template, when it is still there.
	if at := regexp.MustCompile(`(?m)^# ?` + o.name + `:.*$`).FindStringIndex(text); at != nil {
		out = text[:at[0]] + line + text[at[1]:]
	}
	if root != nil {
		if root.Style&yaml.FlowStyle != 0 {
			return "", errors.New(File + " is written with { }: put one option per line to change it here")
		}
		for i := 0; i < len(root.Content); i += 2 {
			k, v := root.Content[i], root.Content[i+1]
			if k.Value != o.name {
				continue
			}
			if v.LineComment != "" {
				line += " " + v.LineComment
			}
			lines := strings.Split(text, "\n")
			last := v.Line
			for _, item := range v.Content {
				if last = max(last, item.Line); item.HeadComment+item.LineComment+item.FootComment != "" {
					return "", fmt.Errorf("%s has comments inside the list: use `cops config edit`, without a name, to keep them", o.name)
				}
			}
			if v.Kind == yaml.SequenceNode && v.Style&yaml.FlowStyle != 0 && last != k.Line {
				return "", fmt.Errorf("%s is written in more than one line: change it with `cops config edit`, without a name", o.name)
			}
			lines = slices.Replace(lines, k.Line-1, max(last, k.Line), line)
			out = strings.Join(lines, "\n")
		}
	}
	// Read again: a value written in some rare way is refused, never damaged.
	again, err := read(o.scope, []byte(out))
	if err != nil {
		return "", err
	}
	for i := 0; again != nil && i < len(again.Content); i += 2 {
		if again.Content[i].Value == o.name && valueOf(again.Content[i+1]) == strings.TrimSpace(value) {
			return strings.TrimLeft(out, "\n"), nil
		}
	}
	return "", fmt.Errorf("could not change %s in %s: edit the file", o.name, File)
}

func (o option) list() bool {
	_, ok := o.value.([]string)
	return ok
}

// isList accepts one alone too.
func isList(n *yaml.Node) bool {
	return n.Kind == yaml.ScalarNode || n.Kind == yaml.SequenceNode &&
		!slices.ContainsFunc(n.Content, func(i *yaml.Node) bool { return i.Kind != yaml.ScalarNode || i.Value == "" })
}

func items(n *yaml.Node) []string {
	if n.Kind == yaml.ScalarNode {
		return split(n.Value)
	}
	out := []string{}
	for _, i := range n.Content {
		out = append(out, i.Value)
	}
	return out
}

func valueOf(n *yaml.Node) string {
	if n.Kind == yaml.SequenceNode {
		return shown(items(n))
	}
	return n.Value
}

// split reads a list as it is typed: with commas.
func split(s string) []string {
	out := []string{}
	for _, one := range strings.Split(s, ",") {
		if one = strings.TrimSpace(one); one != "" {
			out = append(out, one)
		}
	}
	return out
}

func flow(all []string) string {
	n := yaml.Node{Kind: yaml.SequenceNode, Style: yaml.FlowStyle}
	for _, one := range all {
		n.Content = append(n.Content, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: one})
	}
	return scalar(&n)
}

// shown is a value as it is shown and typed.
func shown(v any) string {
	switch v := v.(type) {
	case []string:
		return strings.Join(v, ", ")
	case []any:
		all := make([]string, 0, len(v))
		for _, one := range v {
			all = append(all, fmt.Sprint(one))
		}
		return strings.Join(all, ", ")
	case nil:
		return ""
	}
	return fmt.Sprint(v)
}

// List is the value of an option that is a list.
func List(v *viper.Viper, name string) []string {
	if many, ok := v.Get(name).([]any); ok {
		out := make([]string, 0, len(many))
		for _, one := range many {
			out = append(out, fmt.Sprint(one))
		}
		return out
	}
	return split(shown(v.Get(name)))
}

// ListIn is the same, in a text that may not be saved yet.
func ListIn(written []byte, name string) []string {
	root, err := read(Project, written)
	for i := 0; err == nil && root != nil && i < len(root.Content); i += 2 {
		if root.Content[i].Value == name {
			return items(root.Content[i+1])
		}
	}
	return nil
}

func scalar(v any) string {
	b, err := yaml.Marshal(v)
	if err != nil {
		return `""`
	}
	return strings.TrimSpace(string(b))
}

func positive(s string) error {
	if n, err := strconv.Atoi(strings.TrimSpace(s)); err != nil || n < 1 {
		return errors.New("must be a number greater than zero")
	}
	return nil
}

// auditDays has a least, so that who changes something cannot take the line out
// right after it.
func auditDays(s string) error {
	if n, err := strconv.Atoi(strings.TrimSpace(s)); err != nil || n < 30 || n > 36500 {
		return errors.New("must be a number of days, from 30 to 36500")
	}
	return nil
}

func seconds(s string) error {
	if n, err := strconv.Atoi(strings.TrimSpace(s)); err != nil || n < 0 || n > 3600 {
		return errors.New("must be a number of seconds, up to 3600 (an hour)")
	}
	return nil
}

// boolean takes only these two: the "yes" of YAML would be read as false.
func boolean(s string) error {
	if s != "true" && s != "false" {
		return errors.New("must be true or false")
	}
	return nil
}

func minutes(s string) error {
	if n, err := strconv.Atoi(strings.TrimSpace(s)); err != nil || n < 0 || n > 7*24*60 {
		return errors.New("must be a number of minutes, up to 10080 (a week)")
	}
	return nil
}

// Levels are the ones of log_level.
var Levels = []string{"debug", "info", "warn", "error"}

func (o option) values() []string {
	switch o.name {
	case Agents:
		return levels
	case LogLevel:
		return Levels
	case KeepHelper, RunHere:
		return []string{"true", "false"}
	}
	return nil
}

// rule takes one, or some with commas.
func rule(s string) error {
	for _, name := range strings.Split(s, ",") {
		if name = strings.TrimSpace(name); name != "" && !slices.Contains(Rules, name) {
			return fmt.Errorf("%q is not a rule. There is: %s", name, strings.Join(Rules, ", "))
		}
	}
	return nil
}

func agents(s string) error {
	if !slices.Contains(levels, s) {
		return errors.New("must be " + strings.Join(levels, ", "))
	}
	return nil
}

func level(s string) error {
	if !slices.Contains(Levels, s) {
		return errors.New("must be " + strings.Join(Levels, ", "))
	}
	return nil
}

func address(s string) error {
	host, port, err := net.SplitHostPort(s)
	if err == nil {
		_, err = strconv.ParseUint(port, 10, 16)
	}
	if err != nil || host != "" && host != "localhost" && net.ParseIP(host) == nil {
		return errors.New("write IP:port, like 127.0.0.1:7070 or 0.0.0.0:7070")
	}
	return nil
}
