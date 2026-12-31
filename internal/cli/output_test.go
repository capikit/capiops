package cli

import (
	"encoding/json"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"go.yaml.in/yaml/v3"
)

// Every list has the formats, and so does what comes later.
func TestEveryListHasFormats(t *testing.T) {
	var look func(*cobra.Command)
	look = func(c *cobra.Command) {
		if c.Name() == "list" && c.Flags().Lookup("output") == nil {
			t.Errorf("%s has no -o: add it to showing", c.CommandPath())
		}
		for _, x := range c.Commands() {
			look(x)
		}
	}
	look(root())
}

func TestFormats(t *testing.T) {
	type thing struct {
		Name  string   `json:"name"`
		Count int64    `json:"count"`
		On    []string `json:"on"`
	}
	data := []thing{{"web1", 1200000000, []string{"a <b>", "10"}}, {"true", 0, []string{}}}
	encode := func(format string) string {
		t.Helper()
		var f output
		if err := f.Set(format); err != nil {
			t.Fatal(err)
		}
		b, err := f.encode(data)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	for format, want := range map[string]string{
		"yaml":                               "- name: web1\n  count: 1200000000\n  \"on\":\n    - a <b>\n    - \"10\"\n- name: \"true\"\n  count: 0\n  \"on\": []\n",
		"jsonpath=$[*].name":                 "web1\ntrue\n",
		"jsonpath={[*].name}":                "web1\ntrue\n",
		"jsonpath={.[0].count}":              "",
		"jsonpath=$[0].count":                "1200000000\n",
		"jsonpath=[0].on":                    "[\"a <b>\",\"10\"]\n",
		"jsonpath=$[?@.count > 0].name":      "web1\n",
		"jsonpath=$[?@.name=='nobody'].name": "",
	} {
		if format == "jsonpath={.[0].count}" { // not valid: said, and not guessed
			if err := new(output).Set(format); err == nil {
				t.Errorf("%s was taken", format)
			}
			continue
		}
		if got := encode(format); got != want {
			t.Errorf("%s: %q", format, got)
		}
	}
	var back []thing
	if err := json.Unmarshal([]byte(encode("json")), &back); err != nil || !reflect.DeepEqual(back, data) {
		t.Errorf("%v %v", back, err)
	}
	for _, bad := range []string{"", "xml", "json=x", "jsonpath", "jsonpath=", "jsonpath=$[", "wide"} {
		if err := new(output).Set(bad); err == nil {
			t.Errorf("%q was taken", bad)
		}
	}
}

// What a host says can have anything inside, and YAML must bring it back.
func TestYAMLKeepsTexts(t *testing.T) {
	texts := []string{"", " ", "null", "~", "no", "0x10", "1e3", "2026-12-30", "a: b", "# no", "- x", "a\nb", "a\n", "\n a\n\n", "tab\there", "\x1b[31mred\x1b[0m\nx", "ação ✓ 🦫", "'\"\\", "{a}", "trailing \nx", "\r\nx", "=", "<<", "a\u2028b\n"}
	f := output{kind: asYAML}
	b, err := f.encode(texts)
	if err != nil {
		t.Fatal(err)
	}
	var back []string
	if err := yaml.Unmarshal(b, &back); err != nil || !slices.Equal(back, texts) {
		t.Errorf("%v\n%s\n%q", err, b, back)
	}
	var kinds []any
	if err := yaml.Unmarshal(b, &kinds); err != nil {
		t.Fatal(err)
	}
	for i, x := range kinds {
		if _, ok := x.(string); !ok {
			t.Errorf("%q is a %T now", texts[i], x)
		}
	}
	if strings.Contains(string(b), "\x1b") {
		t.Error("a colour got out")
	}
}
