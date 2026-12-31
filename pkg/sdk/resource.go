package sdk

import (
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
)

// Resource is something that exists or not, and how to make it be as a step
// asks. T is a struct with what can be seen of it, whose fields have the tag of
// Options:
//
//	type network struct {
//		CIDR string `sdk:"cidr,fixed"` // it cannot change while it exists
//		Key  string `sdk:"key,secret"` // its value is never told
//		DNS  string `sdk:"dns"`
//		Disk Size   `sdk:"disk,grows"` // a number that can be more, and not less
//	}
//
// Nothing is kept between two runs: what exists is found again each time.
type Resource[T any] struct {
	// Name is how to say it, like "the network lab".
	Name string
	// Want is how it has to be. A field that is empty can be anything: when the
	// empty value matters, the field is a pointer. nil is that it must not exist.
	Want *T
	// Find gives it as it is now, or nil when it does not exist. It never changes
	// anything.
	Find func() (*T, error)
	// Create makes it, as Want says.
	Create func() error
	// Change corrects the fields with these names, all of them of Want. Without
	// it, all the fields are fixed.
	Change func(now *T, names []string) error
	// Delete ends it. Without it, it is never deleted.
	Delete func(now *T) error
	// Rebuild allows to delete it and create it again, with all that it has, when
	// what is different is fixed. It has to come from who wrote the step.
	Rebuild bool
}

// Fixed is that something exists in a way that cannot be changed.
type Fixed struct {
	Name  string
	Diffs []string // like "image: from a to b"
}

func (f Fixed) Error() string {
	return fmt.Sprintf("%s exists and this cannot be changed in it: %s", f.Name, strings.Join(f.Diffs, ", "))
}

// Keep makes a resource be as it is asked, and says what was different. With
// Check it only says it.
func Keep[T any](r *Request, x Resource[T]) error {
	if x.Find == nil || x.Want != nil && x.Create == nil {
		return errors.New("sdk: a Resource needs Find and, to exist, Create")
	}
	if v := reflect.TypeFor[T](); v.Kind() != reflect.Struct {
		return errors.New("sdk: a Resource is of a struct")
	}
	now, err := x.Find()
	switch {
	case err != nil:
		return err
	case x.Want == nil && now == nil:
		return nil
	case x.Want == nil && x.Delete == nil:
		return fmt.Errorf("%s cannot be deleted by this module", x.Name)
	case x.Want == nil:
		return r.Change("deleted "+x.Name, func() error { return x.Delete(now) })
	case now == nil:
		return r.Change("created "+x.Name, x.Create)
	}
	var names, said, fixed []string
	was := fields(reflect.ValueOf(now).Elem())
	for i, want := range fields(reflect.ValueOf(x.Want).Elem()) {
		if want.value.IsZero() || same(want.value, was[i].value) {
			continue
		}
		text := fmt.Sprintf("%s: from %s to %s", want.name, show(was[i].value), show(want.value))
		if want.secret {
			text = want.name
		}
		names, said = append(names, want.name), append(said, text)
		if want.fixed || x.Change == nil || want.grows && less(want.value, was[i].value) {
			fixed = append(fixed, text)
		}
	}
	switch {
	case len(names) == 0:
		return nil
	case len(fixed) == 0:
		return r.Change("changed "+x.Name+" ("+strings.Join(said, ", ")+")", func() error { return x.Change(now, names) })
	case !x.Rebuild || x.Delete == nil:
		return Fixed{x.Name, fixed}
	}
	return r.Change("rebuilt "+x.Name+" ("+strings.Join(said, ", ")+")", func() error {
		if err := x.Delete(now); err != nil {
			return err
		}
		return x.Create()
	})
}

func less(a, b reflect.Value) bool {
	a, b = plain(a), plain(b)
	return a.IsValid() && b.IsValid() && a.CanInt() && a.Int() < b.Int()
}

func same(a, b reflect.Value) bool {
	a, b = plain(a), plain(b)
	if a.IsValid() && b.IsValid() && a.Kind() == reflect.Slice && a.Len() == 0 && b.Len() == 0 {
		return true
	}
	return a.IsValid() == b.IsValid() && (!a.IsValid() || reflect.DeepEqual(a.Interface(), b.Interface()))
}

// plain is what a pointer points to, or nothing.
func plain(v reflect.Value) reflect.Value {
	if v.Kind() == reflect.Pointer {
		return v.Elem()
	}
	return v
}

func show(v reflect.Value) string {
	if v = plain(v); !v.IsValid() {
		return "nothing"
	}
	switch x := v.Interface().(type) {
	case string:
		if x == "" {
			return "nothing"
		}
	case []string:
		if len(x) == 0 {
			return "nothing"
		}
		return strings.Join(x, " ")
	case map[string]string:
		var all []string
		for k, value := range x {
			all = append(all, k+"="+value)
		}
		slices.Sort(all)
		return "{" + strings.Join(all, " ") + "}"
	}
	return fmt.Sprint(v.Interface())
}
