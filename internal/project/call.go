package project

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/capikit/capiops/internal/data"
	"github.com/capikit/capiops/internal/proto"
	"go.yaml.in/yaml/v3"
)

// A task can use another one as a step. There is nothing else to organize the
// steps with: no other kind of file, no special directories.

type taskArgs struct {
	Name string `yaml:"name" ref:"task" help:"The name of a task of the project. Required."`
	Vars Vars   `yaml:"vars" help:"Values for the variables that it has in its own vars. It does not see any other of this task."`
}

var errNoTask = errors.New("say which task, like `task: install nginx`")

func buildTask(b *builder, n yaml.Node, sc scope, out *proto.Step) error {
	var a taskArgs
	if n.Tag == "!!null" {
		return errNoTask
	}
	if err := decodeArgs(n, &a.Name, &a); err != nil {
		return err
	}
	name, remote, err := sc.tracked(a.Name)
	if _, late := isLate(err); late || remote {
		return errors.New("a value saved from a host cannot choose a task")
	}
	if err != nil {
		return err
	}
	if name == "" {
		return errNoTask
	}
	t, err := b.find(sc.task, name)
	if err != nil {
		return err
	}
	if slices.ContainsFunc(sc.inside, func(o *Task) bool { return o.Name == t.Name }) {
		return fmt.Errorf("the task %s calls itself", t.Name)
	}
	if b.watch != nil {
		b.watch.seen[t] = true
	}

	if err := t.takes(a.Vars, n); err != nil {
		return err
	}
	if sc.saves && len(t.Returns) == 0 {
		return fmt.Errorf("the task %s gives nothing back: say what in its `returns`, like `returns: { version: ${{ version }} }`", t.Name)
	}

	// It only sees what is of the host and what it is given.
	in := sc.alone(sc.host, t.Vars)
	in.caller = &sc
	for k, v := range a.Vars {
		// One that is only known during the run is passed as it is, so that
		// only the steps that use it have to wait.
		if m := alone.FindStringSubmatch(v); m != nil && sc.saved[m[1]] != "" {
			in.forget(k)
			in.saved[k] = sc.saved[m[1]]
			continue
		}
		text, remote, err := sc.given(under(n, "vars"), k, v)
		if err != nil {
			return err
		}
		in.forget(k)
		in.vars[k], in.final[k], in.remote[k], in.quiet[k] = text, true, remote, sc.secretive(v)
	}
	out.Name = cmp.Or(out.Name, t.Name)
	in.path, in.label, in.task = sc.path+out.Name+"/", "", t
	in.trail = sc.trail + out.Name + " › "
	if sc.label != "" {
		in.trail = sc.trail + out.Name + " [" + firstLine(sc.label) + "] › "
	}
	in.dir = Around(b.project.Dir, t.File)
	in.inside = append(slices.Clone(sc.inside), t)
	var end scope
	if out.Group, end, err = b.list(t.Steps, in); err == nil {
		out.Return, err = b.give(t, end)
	}
	if err != nil {
		return fmt.Errorf("task %s: %w", t.Name, err)
	}
	if t.Sudo {
		out.NeedsRoot = t.Name
	}
	return nil
}

// takes compares what a step gives with what the task declares.
func (t *Task) takes(given Vars, n yaml.Node) error {
	for _, k := range slices.Sorted(maps.Keys(given)) {
		if _, ok := t.Vars[k]; !ok {
			if len(t.Vars) == 0 {
				return fmt.Errorf("unknown variable %q: the task %s has no `vars`, so it takes none", k, t.Name)
			}
			return fmt.Errorf("unknown variable %q: the task %s takes %s", k, t.Name, strings.Join(slices.Sorted(maps.Keys(t.Vars)), ", "))
		}
	}
	vars := under(n, "vars")
	for _, k := range t.needs {
		if _, ok := given[k]; !ok || under(vars, k).Tag == "!!null" {
			return fmt.Errorf("missing variable %s: the task %s needs it in the `vars` of this step", k, t.Name)
		}
	}
	return nil
}

// give is what a task returns, as one value with all of it inside. When a part
// is only known by the host, it is asked at the end of the task.
func (b *builder) give(t *Task, sc scope) (*proto.Return, error) {
	if len(t.Returns) == 0 {
		return nil, nil
	}
	b.next++
	id := b.next
	do := func() (proto.Step, error) {
		all, err := map[string]any{}, error(nil)
		for i := 0; i+1 < len(t.returns.Content); i += 2 {
			name, n := t.returns.Content[i].Value, t.returns.Content[i+1]
			v, bad := tree(n, func(text string) (any, error) {
				if sc.secretive(text) {
					return nil, errors.New("a password is not given back: use ${{ vault.name }} where it is needed")
				}
				return sc.whole(text)
			})
			if bad != nil {
				bad = fmt.Errorf("line %d (returns): %s: %w", n.Line, name, bad)
				if _, late := isLate(bad); !late && b.watch != nil && b.watch.file == t.File {
					b.watch.report(Step{Line: n.Line}, fmt.Errorf("returns: %w", errors.Unwrap(bad)))
					bad = nil
				}
			}
			all[name], err = v, first(err, bad)
		}
		text := data.Text(all)
		return proto.Step{Return: &proto.Return{ID: id, Value: &text}}, err
	}
	out, err := do()
	if _, late := isLate(err); late {
		b.late[id] = do
		return &proto.Return{ID: id}, nil
	}
	return out.Return, err
}

// find looks first in the same file, which can be open in an editor and not be
// saved yet.
func (b *builder) find(from *Task, name string) (*Task, error) {
	known := b.project.taskNames()
	for _, t := range from.file {
		if t.Name == name {
			return t, nil
		}
		known = append(known, t.Name)
	}
	if t := b.tasks[name]; t != nil {
		return t, nil
	}
	if !slices.Contains(known, name) {
		slices.Sort(known)
		return nil, fmt.Errorf("unknown task %q (known: %s)", name, strings.Join(slices.Compact(known), ", "))
	}
	t, err := b.project.Task(name)
	if err == nil {
		b.tasks[name] = t
	}
	return t, err
}

func under(n yaml.Node, name string) yaml.Node {
	for i := 0; i+1 < len(n.Content); i += 2 {
		if n.Content[i].Value == name {
			if v := n.Content[i+1]; v.Kind == yaml.AliasNode {
				return *v.Alias
			}
			return *n.Content[i+1]
		}
	}
	return yaml.Node{}
}
