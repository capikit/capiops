package project

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/capikit/capiops/internal/config"
)

func TestHostFiles(t *testing.T) {
	out := write(t, map[string]string{"hosts/far.yaml": "hosts: {far: {key: id}}"})
	dir := write(t, map[string]string{
		HostsFile:            "defaults: {user: ana, key: mine}\ngroups: {web: {port: 2200}}\nhosts: {a: }",
		"hosts/b.yaml":       "hosts: {b: {groups: [web], address: 192.0.2.2}}",
		"hosts/deep/c.yaml":  "hosts:\n  c:\n  d: {groups: [made]}\n",
		"hosts/.hidden.yaml": "hosts: {no: }",
		"hosts/readme.md":    "no",
		config.File:          "host_dirs: [" + out + "/hosts, hosts/deep]\n",
	})
	p, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	for name, file := range map[string]string{"a": HostsFile, "b": "hosts/b.yaml", "c": "hosts/deep/c.yaml", "d": "hosts/deep/c.yaml", "far": out + "/hosts/far.yaml"} {
		if h := p.Hosts[name]; h == nil || h.File != file || h.User != "ana" {
			t.Errorf("%s: %+v", name, h)
		}
	}
	if len(p.Hosts) != 5 || p.Hosts["b"].Port != 2200 {
		t.Errorf("%+v", p.Hosts)
	}
	// A key is next to the file that says it.
	if p.Hosts["far"].Key != out+"/id" || p.Hosts["b"].Key != dir+"/mine" {
		t.Error(p.Hosts["far"].Key, p.Hosts["b"].Key)
	}
	if all := p.Files(); strings.Join(all, " ") != "hosts.yaml config.yaml "+out+"/hosts/far.yaml hosts/b.yaml hosts/deep/c.yaml" {
		t.Error(all)
	}
	if text, _, err := ReadText(dir, out+"/hosts/far.yaml"); err != nil || !strings.Contains(text, "far") {
		t.Error(text, err)
	}
}

