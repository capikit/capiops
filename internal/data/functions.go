package data

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// Call is one function of ${{ name | function("a") }}. There are few on
// purpose: what is more than this is for the shell.
type Call struct {
	Name string   `json:"name"`
	Args []string `json:"args,omitempty"`
}

// Function is one that can be called.
type Function struct {
	Name, Example, Help string
	args                int
	text                func(v string, args []string) (string, error)
	list                func(v []any, args []string) (string, error)
}

// Functions are all of them, in the order of the guide.
var Functions = []Function{
	{Name: "default", Example: `default("x")`, Help: "Another value, when it is empty.", args: 1, text: func(v string, args []string) (string, error) { return cmp.Or(v, args[0]), nil }},
	{Name: "upper", Example: "upper", Help: "In capital letters.", text: onText(strings.ToUpper)},
	{Name: "lower", Example: "lower", Help: "In small letters.", text: onText(strings.ToLower)},
	{Name: "trim", Example: "trim", Help: "Without the spaces and empty lines around it.", text: onText(strings.TrimSpace)},
	{Name: "replace", Example: `replace("a", "b")`, Help: "With one text in the place of another.", args: 2, text: func(v string, args []string) (string, error) {
		if args[0] == "" {
			return "", errors.New("it needs the text to look for")
		}
		return onText(func(s string) string { return strings.ReplaceAll(s, args[0], args[1]) })(v, nil)
	}},
	{Name: "split", Example: `split(",")`, Help: "A list, from a text with something between the items.", args: 1, text: func(v string, args []string) (string, error) {
		if _, ok := Parse(v); ok {
			return "", errNotText
		}
		if args[0] == "" {
			return "", errors.New("it needs what is between the items")
		}
		out := []any{}
		if v != "" {
			for part := range strings.SplitSeq(v, args[0]) {
				out = append(out, part)
			}
		}
		return JSON(out), nil
	}},
	{Name: "join", Example: `join(", ")`, Help: "A text, from the items of a list.", args: 1, list: func(v []any, args []string) (string, error) {
		all, err := texts(v)
		return strings.Join(all, args[0]), err
	}},
	{Name: "first", Example: "first", Help: "The first item of a list.", list: func(v []any, _ []string) (string, error) {
		if len(v) == 0 {
			return "", nil
		}
		return Text(v[0]), nil
	}},
	{Name: "last", Example: "last", Help: "The last item of a list.", list: func(v []any, _ []string) (string, error) {
		if len(v) == 0 {
			return "", nil
		}
		return Text(v[len(v)-1]), nil
	}},
	{Name: "count", Example: "count", Help: "How many items a list has.", list: func(v []any, _ []string) (string, error) { return strconv.Itoa(len(v)), nil }},
	{Name: "sort", Example: "sort", Help: "The list in order.", list: func(v []any, _ []string) (string, error) {
		all, err := texts(v)
		if err != nil {
			return "", err
		}
		numbers := map[string]float64{}
		for _, s := range all {
			if n, ok := Number(s); ok {
				numbers[s] = n
			}
		}
		slices.SortStableFunc(v, func(a, b any) int {
			x, y := Text(a), Text(b)
			_, one := numbers[x]
			_, two := numbers[y]
			if one && two && len(numbers) > 0 && allIn(all, numbers) {
				return cmp.Compare(numbers[x], numbers[y])
			}
			return cmp.Compare(x, y)
		})
		return JSON(v), nil
	}},
	{Name: "unique", Example: "unique", Help: "The list without the repeated items.", list: func(v []any, _ []string) (string, error) {
		seen, out := map[string]bool{}, []any{}
		for _, item := range v {
			if s := Text(item); !seen[s] {
				seen[s], out = true, append(out, item)
			}
		}
		return JSON(out), nil
	}},
}

var errNotText = errors.New("it is for a text, and this is a list or a group")

func onText(do func(string) string) func(string, []string) (string, error) {
	return func(v string, _ []string) (string, error) {
		if _, ok := Parse(v); ok {
			return "", errNotText
		}
		return do(v), nil
	}
}

func allIn(all []string, numbers map[string]float64) bool {
	for _, s := range all {
		if _, ok := numbers[s]; !ok {
			return false
		}
	}
	return true
}

// texts are the items of a list, when none has others inside.
func texts(v []any) ([]string, error) {
	out := make([]string, 0, len(v))
	for _, item := range v {
		switch item.(type) {
		case map[string]any, []any:
			return nil, errors.New("it is for a list of simple values, and this one has groups or lists inside")
		}
		out = append(out, Text(item))
	}
	return out, nil
}

// Number reads what is written as a simple number, like 80, -1 or 2.5.
func Number(s string) (float64, bool) {
	if strings.Trim(s, "-.0123456789") != "" {
		return 0, false
	}
	n, err := strconv.ParseFloat(s, 64)
	return n, err == nil
}

// List is a value as a list. A text is one with its lines, as in `for`.
func List(v string) ([]any, error) {
	if all, ok := Parse(v); ok {
		if list, ok := all.([]any); ok {
			return list, nil
		}
		return nil, errors.New("it is for a list, and this is a group")
	}
	out := []any{}
	for line := range strings.Lines(v) {
		if line = strings.TrimSpace(line); line != "" {
			out = append(out, line)
		}
	}
	return out, nil
}

func (c Call) function() (*Function, error) {
	known := make([]string, 0, len(Functions))
	for i := range Functions {
		if Functions[i].Name == c.Name {
			return &Functions[i], nil
		}
		known = append(known, Functions[i].Name)
	}
	return nil, fmt.Errorf("there is no function %q. There are %s, and for more than that use the shell, in `run`", c.Name, strings.Join(known, ", "))
}

// Check says what is wrong with a call before there is a value.
func (c Call) Check() error {
	f, err := c.function()
	if err == nil && len(c.Args) != f.args {
		return fmt.Errorf("%s is written like %s", f.Name, f.Example)
	}
	return err
}

// Apply gives the value to each function, in order.
func Apply(v string, calls []Call) (string, error) {
	for _, c := range calls {
		if err := c.Check(); err != nil {
			return "", err
		}
		f, _ := c.function()
		var err error
		if f.text != nil {
			v, err = f.text(v, c.Args)
		} else {
			var list []any
			if list, err = List(v); err == nil {
				v, err = f.list(list, c.Args)
			}
		}
		if err != nil {
			return "", fmt.Errorf("%s: %w", c.Name, err)
		}
	}
	return v, nil
}

// Missing is a field that a group does not have, or an item that a list does
// not. default and a condition take it as empty.
type Missing struct{ said string }

func (m Missing) Error() string { return m.said }

func missing(format string, args ...any) error { return Missing{fmt.Sprintf(format, args...)} }

// Lacks says whether an error is only of something that is not there.
func Lacks(err error) bool {
	var m Missing
	return errors.As(err, &m)
}
