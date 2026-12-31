package project

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/capikit/capiops/internal/config"
)

// The hosts are in hosts.yaml and, for who wants more files, in the ones of
// hosts/ and of the directories of the settings. What is for many hosts is only
// in hosts.yaml, so that there is one place to look at.

var hostFile = regexp.MustCompile(`^hosts/([^./\\][^/\\]*/)*[^./\\][^/\\]*\.yaml$`)

// HostDirs are the directories with hosts: the one of the project, and then the
// ones of the settings.
func HostDirs(dir string) []string { return dirs(dir, "hosts", config.HostDirs) }

// HostFile is the one of a host alone, in hosts/.
func HostFile(name string) string { return "hosts/" + name + ".yaml" }

// IsHosts says whether a name is of a file of hosts.
func IsHosts(dir, name string) bool {
	return name == HostsFile || hostFile.MatchString(name) || hostDirOf(dir, name) != ""
}

func hostDirOf(dir, name string) string { return dirOf(HostDirs(dir)[1:], name) }

// hostsText is a file of hosts, with its name as in IsHosts.
type hostsText struct {
	name string
	text []byte
}

// hostSources are all of them, hosts.yaml first. One that cannot be read is an
// error, and so is a directory that is not there: without them, `all` would
// be fewer hosts and nobody would know.
func hostSources(dir string) ([]hostsText, error) {
	var out []hostsText
	seen := map[string]bool{}
	main := filepath.Join(dir, HostsFile)
	switch text, err := os.ReadFile(main); {
	case err == nil:
		out = append(out, hostsText{HostsFile, text})
		if real, err := filepath.EvalSymlinks(main); err == nil {
			seen[real] = true
		}
	case !os.IsNotExist(err): // no servers yet
		return nil, err
	}
	all := HostDirs(dir)
	for _, d := range all[1:] {
		if !isDir(d) {
			return nil, noDir(config.HostDirs, d)
		}
	}
	err := yamlIn(dir, all, hostFile, seen, func(file string, text []byte, err error) error {
		out = append(out, hostsText{file, text})
		return err
	})
	return out, err
}

// HostFiles are the names of the files of hosts, hosts.yaml first.
func HostFiles(dir string) (out []string) {
	all, _ := hostSources(dir)
	for _, s := range all {
		out = append(out, s.name)
	}
	return out
}

// ParseHosts is Load as if one of the files of hosts had this text. An empty one
// is as if it was not there.
func ParseHosts(dir, name string, text []byte) (*Project, error) {
	all, err := hostSources(dir)
	if err != nil {
		return nil, err
	}
	if i := slices.IndexFunc(all, func(s hostsText) bool { return s.name == name }); i >= 0 {
		all[i].text = text
	} else {
		all = append(all, hostsText{name, text})
	}
	return parse(dir, all)
}

// RemoveHosts deletes a file of hosts that is still as the mark says.
func RemoveHosts(dir, name, mark string) error {
	if name == HostsFile || !IsHosts(dir, name) {
		return fmt.Errorf("%s is not a file that can be deleted here", name)
	}
	return replacing(dir, name, mark, func(root *os.Root, inside string) error { return root.Remove(inside) })
}

// readHosts joins the files. A host is in only one of them.
func readHosts(all []hostsText) (raw hostsDoc, err error) {
	for _, s := range all {
		var one hostsDoc
		if err := decode(s.name, s.text, &one); err != nil {
			return raw, err
		}
		if s.name == HostsFile {
			raw.Defaults, raw.Vars, raw.Groups = one.Defaults, one.Vars, one.Groups
		} else if one.Defaults != (Access{}) || one.Vars != nil || one.Groups != nil {
			return raw, fmt.Errorf("%s: only `hosts:` goes here. What is for many of them, like defaults, vars and groups, goes in %s", s.name, HostsFile)
		}
		if raw.Hosts == nil {
			raw.Hosts = map[string]*Host{}
		}
		for name, h := range one.Hosts {
			if was := raw.Hosts[name]; was != nil {
				return raw, fmt.Errorf("%s: the host %q is also in %s: leave it in only one of them", s.name, name, was.File)
			}
			if h == nil { // "vps:" alone is a name of ~/.ssh/config
				h = &Host{}
			}
			h.File = s.name
			raw.Hosts[name] = h
		}
	}
	return raw, nil
}

const madeByTask = "# Written by the step `host` of a task, that also changes and deletes it.\n"

// MadeByTask says whether a file of hosts is of the step, and not of a person.
func MadeByTask(text string) bool { return strings.HasPrefix(text, madeByTask) }

// HostText is a file with one host.
func HostText(e HostEntry) string {
	return madeByTask + "hosts:\n" + strings.Join(e.lines("  "), "\n") + "\n"
}
