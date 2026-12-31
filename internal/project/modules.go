package project

import (
	"cmp"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/capikit/capiops/internal/proto"
	"go.yaml.in/yaml/v3"
)

// The modules that say how something must be. What can be in more than one way
// always has a state, and nobody has to guess it.

// options reads what a module got. example is how to write the shortest use of
// it, for who wrote only a name.
func options(n yaml.Node, into any, example string) error {
	if n.Kind != yaml.MappingNode {
		return fmt.Errorf("say how it must be, like `%s`", example)
	}
	return decodeArgs(n, nil, into)
}

func checkState(state string, known ...string) error {
	list := strings.Join(known[:len(known)-1], ", ") + " or " + known[len(known)-1]
	switch {
	case state == "":
		return fmt.Errorf("missing `state`: use %s", list)
	case !slices.Contains(known, state):
		return fmt.Errorf("state %q: use %s", state, list)
	}
	return nil
}

// name of the step, when the file does not give one.
func name(out *proto.Step, text string) {
	if out.Name == "" {
		out.Name = text
	}
}

func fullPath(option, path string) (string, error) {
	if !filepath.IsAbs(path) {
		return "", fmt.Errorf("`%s` must be a full path, starting with /", option)
	}
	return filepath.Clean(path), nil
}

// Attributes that a file or a directory can have.
type attributes struct {
	Mode  string `yaml:"mode" values:"0644,0600,0755" help:"Permissions."`
	Owner string `yaml:"owner" help:"Owner, by name or number."`
	Group string `yaml:"group" help:"Group, by name or number."`
}

func (a attributes) build(sc scope) (out proto.Attributes, err error) {
	if err := expandAll(sc, &a.Mode, &a.Owner, &a.Group); err != nil {
		return out, err
	}
	out.Owner, out.Group = a.Owner, a.Group
	if a.Mode != "" {
		mode, err := strconv.ParseUint(a.Mode, 8, 32)
		if err != nil || mode == 0 || mode > 0o777 {
			return out, fmt.Errorf("invalid mode %q: use something like 0644", a.Mode)
		}
		out.Mode = uint32(mode)
	}
	return out, nil
}

type packageArgs struct {
	Name  List   `yaml:"name" help:"One package or a list. Required."`
	State string `yaml:"state" values:"installed,removed,latest" help:"How it must be. latest also updates it. Required."`
}

func buildPackage(_ *builder, n yaml.Node, sc scope, out *proto.Step) error {
	var a packageArgs
	if err := options(n, &a, "package: { name: nginx, state: installed }"); err != nil {
		return err
	}
	if err := expandAll(sc, &a.State); err != nil {
		return err
	}
	for i := range a.Name {
		if err := expandAll(sc, &a.Name[i]); err != nil {
			return err
		}
		if a.Name[i] == "" || strings.HasPrefix(a.Name[i], "-") {
			return fmt.Errorf("invalid package name: %q", a.Name[i])
		}
	}
	if len(a.Name) == 0 {
		return errors.New("missing the `name` of the package")
	}
	if err := checkState(a.State, "installed", "removed", "latest"); err != nil {
		return err
	}
	name(out, strings.Join(a.Name, ", "))
	out.Package = &proto.Package{Names: a.Name, State: a.State}
	return nil
}

type serviceArgs struct {
	Name   string `yaml:"name" help:"Name of the systemd service. Required."`
	State  string `yaml:"state" values:"running,stopped,restarted,reloaded" help:"How it must be now. restarted and reloaded always act. Required."`
	AtBoot *bool  `yaml:"at_boot" help:"Whether it starts with the host. Without it, that stays as it is."`
}

func buildService(_ *builder, n yaml.Node, sc scope, out *proto.Step) error {
	var a serviceArgs
	if err := options(n, &a, "service: { name: nginx, state: running, at_boot: true }"); err != nil {
		return err
	}
	if err := expandAll(sc, &a.Name, &a.State); err != nil {
		return err
	}
	if a.Name == "" {
		return errors.New("missing the `name` of the service")
	}
	if strings.HasPrefix(a.Name, "-") {
		return fmt.Errorf("invalid service name: %q", a.Name)
	}
	if err := checkState(a.State, "running", "stopped", "restarted", "reloaded"); err != nil {
		return err
	}
	name(out, a.Name)
	out.Service = &proto.Service{Name: a.Name, State: a.State}
	if a.AtBoot != nil {
		out.Service.Boot = map[bool]string{true: "enable", false: "disable"}[*a.AtBoot]
	}
	return nil
}