func TestHostFilesRefused(t *testing.T) {
	for text, want := range map[string]string{
		"hosts: {a: }":                 `hosts/x.yaml: the host "a" is also in hosts.yaml`,
		"vars: {x: 1}\nhosts: {b: }":   "hosts/x.yaml: only `hosts:` goes here",
		"groups: {x: }":                "hosts/x.yaml: only `hosts:` goes here",
		"defaults: {user: x}":          "hosts/x.yaml: only `hosts:` goes here",
		"hosts: {web: }":               `hosts/x.yaml: "web" is the name of both a group and a host`,
		"hosts: {b: {password: open}}": "hosts/x.yaml: line 1: do not write the password here",
		"host: {b: }":                  "hosts/x.yaml: ",
	} {
		dir := write(t, map[string]string{HostsFile: "groups: {web: }\nhosts: {a: }"})
		if _, _, err := WriteText(dir, "hosts/x.yaml", text, ""); err == nil || !strings.HasPrefix(err.Error(), want) {
			t.Errorf("%s: %v", text, err)
		}
		if got := Problems(dir, "hosts/x.yaml", text, nil); len(got) != 1 || got[0].File != "hosts/x.yaml" {
			t.Errorf("%s: %+v", text, got)
		}
		// Written by hand, it is said once, and in its place.
		if err := os.MkdirAll(dir+"/hosts", 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(dir+"/hosts/x.yaml", []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := Load(dir); err == nil {
			t.Errorf("%s: loaded", text)
		}
		if got := Problems(dir, HostsFile, "groups: {web: }\nhosts: {a: }", nil); len(got) != 0 {
			t.Errorf("%s: %+v", text, got)
		}
	}
	// Without a directory, all would be fewer hosts.
	dir := write(t, map[string]string{HostsFile: "hosts: {a: }", config.File: "host_dirs: [gone]\nmodule_dirs: [none]\n"})
	if _, err := Load(dir); err == nil || err.Error() != "host_dirs: there is no directory "+dir+"/gone" {
		t.Error(err)
	}
	if got := Problems(dir, config.File, "host_dirs: [gone]\nmodule_dirs: [none]\n", nil); len(got) != 2 || got[0].Line != 1 || got[1].Line != 2 {
		t.Errorf("%+v", got)
	}
	for _, name := range []string{"hosts/../x.yaml", "hosts/.x.yaml", "/etc/x.yaml", "hosts/x.yml"} {
		if Editable(dir, name) == nil {
			t.Error(name)
		}
	}
}

func TestAddHostElsewhere(t *testing.T) {
	dir := write(t, map[string]string{HostsFile: "hosts: {a: }", "hosts/b.yaml": "hosts: {b: {groups: [web]}}"})
	if _, err := AddHost(dir, "hosts:\n  a:\n", HostEntry{Name: "b", Address: "x"}); err == nil || err.Error() != `there is already a host "b", in hosts/b.yaml` {
		t.Error(err)
	}
	if text, err := AddHost(dir, "hosts:\n  a:\n", HostEntry{Name: "c", Address: "x", Groups: []string{"web"}}); err != nil {
		t.Error(text, err)
	}
}

func TestModuleDirs(t *testing.T) {
	mod := func(name string) string { return "module: " + name + "\nrun: go\n" }
	out := write(t, map[string]string{"shared/far/module.yaml": mod("far"), "shared/far/go": "#!/bin/sh\n", "shared/both/module.yaml": mod("both"), "shared/both/go": "#!/bin/sh\n"})
	dir := write(t, map[string]string{
		HostsFile: "hosts: {a: }", config.File: "module_dirs: " + out + "/shared\n",
		"modules/near/module.yaml": mod("near"), "modules/near/go": "#!/bin/sh\n",
		"modules/both/module.yaml": mod("both"), "modules/both/go": "#!/bin/sh\n",
	})
	p, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(p.Modules(), " "); got != "both far near" {
		t.Error(got)
	}
	try := func(module string) error {
		all, err := parseTasks("tasks/t.yaml", []byte("- name: t\n  hosts: a\n  steps:\n    - module."+module+": {}\n"))
		if err != nil {
			t.Fatal(err)
		}
		return p.tries(all[0])
	}
	if err := try("near"); err != nil {
		t.Error(err)
	}
	if err := try("far"); err != nil {
		t.Error(err)
	}
	if err := try("both"); err == nil || !strings.Contains(err.Error(), "more than one module \"both\": in modules/both and in "+out+"/shared/both") {
		t.Error(err)
	}
	// An approval is also about its files, wherever they are.
	var used []string
	for _, u := range p.Used() {
		used = append(used, u.File)
	}
	if got := strings.Join(used, " "); !strings.Contains(got, out+"/shared/far/go") || !strings.Contains(got, "modules/near/go") {
		t.Error(got)
	}
	name := filepath.Join(out, "shared/far/module.yaml")
	if !IsModule(dir, name) || IsModule(dir, "/etc/x/module.yaml") || len(Problems(dir, name, "module: x\nrun: go\n", nil)) != 1 {
		t.Error(name)
	}
}

func TestHostStep(t *testing.T) {
	p, err := Load(write(t, map[string]string{HostsFile: "hosts: {a: }"}))
	if err != nil {
		t.Fatal(err)
	}
	try := func(options string) error {
		all, err := parseTasks("tasks/t.yaml", []byte("- name: t\n  hosts: a\n  steps:\n    - host: "+options+"\n"))
		if err != nil {
			return err
		}
		return p.tries(all[0])
	}
	for options, want := range map[string]string{
		"{name: b, address: 192.0.2.1, groups: [web], state: present}": "",
		"{name: b, state: absent}":                                     "",
		"{name: b}":                                                    "missing `state`",
		"{name: all, state: present}":                                  "not a valid host name",
		"{name: ../b, state: absent}":                                  "not a valid host name",
		"{name: b, address: -oProxyCommand=x, state: present}":         "is not an address",
		"{name: b, user: -x, state: present}":                          "is not the name of a user",
		"{name: b, port: 99999, state: present}":                       "the port goes from",
		"{name: b, groups: [\"a, b]\"], state: present}":               "not a valid name of a group",
		"{name: b, password: x, state: present}":                       "password",
	} {
		if err := try(options); (err == nil) != (want == "") || err != nil && !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v", options, err)
		}
	}
	p.Confined = true
	if err := try("{name: b, state: present}"); err == nil || !strings.Contains(err.Error(), "only an admin") {
		t.Error(err)
	}
}
