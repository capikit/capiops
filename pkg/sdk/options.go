package sdk

import (
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"regexp"
	"strconv"
	"strings"
)

// Size is a number of bytes. It is written with its unit, like 512MB or 4GB, and
// 1 KB is 1024 bytes.
type Size int64

var sizeText = regexp.MustCompile(`^(\d+(?:\.\d+)?)\s*([KMGT])(?:I?B)?$`)

// ParseSize reads 512MB, 1.5GB or 4G.
func ParseSize(text string) (Size, error) {
	m := sizeText.FindStringSubmatch(strings.ToUpper(strings.TrimSpace(text)))
	if m == nil {
		return 0, fmt.Errorf("%q is not a size: write it with its unit, like 512MB or 4GB", text)
	}
	n, err := strconv.ParseFloat(m[1], 64)
	n *= float64(int64(1) << (10 * (strings.Index("KMGT", m[2]) + 1)))
	if err != nil || n >= 1<<62 {
		return 0, fmt.Errorf("%q is too big", text)
	}
	return Size(n), nil
}

// String is how a person writes it. One that is not exact in a bigger unit goes
// in a smaller one.
func (s Size) String() string {
	units := []string{" bytes", "KB", "MB", "GB", "TB"}
	n, i := int64(s), 0
	for n != 0 && n%1024 == 0 && i < len(units)-1 {
		n, i = n/1024, i+1
	}
	return strconv.FormatInt(n, 10) + units[i]
}

// Number is an option that is a whole number. Without it, it is 0.
func (r *Request) Number(name string) (int, error) {
	text := r.params[name]
	if text == "" {
		return 0, nil
	}
	n, err := strconv.Atoi(text)
	if err != nil {
		return 0, fmt.Errorf("%s: use a whole number, and not %q", name, text)
	}
	return n, nil
}

// Size is an option like 4GB. Without it, it is 0.
func (r *Request) Size(name string) (Size, error) {
	if r.params[name] == "" {
		return 0, nil
	}
	s, err := ParseSize(r.params[name])
	if err != nil {
		return 0, fmt.Errorf("%s: %w", name, err)
	}
	return s, nil
}

// Group is an option with names and values.
func (r *Request) Group(name string) (map[string]string, error) {
	text := r.params[name]
	if text == "" {
		return nil, nil
	}
	in := map[string]any{}
	dec := json.NewDecoder(strings.NewReader(text))
	dec.UseNumber()
	if err := dec.Decode(&in); err != nil {
		return nil, fmt.Errorf("%s: this is not a group of names and values: %w", name, err)
	}
	out := make(map[string]string, len(in))
	for k, v := range in {
		switch v.(type) {
		case nil:
			out[k] = ""
		case map[string]any, []any:
			return nil, fmt.Errorf("%s: %s has to be a simple value", name, k)
		default:
			out[k] = fmt.Sprint(v)
		}
	}
	return out, nil
}

// Options fills a struct with the options of the step, each field by the name in
// its tag:
//
//	var want struct {
//		Name   string   `sdk:"name"`
//		Memory sdk.Size `sdk:"memory"`
//		Groups []string `sdk:"groups"`
//	}
//	if err := r.Options(&want); err != nil {
//
// A field can be a string, an int, a bool, a Size, a []string, a
// map[string]string or a pointer to one of them, that stays nil when the option
// was not given. All that is wrong is said at once.
func (r *Request) Options(into any) error {
	v := reflect.ValueOf(into)
	if v.Kind() != reflect.Pointer || v.IsNil() || v.Elem().Kind() != reflect.Struct {
		return errors.New("sdk: Options takes a pointer to a struct")
	}
	var bad []error
	for _, f := range fields(v.Elem()) {
		to := f.value
		if r.params[f.name] == "" {
			continue
		}
		if to.Kind() == reflect.Pointer {
			to.Set(reflect.New(to.Type().Elem()))
			to = to.Elem()
		}
		var got any
		var err error
		switch to.Interface().(type) {
		case string:
			got = r.Text(f.name)
		case int:
			got, err = r.Number(f.name)
		case bool:
			got, err = r.Flag(f.name)
		case Size:
			got, err = r.Size(f.name)
		case []string:
			got, err = r.List(f.name)
		case map[string]string:
			got, err = r.Group(f.name)
		default:
			err = fmt.Errorf("sdk: the field of %s has a type that Options does not know: %s", f.name, to.Type())
		}
		if err != nil {
			bad = append(bad, err)
			continue
		}
		to.Set(reflect.ValueOf(got))
	}
	return errors.Join(bad...)
}

type field struct {
	name          string
	fixed, secret bool
	grows         bool
	value         reflect.Value
}

// fields are the ones with a tag.
func fields(v reflect.Value) (out []field) {
	for i := range v.NumField() {
		name, more, _ := strings.Cut(v.Type().Field(i).Tag.Get("sdk"), ",")
		if name == "" || !v.Type().Field(i).IsExported() {
			continue
		}
		f := field{name: name, value: v.Field(i)}
		for word := range strings.SplitSeq(more, ",") {
			f.fixed = f.fixed || word == "fixed"
			f.grows = f.grows || word == "grows"
			f.secret = f.secret || word == "secret"
		}
		out = append(out, f)
	}
	return out
}