type directoryArgs struct {
	Path       string `yaml:"path" help:"Full path on the host. Required."`
	State      string `yaml:"state" values:"present,absent" help:"absent removes it with everything inside. Required."`
	attributes `yaml:",inline"`
}

type fileArgs struct {
	Path       string  `yaml:"path" help:"Full path on the host. Required."`
	Content    *string `yaml:"content" help:"Everything that the file has. Without it, the content stays as it is."`
	State      string  `yaml:"state" values:"present,absent" help:"present creates it if it does not exist. Required."`
	attributes `yaml:",inline"`
}

func buildDirectory(_ *builder, n yaml.Node, sc scope, out *proto.Step) error {
	var a directoryArgs
	if err := options(n, &a, "directory: { path: /srv/site, state: present }"); err != nil {
		return err
	}
	if err := buildPath(fileArgs{Path: a.Path, State: a.State, attributes: a.attributes}, true, sc, out); err != nil {
		return err
	}
	if out.Path.Absent && systemPath(out.Path.Path) {
		return fmt.Errorf("%s belongs to the system, and this would remove everything inside it", out.Path.Path)
	}
	return nil
}

func buildFile(b *builder, n yaml.Node, sc scope, out *proto.Step) error {
	var a fileArgs
	if err := options(n, &a, "file: { path: /etc/motd, content: Welcome, state: present }"); err != nil {
		return err
	}
	if err := buildPath(a, false, sc, out); err != nil || a.Content == nil {
		return err
	}
	if out.Path.Absent {
		return errors.New("`content` is only for `state: present`")
	}
	text, err := sc.text(*a.Content)
	if err != nil {
		return err
	}
	out.Copy = &proto.Copy{To: out.Path.Path, SHA256: b.keep(made([]byte(text))), Attributes: out.Path.Attributes}
	out.Path = nil
	return nil
}

func buildPath(a fileArgs, directory bool, sc scope, out *proto.Step) (err error) {
	if err := expandAll(sc, &a.Path, &a.State); err != nil {
		return err
	}
	p := &proto.Path{Directory: directory, Absent: a.State == "absent"}
	if p.Path, err = fullPath("path", a.Path); err != nil {
		return err
	}
	if err := checkState(a.State, "present", "absent"); err != nil {
		return err
	}
	if p.Attributes, err = a.build(sc); err != nil {
		return err
	}
	name(out, p.Path)
	out.Path = p
	return nil
}

// systemPath is a directory whose removal can only be a mistake, like the one
// of a variable that came empty.
func systemPath(path string) bool {
	parts := strings.Split(strings.Trim(path, "/"), "/")
	return len(parts) < 2 || len(parts) == 2 && (parts[0] == "usr" || parts[0] == "var")
}

type linkArgs struct {
	Path   string `yaml:"path" help:"Full path of the link. Required."`
	Target string `yaml:"target" help:"Where it leads to."`
	State  string `yaml:"state" values:"present,absent" help:"absent removes only the link. Required."`
}

func buildLink(_ *builder, n yaml.Node, sc scope, out *proto.Step) (err error) {
	var a linkArgs
	if err := options(n, &a, "link: { path: /usr/local/bin/app, target: /opt/app/app, state: present }"); err != nil {
		return err
	}
	if err := expandAll(sc, &a.Path, &a.Target, &a.State); err != nil {
		return err
	}
	if a.Path, err = fullPath("path", a.Path); err != nil {
		return err
	}
	if err := checkState(a.State, "present", "absent"); err != nil {
		return err
	}
	if a.State == "present" && a.Target == "" {
		return errors.New("missing `target`: where the link leads to")
	}
	name(out, a.Path)
	out.Link = &proto.Link{Path: a.Path, Target: a.Target, Absent: a.State == "absent"}
	return nil
}

