package project

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/capikit/capiops/internal/secret"
)

var credentials = []secret.About{
	{Name: "production", Kind: secret.SSHKey, Public: map[string]string{"public_key": "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIHj"}, Has: []string{"private_key"}},
	{Name: "database", Kind: secret.Login, Public: map[string]string{"user": "ana"}, Has: []string{"password"}},
	{Name: "s", Kind: secret.Text, Has: []string{"value"}},
}

// A credential and a key with its passwords never mix, and the nearest one wins
// whole. The rest, as the user, is joined as always.
func TestAccessOfTheNearest(t *testing.T) {
	dir := write(t, map[string]string{HostsFile: `
defaults: {access: production, user: deploy, sudo_password: "${{ vault.database.password }}"}
groups:
  old: {key: ~/.ssh/old, key_password: "${{ vault.s }}"}
  new: {access: database, port: 2222}
hosts:
  plain:
  own: {access: database, user: root}
  typed: {password: "${{ vault.s }}"}
  in_old: {groups: [old]}
  back: {groups: [old], access: production}
  in_new: {groups: [new]}
`})
	p, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]string{
		"plain": "production deploy 0    database.password", "own": "database root 0    database.password",
		"typed": " deploy 0  s  database.password", "in_old": " deploy 0 ~/.ssh/old  s database.password",
		"back": "production deploy 0    database.password", "in_new": "database deploy 2222    database.password",
	} {
		h := p.Hosts[name]
		if got := fmt.Sprint(h.Credential, " ", h.User, " ", h.Port, " ", h.Key, " ", h.Password, " ", h.KeyPassword, " ", h.SudoPassword); got != want {
			t.Errorf("%s: %q, and not %q", name, got, want)
		}
	}
}

func TestAccessProblems(t *testing.T) {
	dir := write(t, map[string]string{HostsFile: "hosts: {a: }"})
	for _, x := range []struct {
		name, text string
		line       int
		want       string
	}{
		{HostsFile, "defaults:\n  access: production\nhosts:\n  a:\n  b: {access: database}\n", 0, ""},
		{HostsFile, "defaults:\n  user: x\n  access: nope\nhosts:\n  a:\n", 3, "`cops vault set nope --kind ssh_key --generate`"},
		{HostsFile, "hosts:\n  a:\n    access: s\n", 3, "of the kind text"},
		{HostsFile, "hosts:\n  a:\n    access: production\n    key: ~/.ssh/x\n", 0, "leave only `access`"},
		{HostsFile, "groups:\n  web:\n    access: production\n    password: ${{ vault.s }}\nhosts:\n  a:\n", 0, "leave only `access`"},
		{HostsFile, "hosts:\n  a:\n    access: ${{ vault.production }}\n", 3, "takes only the name"},
		{HostsFile, "hosts:\n  a:\n    sudo_password: ${{ vault.database }}\n", 3, "${{ vault.database.password }}"},
		{HostsFile, "hosts:\n  a:\n    sudo_password: ${{ vault.database.password }}\n", 0, ""},
		{"tasks/t.yaml", "- name: t\n  hosts: a\n  steps:\n    - run: echo ${{ vault.database.user }} ${{ vault.production.public_key }}\n", 0, ""},
		{"tasks/t.yaml", "- name: t\n  hosts: a\n  vars: {k: '${{ vault.s }}'}\n  steps:\n    - user:\n        name: ana\n        state: present\n        ssh_keys:\n          - ${{ vault.production.public_key }}\n          - ${{ vault.s }}\n          - ${{ k }}\n", 0, ""},
		{"tasks/t.yaml", "- name: t\n  hosts: a\n  steps:\n    - user: {name: ana, state: present, ssh_keys: x}\n", 4, "file x not found"},
		{"tasks/t.yaml", "- name: t\n  hosts: a\n  steps:\n    - run: echo ${{ vault.production.private_key }}\n", 4, "not for tasks"},
		{"tasks/t.yaml", "- name: t\n  hosts: a\n  steps:\n    - run: echo ${{ vault.database.token }}\n", 4, "${{ vault.database.password }}"},
		{"tasks/t.yaml", "- name: t\n  hosts: a\n  steps:\n    - host: {name: b, address: x, access: production, key: k, state: present}\n", 4, "not both"},
		{"tasks/t.yaml", "- name: t\n  hosts: a\n  steps:\n    - host: {name: b, address: x, access: nope, state: present}\n", 4, "`cops vault set nope --kind ssh_key --generate`"},
	} {
		got := Problems(dir, x.name, x.text, credentials)
		switch {
		case x.want == "" && len(got) == 0:
		case x.want != "" && len(got) > 0 && strings.Contains(got[0].Message, x.want) && (x.line == 0 || got[0].Line == x.line):
		default:
			t.Errorf("%q: %+v", x.text, got)
		}
	}
}

func TestSecretUses(t *testing.T) {
	dir := write(t, map[string]string{
		HostsFile:           "defaults:\n  access: production\nvars: {a: '${{ vault.all }}'}\ngroups:\n  web:\n    access: database\nhosts:\n  a:\n    sudo_password: ${{ vault.database.password }}\n    vars: {b: '${{ vault.s }}'}\n",
		"hosts/more.yaml":   "hosts:\n  b: {access: production}\n",
		"tasks/site.yaml":   "- name: first\n  hosts: a\n  steps:\n    - run: echo ${{ vault.s }}\n- name: second\n  hosts: a\n  steps:\n    - host:\n        name: c\n        address: x\n        access: production\n        state: present\n",
		"files/app/a.conf":  "x\npassword=${{ vault.file }}\n",
		"files/plain.conf":  "vault.nothing ${ vault.no }\n",
		"tasks/broken.yaml": "- name: [\n  run: ${{ vault.broken }}\n",
	})
	got := map[string][]string{}
	for _, u := range (&Project{Dir: dir}).SecretUses() {
		got[u.Secret] = append(got[u.Secret], fmt.Sprintf("%s:%d %s", u, u.Line, u.As))
	}
	for name, want := range map[string][]string{
		"production": {"defaults (hosts.yaml):2 access", "host b (hosts/more.yaml):2 access", "task second (tasks/site.yaml):11 access"},
		"database":   {"group web (hosts.yaml):6 access", "host a (hosts.yaml):9 value"},
		"s":          {"host a (hosts.yaml):10 value", "task first (tasks/site.yaml):4 value"},
		"all":        {"vars (hosts.yaml):3 value"}, "file": {"file (files/app/a.conf):2 value"}, "nothing": nil, "no": nil,
	} {
		if slices.Sort(got[name]); !slices.Equal(got[name], want) {
			t.Errorf("%s: %q", name, got[name])
		}
	}
	if len(got["broken"]) != 1 {
		t.Errorf("a file in the middle of a change: %q", got["broken"])
	}
	// One that cannot be read as YAML does not hide what it uses.
	if u := usesIn(HostsFile, true, "hosts:\n  a: {access: production\n  b: [\n"); len(u) != 1 || u[0].Secret != "production" || u[0].Line != 2 {
		t.Errorf("%+v", u)
	}
}
