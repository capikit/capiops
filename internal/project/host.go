package project

import (
	"fmt"
	"slices"
	"strings"

	"github.com/capikit/capiops/internal/data"
)

// HostValue is one of ${{ host.name }}: what every task knows about its host.
type HostValue struct {
	Name string
	Help string
	Read bool // on the host, at the start of each run
}

var HostValues = []HostValue{
	{"name", "The name of the host in hosts.yaml.", false},
	{"address", "The address of the host in hosts.yaml.", false},
	{"groups", "The groups of the host, as a list.", false},
	{"os", "The system, like ubuntu, debian or rocky.", true},
	{"os_version", "The version of the system, like 24.04.", true},
	{"kernel", "The version of the kernel.", true},
	{"arch", "The processor: amd64 or arm64.", true},
	{"cpus", "How many processors there are.", true},
	{"memory_mb", "All the memory, in MB.", true},
	{"disk_mb", "The size of the disk of /, in MB.", true},
	{"disk_free_mb", "What is free in the disk of /, in MB.", true},
}

// The first word of a name says where the value comes from. One without any of
// these is of who wrote the project.
const (
	ofHost  = "host."
	ofSaved = "saved."
)

var reserved = map[string]string{
	"host":  "what is of the host, like ${{ host.name }}",
	"saved": "what a step saved, like ${{ saved.version }}",
	"vault": "the secrets, like ${{ vault.password }}",
}

// CheckName is CheckVar for a name that someone gives to a variable.
func CheckName(name string) error {
	if slices.Contains(words, name) {
		return fmt.Errorf("a variable cannot have the name %q, which is a word of the conditions and loops: choose another one", name)
	}
	if what, ok := reserved[name]; ok {
		return fmt.Errorf("a variable cannot have the name %q, which is for %s: choose another one", name, what)
	}
	return CheckVar(name)
}

// about is what is known of a host before connecting.
func about(name, address string, groups []string) Vars {
	return Vars{ofHost + "name": name, ofHost + "address": address, ofHost + "groups": data.JSON(append([]string{}, groups...))}
}

// readings are the values of the host that only a run knows, each in its place.
func readings() map[string]string {
	out := map[string]string{}
	for _, v := range HostValues {
		if v.Read {
			out[ofHost+v.Name] = ofHost + v.Name
		}
	}
	return out
}

// unknown says what is wrong with a name that does not exist.
func (sc scope) unknown(name string) error {
	why := func(format string, args ...any) error {
		return fmt.Errorf("unknown variable ${{ %s }}: %s", name, fmt.Sprintf(format, args...))
	}
	first := root(name)
	switch {
	case name == "host":
		return why("the name of the host is ${{ host.name }}")
	case first == "host":
		var all []string
		for _, v := range HostValues {
			all = append(all, v.Name)
		}
		return why("a host has %s", strings.Join(slices.Sorted(slices.Values(all)), ", "))
	case name == "saved":
		return why("say which one, like ${{ saved.version }}")
	case first == "saved":
		if sc.caller != nil && sc.caller.has(ofSaved+root(name[len(ofSaved):])) {
			return why("a task only sees what its own steps saved. The step that calls this one has to give it, in `vars`")
		}
		return why("no step before this one has `save_as: %s`", root(name[len(ofSaved):]))
	case sc.has(ofSaved + first):
		return why("what a step saved is ${{ %s%s }}", ofSaved, name)
	}
	if sc.caller != nil {
		if theirs, _ := sc.caller.base(name); theirs != "" || sc.caller.has(ofSaved+first) {
			return why("the one of the task that called this has to be given. Write `%s:` in the `vars` of this task, and its value in the step that calls it", first)
		}
	}
	return fmt.Errorf("unknown variable ${{ %s }}", name)
}