type linesArgs struct {
	Path    string `yaml:"path" help:"Full path of the file, which has to exist. Required."`
	Content string `yaml:"content" help:"One line or more."`
	Match   string `yaml:"match" help:"A regular expression: the line that matches is replaced by content, or removed with absent."`
	Name    string `yaml:"name" help:"Keeps the lines together, between two comments with this name, so that content can change later."`
	Comment string `yaml:"comment" values:"#,//,;" help:"With name: what starts a comment in this file. Default: #."`
	State   string `yaml:"state" values:"present,absent" help:"Whether the file has the lines. Required."`
}

func buildLines(_ *builder, n yaml.Node, sc scope, out *proto.Step) (err error) {
	var a linesArgs
	if err := options(n, &a, "lines: { path: /etc/hosts, content: \"10.0.0.5 db\", state: present }"); err != nil {
		return err
	}
	if err := expandAll(sc, &a.Path, &a.Content, &a.Match, &a.Name, &a.State); err != nil {
		return err
	}
	if a.Path, err = fullPath("path", a.Path); err != nil {
		return err
	}
	if err := checkState(a.State, "present", "absent"); err != nil {
		return err
	}
	l := &proto.Lines{Path: a.Path, Match: a.Match, Name: a.Name, Absent: a.State == "absent"}
	if text := strings.TrimRight(a.Content, "\n"); text != "" {
		l.Lines = strings.Split(text, "\n")
	}
	_, wrong := regexp.Compile(a.Match)
	switch {
	case wrong != nil:
		return fmt.Errorf("invalid `match`: %w", wrong)
	case len(l.Lines) == 0 && !l.Absent:
		return errors.New("missing `content`")
	case under(n, "name").Kind != 0:
		if strings.TrimSpace(a.Name) == "" || strings.ContainsAny(a.Name+a.Comment, "\n\r") {
			return errors.New("`name` must have something, in a single line: it marks where the lines start and end")
		}
		if a.Match != "" {
			return errors.New("use only one of `name` and `match`: each one is a way to find the lines")
		}
		l.Comment = cmp.Or(a.Comment, "#")
		name(out, a.Name+" in "+a.Path)
	case a.Comment != "":
		return errors.New("`comment` is only for when there is a `name`")
	case len(l.Lines) == 0 && a.Match == "":
		return errors.New("use `content`, `match` or `name` to say which lines to remove")
	case a.Match != "" && len(l.Lines) > 1:
		return errors.New("with `match`, `content` is a single line. For more, use `name`")
	default:
		// Each line is looked for by itself, so these would get lost.
		for i, text := range l.Lines {
			if strings.TrimSpace(text) == "" || slices.Contains(l.Lines[:i], text) {
				return errors.New("this `content` has empty or repeated lines: give it a `name`, to keep it together")
			}
		}
	}
	name(out, a.Path)
	out.Lines = l
	return nil
}

type archiveArgs struct {
	From    string `yaml:"from" ref:"file" help:"An archive from files/."`
	Path    string `yaml:"path" help:"Or an archive that is already on the host."`
	To      string `yaml:"to" help:"Directory where it is unpacked. Required."`
	Strip   int    `yaml:"strip" help:"How many directories to drop from the start of each name."`
	Creates string `yaml:"creates" help:"Does nothing if this path already exists on the host."`
	Owner   string `yaml:"owner" help:"Owner of what it unpacks."`
	Group   string `yaml:"group" help:"Group of what it unpacks."`
}

