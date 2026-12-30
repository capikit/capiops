// Package data goes into values that have others inside, written as JSON: what
// a site answered, what a command said, a list of the project.
package data

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Parse reads a list or a group. ok is false for anything else, which is only
// a text: 007 has to stay as it is.
func Parse(text string) (v any, ok bool) {
	text = strings.TrimSpace(text)
	if text == "" || text[0] != '{' && text[0] != '[' {
		return nil, false
	}
	dec := json.NewDecoder(strings.NewReader(text))
	dec.UseNumber() // a long id stays as it came
	if dec.Decode(&v) != nil {
		return nil, false
	}
	_, err := dec.Token()
	return v, errors.Is(err, io.EOF)
}

// Text is how a value is written: a text as it is, a list or a group as JSON.
func Text(v any) string {
	switch v := v.(type) {
	case nil:
		return ""
	case string:
		return v
	}
	return JSON(v)
}

func JSON(v any) string {
	var out bytes.Buffer
	enc := json.NewEncoder(&out)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return ""
	}
	return strings.TrimSuffix(out.String(), "\n")
}

// Get goes into v by names and positions, like items.0.id. A name can have
// dots, too.
func Get(v any, path string) (any, error) {
	if path == "" {
		return v, nil
	}
	keys := strings.Split(path, ".")
	switch in := v.(type) {
	case map[string]any:
		for n := 1; n <= len(keys); n++ {
			if next, ok := in[strings.Join(keys[:n], ".")]; ok {
				return Get(next, strings.Join(keys[n:], "."))
			}
		}
		return nil, missing("there is no %q: %s", keys[0], names(in))
	case []any:
		i, err := strconv.Atoi(keys[0])
		if err != nil {
			return nil, fmt.Errorf("%q is not a position: it is a list, and the first item is 0", keys[0])
		}
		if i < 0 || i >= len(in) {
			return nil, missing("there is no item %d: the list has %d", i, len(in))
		}
		return Get(in[i], strings.Join(keys[1:], "."))
	}
	return nil, fmt.Errorf("there is no %q: it is a simple value", keys[0])
}

func names(in map[string]any) string {
	if len(in) == 0 {
		return "it is empty"
	}
	all := slices.Sorted(maps.Keys(in))
	if len(all) > 12 {
		return "it has " + strings.Join(all[:12], ", ") + " and others"
	}
	return "it has " + strings.Join(all, ", ")
}

var notInShell = regexp.MustCompile(`[^A-Za-z0-9_]`)

// ShellName is how a path is written in the environment: person.key is person_key.
func ShellName(path string) string { return notInShell.ReplaceAllString(path, "_") }

// MaxInShell is less than what the system takes in one variable of a program.
const MaxInShell = 64 << 10

func TooBig(name, v string) error {
	return fmt.Errorf("${{ %s }} has %d KB, too much for a script: use only the part you need, like ${{ %s.name }}", name, len(v)>>10, name)
}

// NotNumber refuses a text where the shell calculates: there it could run.
func NotNumber(name string) error {
	return fmt.Errorf("${{ %s }} is used in a calculation and is not a whole number", name)
}

// Has says what name has inside, for who asked for something else.
func Has(name string, v any) string {
	switch in := v.(type) {
	case map[string]any:
		return "in " + name + ", " + names(in)
	case []any:
		return fmt.Sprintf("%s is a list with %d", name, len(in))
	}
	return name + " is not JSON, so it has nothing inside"
}

// Empty is for who asked for something inside of what has nothing.
func Empty(name string) error { return missing("%s is empty", name) }
