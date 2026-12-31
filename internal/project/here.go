package project

import (
	"cmp"
	"fmt"

	"github.com/capikit/capiops/internal/proto"
)

// away builds a step that is done on the computer of capiops. The host only
// learns its name: what is in it, like a password, does not go there.
func (b *builder) away(id int, s Step, sc scope, do func() (proto.Step, error)) (proto.Step, error) {
	stub := proto.Step{ID: id, Module: s.Module, Here: true, Item: s.item}
	b.here[id] = nil
	b.made = true
	if s.Once {
		stub.Once = fmt.Sprintf("%s%d [%s]", sc.path, s.Line, sc.label)
	}
	out, err := do()
	if late, ok := isLate(err); ok {
		b.late[id] = do
		stub.Name = sc.trail + cmp.Or(s.Name, late.short())
		return stub, sc.foresee(s)
	}
	if err != nil {
		return stub, err
	}
	b.here[id], b.fixed[id] = &out, readOnly(out)
	stub.Name = out.Name
	return stub, nil
}

func readOnly(st proto.Step) bool {
	return st.Run != nil && st.Run.ReadOnly || st.HTTP != nil && st.HTTP.ReadOnly || st.Wait != nil
}

// Here gives a step that is done on this computer, once: a host cannot repeat it.
func (b *Built) Here(id int, saved map[string]string) (proto.Step, error) {
	st, ok := b.builder.here[id]
	if !ok {
		return proto.Step{}, fmt.Errorf("that step is not done here")
	}
	delete(b.builder.here, id)
	if st != nil {
		return *st, nil
	}
	return b.Late(id, saved)
}

// open takes a file of the project. If a step before it is done on this
// computer, it may be the one that makes the file, so it is read later.
func (b *builder) open(sc scope, from string) (file Source, err error) {
	path, err := b.project.find(sc.dir, from)
	if err == nil {
		file, err = b.project.sources.read(path)
	}
	if b.made && (!b.turn && (!b.check || err != nil) || b.turn && b.check && err != nil) {
		return file, lateError{name: from, file: true}
	}
	if err == nil && !b.made {
		err = b.project.send(path, file.sum)
	}
	return file, err
}

// Stub is what the host knows of a step.
func (b *Built) Stub(id int) (out proto.Step) {
	var look func([]proto.Step)
	look = func(steps []proto.Step) {
		for _, st := range steps {
			if st.ID == id {
				out = st
			}
			look(st.Group)
		}
	}
	look(b.Plan.Steps)
	look(b.builder.grown)
	return out
}

// Once is the name of a step that is done only once, or nothing.
func (b *Built) Once(id int) string { return b.Stub(id).Once }
