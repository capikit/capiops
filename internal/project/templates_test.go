package project

import (
	"strings"
	"testing"

	"github.com/capikit/capiops/templates"
)

// Each one that comes with capiops has to work as it is.
func TestReadyTemplates(t *testing.T) {
	p, err := Load(write(t, map[string]string{HostsFile: "hosts: {a: }"}))
	if err != nil {
		t.Fatal(err)
	}
	files, _ := templates.Files.ReadDir(".")
	all := p.Templates()
	if len(all) != len(files) || len(all) < 6 {
		t.Errorf("%d templates of %d files", len(all), len(files))
	}
	for _, x := range all {
		if x.Error != "" || x.Mine || x.Description == "" {
			t.Errorf("%+v", x)
		}
		text, err := p.FromTemplate(x.Name, "my shop")
		if err != nil {
			t.Error(err)
			continue
		}
		file := "tasks/shop.yaml"
		if got := Problems(p.Dir, file, text, nil); len(got) != 0 {
			t.Errorf("%s: %+v", x.Name, got)
		}
		made, err := parseTasks(file, []byte(text))
		if err != nil || len(made) != 1 || made[0].Name != "my shop" {
			t.Errorf("%s: %v %v", x.Name, made, err)
			continue
		}
		if !named(text, made[0].Steps) {
			t.Errorf("%s: each step has its name first, and then its module", x.Name)
		}
		given := Vars{}
		for _, k := range made[0].Needs() {
			given[k] = "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAA x"
		}
		if _, err := p.Build(made[0], p.Hosts["a"], given, nil, true); err != nil {
			t.Errorf("%s: %v", x.Name, err)
		}
	}
}

func TestOwnTemplates(t *testing.T) {
	const mine = "# keep\n- description: Mine\n  name: nginx   # why\n  steps: [{run: id}]\n- name: other\n  steps: [{run: id}]\n"
	p, err := Load(write(t, map[string]string{
		HostsFile:              "hosts: {a: }",
		"templates/nginx.yaml": mine,
		"templates/bad.yaml":   "- name: x\n",
		"templates/.no.yaml":   mine,
		"templates/user.yaml":  "",
		"tasks/n.yaml":         "- name: nginx\n  steps: [{run: id}]\n",
	}))
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]Template{}
	for _, x := range p.Templates() {
		seen[x.Name] = x
	}
	if n := seen["nginx"]; !n.Mine || n.Description != "Mine" || seen["docker"].Mine || seen["user"].Mine || seen["user"].Error != "" || seen["bad"].Error == "" || seen[".no"].Name != "" {
		t.Errorf("%+v", seen)
	}
	for as, want := range map[string]string{
		"shop": "name: shop # why", "yes": `name: "yes" # why`, "a: b": "name: 'a: b' # why",
	} {
		text, err := p.FromTemplate("nginx", as)
		if err != nil || text != strings.Replace(mine, "name: nginx   # why", want, 1) {
			t.Errorf("%s: %v\n%s", as, err, text)
		}
	}
	if text, err := p.FromTemplate("nginx", ""); err != nil || text != mine {
		t.Error(text, err)
	}
	for name, want := range map[string]string{"bad": "has no steps", "nope": "known: backup, bad, docker"} {
		if _, err := p.FromTemplate(name, "x"); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v", name, err)
		}
	}
	// The name of a template can also be the one of a task.
	if got := Problems(p.Dir, "templates/nginx.yaml", mine, nil); len(got) != 0 {
		t.Errorf("%+v", got)
	}
	if got := strings.Join(p.Files(), " "); !strings.Contains(got, "templates/bad.yaml") || strings.Contains(got, "docker") {
		t.Error(got)
	}
}