func buildArchive(b *builder, n yaml.Node, sc scope, out *proto.Step) (err error) {
	var a archiveArgs
	if err := options(n, &a, "archive: { from: app.tar.gz, to: /opt/app }"); err != nil {
		return err
	}
	if err := errors.Join(sc.local(&a.From), expandAll(sc, &a.Path, &a.To, &a.Creates, &a.Owner, &a.Group)); err != nil {
		return err
	}
	if (a.From == "") == (a.Path == "") {
		return errors.New("use either `from`, for a file from files/, or `path`, for one that is on the host")
	}
	if a.To, err = fullPath("to", a.To); err != nil {
		return err
	}
	if a.Strip < 0 {
		return errors.New("`strip` cannot be negative")
	}
	c := &proto.Archive{Path: a.Path, To: a.To, Strip: a.Strip, Creates: a.Creates, Attributes: proto.Attributes{Owner: a.Owner, Group: a.Group}}
	if a.From != "" {
		file, err := b.open(sc, a.From)
		if err != nil {
			return err
		}
		c.SHA256 = b.keep(file)
	} else if c.Path, err = fullPath("path", a.Path); err != nil {
		return err
	}
	name(out, a.From+a.Path+" in "+a.To)
	out.Archive = c
	return nil
}

type gitArgs struct {
	Repo    string `yaml:"repo" help:"Address of the repository. Required."`
	To      string `yaml:"to" help:"Directory of the copy on the host. Required."`
	Version string `yaml:"version" help:"A branch, a tag or a commit. Default: the main branch."`
}

func buildGit(_ *builder, n yaml.Node, sc scope, out *proto.Step) (err error) {
	var a gitArgs
	if err := options(n, &a, "git: { repo: https://example.com/app.git, to: /opt/app }"); err != nil {
		return err
	}
	if err := expandAll(sc, &a.Repo, &a.To, &a.Version); err != nil {
		return err
	}
	if a.Repo == "" {
		return errors.New("missing `repo`: the address of the repository")
	}
	if strings.HasPrefix(a.Repo, "-") || strings.Contains(a.Repo, "::") {
		return fmt.Errorf("invalid `repo`: %q", a.Repo)
	}
	if strings.HasPrefix(a.Version, "-") || strings.ContainsAny(a.Version, " *?[:\n") {
		return fmt.Errorf("invalid `version`: %q", a.Version)
	}
	if a.To, err = fullPath("to", a.To); err != nil {
		return err
	}
	name(out, a.To)
	out.Git = &proto.Git{Repo: a.Repo, To: a.To, Version: a.Version}
	return nil
}

type userArgs struct {
	Name       string `yaml:"name" help:"Name of the user. Required."`
	State      string `yaml:"state" values:"present,absent" help:"Whether it exists. Required."`
	Groups     List   `yaml:"groups" help:"Groups that it must be in. It is not taken out of the others."`
	SSHKeys    List   `yaml:"ssh_keys" ref:"file" help:"Public keys that can sign in: the text, or a file from files/."`
	Shell      string `yaml:"shell" values:"/bin/bash,/bin/sh,/usr/sbin/nologin" help:"Default: /bin/bash."`
	Home       string `yaml:"home" help:"Default: the one that the host chooses, like /home/ana."`
	Comment    string `yaml:"comment" help:"Usually the full name."`
	System     bool   `yaml:"system" help:"For a program, not for a person."`
	RemoveHome bool   `yaml:"remove_home" help:"With absent, also removes its files."`
}

var (
	accountName = regexp.MustCompile(`^[a-z_][a-z0-9_.-]{0,31}$`)
	publicKey   = regexp.MustCompile(`(^|\s)(ssh-|ecdsa-|sk-)[a-z0-9@.-]+ [A-Za-z0-9+/=]{16,}`)
)

