package project

import (
	"strings"
	"testing"
)

func TestSelectHere(t *testing.T) {
	names := func(p *Project, targets ...string) string {
		all, err := p.Select(targets)
		if err != nil {
			return err.Error()
		}
		var out []string
		for _, h := range all {
			out = append(out, h.Name+map[bool]string{true: "!"}[h.Here])
		}
		return strings.Join(out, " ")
	}
	open := func(text string) *Project {
		p, err := Load(write(t, map[string]string{HostsFile: text}))
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	p := open("hosts: {a: {groups: [web]}, b: }")
	for targets, want := range map[string]string{"here": "here!", "all": "a b", "web here": "a here!", "here here": "here!", "web+here": `unknown host or group "here"`} {
		if got := names(p, strings.Fields(targets)...); got != want {
			t.Errorf("%s: %s", targets, got)
		}
	}
	if got := names(open("hosts:\n"), "here"); got != "here!" {
		t.Error(got)
	}
	// A project that already had the name goes on as it was.
	if got := names(open("hosts: {here: }"), "here"); got != "here" {
		t.Error(got)
	}
	if got := names(open("hosts: {a: {groups: [here]}}"), "here"); got != "a" {
		t.Error(got)
	}
}
