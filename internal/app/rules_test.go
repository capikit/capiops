package app

import (
	"reflect"
	"slices"
	"testing"
)

// What has no rule would stop the program the first time that somebody used it.
func TestEveryMethodHasARule(t *testing.T) {
	// Not methods of API: a terminal in a host, and two that need no project.
	known := []string{"Shell", "CommonModules", "CommonTemplates"}
	api := reflect.TypeFor[API]()
	for i := range api.NumMethod() {
		name := api.Method(i).Name
		known = append(known, name)
		if r, ok := rules[name]; !ok {
			t.Errorf("%s is not in rules.go", name)
		} else if r.Least != Anyone && r.Least != Keeper && !slices.Contains(Roles, r.Least) {
			t.Errorf("%s needs the role %q, that does not exist", name, r.Least)
		}
	}
	for name := range rules {
		if !slices.Contains(known, name) {
			t.Errorf("rules.go has %s, and API does not", name)
		}
	}
}

// Each method looks at its own rule, whoever calls it: who can do nothing gets
// nothing, also without a door in the middle.
func TestNobodyGetsPast(t *testing.T) {
	h, err := OpenHome(t.TempDir(), "")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = h.Close() })
	if err := h.CreateProject(t.Context(), "p", ""); err != nil {
		t.Fatal(err)
	}
	h.Central = true
	api := reflect.TypeFor[API]()
	nobody, looks := h.For(By{}), h.For(By{Who: Who{Owner: true, ReadOnly: true}})
	for i := range api.NumMethod() {
		name := api.Method(i).Name
		rule := rules[name]
		call := func(s *Service) string {
			m := reflect.ValueOf(s).MethodByName(name)
			in := []reflect.Value{reflect.ValueOf(t.Context())}
			for j := 1; j < m.Type().NumIn(); j++ {
				x := reflect.Zero(m.Type().In(j))
				if j == 1 && x.Kind() == reflect.String {
					x = reflect.ValueOf("p")
				}
				in = append(in, x)
			}
			out := m.Call(in)
			err, _ := out[len(out)-1].Interface().(error)
			return CodeOf(err)
		}
		if got := call(nobody); rule.Least != Anyone && got != "forbidden" && got != CodeMissing {
			t.Errorf("%s for nobody: %q", name, got)
		}
		if got := call(looks); !rule.Reads && got != "read_only" {
			t.Errorf("%s with a key that only reads: %q", name, got)
		}
	}
}