func buildUser(b *builder, n yaml.Node, sc scope, out *proto.Step) (err error) {
	var a userArgs
	if err := options(n, &a, "user: { name: ana, state: present }"); err != nil {
		return err
	}
	if err := expandAll(sc, &a.Name, &a.State, &a.Shell, &a.Home, &a.Comment); err != nil {
		return err
	}
	if a.Name == "" {
		return errors.New("missing the `name` of the user")
	}
	if !accountName.MatchString(a.Name) {
		return fmt.Errorf("invalid user name: %q", a.Name)
	}
	if err := checkState(a.State, "present", "absent"); err != nil {
		return err
	}
	if a.State == "absent" && a.Name == "root" {
		return errors.New("root cannot be removed")
	}
	if strings.ContainsAny(a.Shell+a.Home+a.Comment, ":\n") {
		return errors.New("`shell`, `home` and `comment` cannot have a colon nor a line break")
	}
	if a.Home != "" {
		if a.Home, err = fullPath("home", a.Home); err != nil {
			return err
		}
	}
	for i := range a.Groups {
		if err := expandAll(sc, &a.Groups[i]); err != nil {
			return err
		}
		if !accountName.MatchString(a.Groups[i]) {
			return fmt.Errorf("invalid group name: %q", a.Groups[i])
		}
	}
	keys, err := b.project.publicKeys(sc, a.SSHKeys)
	if err != nil {
		return err
	}
	name(out, a.Name)
	out.User = &proto.User{Name: a.Name, Absent: a.State == "absent", Groups: a.Groups, SSHKeys: keys, Shell: a.Shell,
		Home: a.Home, Comment: a.Comment, System: a.System, RemoveHome: a.RemoveHome}
	return nil
}

func (p *Project) publicKeys(sc scope, list List) (out []string, err error) {
	for _, text := range list {
		raw := text
		if text, err = sc.expand(text); err != nil {
			return nil, err
		}
		from := "ssh_keys"
		if text == notKnown && sc.secretive(raw) { // only a run knows it
			continue
		}
		if !publicKey.MatchString(text) {
			if err := sc.local(&raw); err != nil {
				return nil, err
			}
			from = text
			path, err := p.find(sc.dir, text)
			if err != nil {
				return nil, err
			}
			b, err := os.ReadFile(path)
			if err == nil {
				err = p.send(path, markOf(b))
			}
			if err != nil {
				return nil, err
			}
			text = string(b)
		}
		if strings.Contains(text, "PRIVATE KEY") {
			return nil, fmt.Errorf("%s has a private key: use the public one, that ends in .pub", from)
		}
		for line := range strings.Lines(text) {
			line = strings.TrimSpace(line)
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			if !publicKey.MatchString(line) {
				return nil, fmt.Errorf("%s has a line that is not a public key", from)
			}
			out = append(out, line)
		}
	}
	return out, nil
}

type groupArgs struct {
	Name   string `yaml:"name" help:"Name of the group. Required."`
	State  string `yaml:"state" values:"present,absent" help:"Whether it exists. Required."`
	System bool   `yaml:"system" help:"For a program, not for people."`
}

func buildGroup(_ *builder, n yaml.Node, sc scope, out *proto.Step) error {
	var a groupArgs
	if err := options(n, &a, "group: { name: devs, state: present }"); err != nil {
		return err
	}
	if err := expandAll(sc, &a.Name, &a.State); err != nil {
		return err
	}
	if a.Name == "" {
		return errors.New("missing the `name` of the group")
	}
	if !accountName.MatchString(a.Name) {
		return fmt.Errorf("invalid group name: %q", a.Name)
	}
	if err := checkState(a.State, "present", "absent"); err != nil {
		return err
	}
	if a.State == "absent" && a.Name == "root" {
		return errors.New("root cannot be removed")
	}
	name(out, a.Name)
	out.UserGroup = &proto.UserGroup{Name: a.Name, Absent: a.State == "absent", System: a.System}
	return nil
}

type cronArgs struct {
	Name     string `yaml:"name" help:"Name of the job: letters, numbers, - and _. Required."`
	State    string `yaml:"state" values:"present,absent" help:"Whether it is scheduled. Required."`
	Schedule string `yaml:"schedule" values:"@hourly,@daily,@weekly,@monthly,@reboot" help:"Like \"0 3 * * *\" (minute, hour, day, month, day of the week), or a name."`
	Run      string `yaml:"run" help:"The command, in a single line."`
	User     string `yaml:"user" help:"Who runs it. Default: root."`
}

var (
	plainValue   = regexp.MustCompile(`^[\p{L}\p{N}_./:@%+=,-]*$`)
	jobName      = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)
	scheduleName = regexp.MustCompile(`^@(reboot|hourly|daily|midnight|weekly|monthly|yearly|annually)$`)
	scheduleTime = regexp.MustCompile(`^[0-9A-Za-z*,/-]+( +[0-9A-Za-z*,/-]+){4}$`)
)

