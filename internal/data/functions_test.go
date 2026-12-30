package data

import (
	"strings"
	"testing"
)

func TestApply(t *testing.T) {
	c := func(name string, args ...string) Call { return Call{name, args} }
	for _, x := range []struct {
		v     string
		calls []Call
		want  string
	}{
		{"", []Call{c("default", "a")}, "a"},
		{"b", []Call{c("default", "a")}, "b"},
		{"São", []Call{c("upper")}, "SÃO"},
		{" Ab\n", []Call{c("trim"), c("lower")}, "ab"},
		{"a.b.c", []Call{c("replace", ".", "-")}, "a-b-c"},
		{"a,b", []Call{c("split", ","), c("last")}, "b"},
		{"", []Call{c("split", ","), c("count")}, "0"},
		{"[80,443]", []Call{c("join", ", ")}, "80, 443"},
		{"[]", []Call{c("first")}, ""},
		{"x\n\ny\n", []Call{c("count")}, "2"},
		{`["10","9","1.5"]`, []Call{c("sort"), c("join", " ")}, "1.5 9 10"},
		{`["b","10","a","9"]`, []Call{c("sort"), c("join", " ")}, "10 9 a b"},
		{`[1,2,1]`, []Call{c("unique")}, "[1,2]"},
		{`["a,b"]`, []Call{c("first"), c("split", ",")}, `["a","b"]`},
	} {
		if got, err := Apply(x.v, x.calls); err != nil || got != x.want {
			t.Errorf("%q %v: %q %v", x.v, x.calls, got, err)
		}
	}
	for _, x := range []struct {
		v    string
		call Call
		said string
	}{
		{"[1]", c("upper"), "it is for a text"},
		{"{}", c("count"), "this is a group"},
		{`[{"a":1}]`, c("join", ","), "simple values"},
		{"a", c("replace", "", "b"), "look for"},
		{"a", c("join"), `written like join(", ")`},
		{"a", c("title"), `no function "title". There are default, upper`},
	} {
		if _, err := Apply(x.v, []Call{x.call}); err == nil || !strings.Contains(err.Error(), x.said) {
			t.Errorf("%q %v: %v", x.v, x.call, err)
		}
	}
}
