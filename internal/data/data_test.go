package data

import "testing"

func TestGet(t *testing.T) {
	v, ok := Parse(` {"a_b": 1, "a": {"b": 2, "c-d": "x", "Up": true, "none": null}, "l": [{"id": 12345678901234567890}, [1.10]], "x.y/z": "<&>"} `)
	if !ok {
		t.Fatal("not read")
	}
	for path, want := range map[string]string{
		"a.b": "2", "a_b": "1", "l.0.id": "12345678901234567890", "l.1": "[1.10]", "l.1.0": "1.10", "a.none": "", "a.Up": "true",
		"x.y/z": "<&>", "a.c-d": "x", "l.0": `{"id":12345678901234567890}`,
	} {
		got, err := Get(v, path)
		if err != nil || Text(got) != want {
			t.Errorf("%s = %q, %v", path, Text(got), err)
		}
	}
	for path, want := range map[string]string{
		"z":     `there is no "z": it has a, a_b, l, x.y/z`,
		"l.2":   "there is no item 2: the list has 2",
		"l.-1":  "there is no item -1: the list has 2",
		"l.id":  `"id" is not a position: it is a list, and the first item is 0`,
		"a.b.c": `there is no "c": it is a simple value`,
	} {
		if _, err := Get(v, path); err == nil || err.Error() != want {
			t.Errorf("%s: %v", path, err)
		}
	}
	for _, text := range []string{"", "007", "true", `"x"`, "[a]", "{} x", "{}{}", "[1", "null"} {
		if _, ok := Parse(text); ok {
			t.Errorf("%q is not a list nor a group", text)
		}
	}
}

func FuzzGet(f *testing.F) {
	f.Add(`{"a":[{"b":1}]}`, "a.0.b")
	f.Add(`{"":{"":1},"_":2}`, "._")
	f.Fuzz(func(_ *testing.T, text, name string) {
		v, _ := Parse(text)
		_, _ = Get(v, name)
	})
}