func buildCron(b *builder, n yaml.Node, sc scope, out *proto.Step) (err error) {
	var a cronArgs
	if err := options(n, &a, "cron: { name: backup, schedule: \"0 3 * * *\", run: /opt/backup.sh, state: present }"); err != nil {
		return err
	}
	if err := expandAll(sc, &a.Name, &a.State, &a.Schedule, &a.User); err != nil {
		return err
	}
	// cron gives this line to a shell, with no way to keep a value apart.
	if a.Run, err = sc.expandWith(a.Run, func(name, v string) (string, error) {
		if !plainValue.MatchString(v) {
			return "", fmt.Errorf("the value of %s has spaces or symbols that the shell of cron would take as a command: send a script with copy, and schedule the script", name)
		}
		return v, nil
	}); err != nil {
		return err
	}
	if !jobName.MatchString(a.Name) {
		return fmt.Errorf("invalid job name %q: use letters, numbers, - and _", a.Name)
	}
	if err := checkState(a.State, "present", "absent"); err != nil {
		return err
	}
	name(out, a.Name)
	path := "/etc/cron.d/capiops-" + a.Name
	if a.State == "absent" {
		out.Path = &proto.Path{Path: path, Absent: true}
		return nil
	}
	if a.User == "" {
		a.User = "root"
	}
	a.Run = strings.TrimSpace(a.Run)
	switch {
	case !scheduleName.MatchString(a.Schedule) && !scheduleTime.MatchString(a.Schedule):
		return fmt.Errorf("invalid `schedule` %q: use five fields, like \"0 3 * * *\", or a name, like @daily", a.Schedule)
	case !accountName.MatchString(a.User):
		return fmt.Errorf("invalid user name: %q", a.User)
	case a.Run == "" || strings.ContainsAny(a.Run, "\n\r"):
		return errors.New("`run` must be a command in a single line; for more, send a script with copy")
	}
	// For cron, a % is a line break.
	line := fmt.Sprintf("%s %s %s\n", a.Schedule, a.User, strings.ReplaceAll(a.Run, "%", `\%`))
	out.Copy = &proto.Copy{To: path, SHA256: b.keep(made([]byte("# Made by capiops.\n" + line))), Needs: []string{"cron", "crond"},
		Attributes: proto.Attributes{Mode: 0o600, Owner: "0", Group: "0"}}
	return nil
}

type hostnameArgs struct {
	Name string `yaml:"name" help:"The name of the host. Required."`
}

var machineName = regexp.MustCompile(`^[a-zA-Z0-9]([a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?(\.[a-zA-Z0-9]([a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?)*$`)

func buildHostname(_ *builder, n yaml.Node, sc scope, out *proto.Step) error {
	var a hostnameArgs
	if err := decodeArgs(n, &a.Name, &a); err != nil {
		return err
	}
	if err := expandAll(sc, &a.Name); err != nil {
		return err
	}
	if len(a.Name) > 64 || !machineName.MatchString(a.Name) {
		return fmt.Errorf("invalid host name: %q", a.Name)
	}
	name(out, a.Name)
	out.Hostname = &proto.Hostname{Name: a.Name}
	return nil
}

type hostArgs struct {
	Name    string `yaml:"name" help:"The name of the host in the project. Required."`
	Address string `yaml:"address" help:"IP or domain. Without it, the name is used."`
	User    string `yaml:"user" help:"SSH user."`
	Port    string `yaml:"port" help:"SSH port, if it is not 22."`
	Key     string `yaml:"key" help:"SSH key file, relative to the project or with ~/."`
	Access  string `yaml:"access" ref:"access" help:"The credential of the vault to get in with, by its name."`
	Groups  List   `yaml:"groups" ref:"group" help:"Groups that it belongs to."`
	Trust   bool   `yaml:"trust" values:"true" help:"Trusts the identity that it shows the first time, without a person looking at it. Only for a host that was created just now, in a network that is yours."`
	State   string `yaml:"state" values:"present,absent" help:"Whether the project has it. Required."`
}

func buildHost(b *builder, n yaml.Node, sc scope, out *proto.Step) error {
	var a hostArgs
	if err := options(n, &a, "host: { name: web1, address: 192.0.2.10, state: present }"); err != nil {
		return err
	}
	if b.project.Confined {
		return errors.New("only an admin puts hosts in the project, or takes them out")
	}
	if err := expandAll(sc, &a.Name, &a.Address, &a.User, &a.Port, &a.Key, &a.Access, &a.State); err != nil {
		return err
	}
	for i := range a.Groups {
		if err := expandAll(sc, &a.Groups[i]); err != nil {
			return err
		}
	}
	if !hostName.MatchString(a.Name) || a.Name == "all" {
		return fmt.Errorf("%q is not a valid host name: use letters, numbers, - and _, like web1", a.Name)
	}
	if err := checkState(a.State, "present", "absent"); err != nil {
		return err
	}
	name(out, a.Name)
	out.Host = &proto.Host{Name: a.Name, Absent: a.State == "absent"}
	if out.Host.Absent {
		return nil
	}
	port := 0
	if a.Port != "" {
		var err error
		if port, err = strconv.Atoi(a.Port); err != nil || port < 1 || port > 65535 {
			return errors.New("the port goes from 1 to 65535")
		}
	}
	a.Address = cmp.Or(a.Address, a.Name)
	if err := CheckAddress(a.Address, a.User); err != nil {
		return err
	}
	if a.Access != "" && !varName.MatchString(a.Access) {
		return fmt.Errorf("access: %q is not the name of a credential of the vault", a.Access)
	}
	if a.Access != "" && a.Key != "" {
		return errors.New("give `access` or `key`, and not both")
	}
	for _, g := range a.Groups {
		if !hostName.MatchString(g) || g == "all" {
			return fmt.Errorf("%q is not a valid name of a group", g)
		}
	}
	out.Host.Address, out.Host.User, out.Host.Port, out.Host.Key, out.Host.Access, out.Host.Groups, out.Host.Trust = a.Address, a.User, port, a.Key, a.Access, a.Groups, a.Trust
	return nil
}

type waitArgs struct {
	Port    string `yaml:"port" help:"Until something answers in this port."`
	Address string `yaml:"address" help:"Where the port is. Default: the host itself."`
	URL     string `yaml:"url" help:"Until this address answers without an error."`
	Path    string `yaml:"path" help:"Until this path exists on the host."`
	Timeout string `yaml:"timeout" help:"Seconds to wait before giving up. Default: 60."`
}

func buildWait(_ *builder, n yaml.Node, sc scope, out *proto.Step) (err error) {
	var a waitArgs
	if err := options(n, &a, "wait: { port: 80 }"); err != nil {
		return err
	}
	if err := expandAll(sc, &a.Port, &a.Address, &a.URL, &a.Path, &a.Timeout); err != nil {
		return err
	}
	w := &proto.Wait{Address: a.Address, URL: a.URL, Path: a.Path, Seconds: 60}
	given := 0
	for _, v := range []string{a.Port, a.URL, a.Path} {
		if v != "" {
			given++
		}
	}
	if given != 1 {
		return errors.New("use one of `port`, `url` or `path`")
	}
	if a.Timeout != "" {
		if w.Seconds, err = strconv.Atoi(a.Timeout); err != nil || w.Seconds < 1 {
			return fmt.Errorf("invalid `timeout`: %q", a.Timeout)
		}
	}
	switch {
	case a.Port != "":
		if w.Port, err = strconv.Atoi(a.Port); err != nil || w.Port < 1 || w.Port > 65535 {
			return fmt.Errorf("invalid `port`: %q", a.Port)
		}
		if w.Address == "" {
			w.Address = "127.0.0.1"
		}
		name(out, "port "+a.Port)
	case a.URL != "":
		if err := checkURL(a.URL); err != nil {
			return err
		}
		name(out, a.URL)
	default:
		if w.Path, err = fullPath("path", a.Path); err != nil {
			return err
		}
		name(out, w.Path)
	}
	out.Wait = w
	return nil
}
