package sdk

import (
	"encoding/json"
	"errors"
	"go/parser"
	"go/token"
	"os"
	"slices"
	"strings"
	"testing"
)

func read(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile("testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// These files are the contract. internal/helper tries the same ones from the
// other side. They never change: what is new goes in another file.
func TestContract(t *testing.T) {
	did := false
	var out strings.Builder
	ok := serve(strings.NewReader(read(t, "request.json")), &out, func(r *Request) error {
		ports, err := r.List("ports")
		if err != nil || !slices.Equal(ports, []string{"80", "443"}) || !r.Check {
			t.Error(ports, err, r.Check)
		}
		return r.Change("created "+r.Text("path"), func() error { did = true; return nil })
	})
	if !ok || did || strings.TrimLeft(out.String(), "\n") != read(t, "answer.json") {
		t.Error(ok, did, out.String())
	}
	out.Reset()
	if ok := serve(strings.NewReader(read(t, "request.json")), &out, func(*Request) error { return errors.New("the disk is full") }); ok || strings.TrimLeft(out.String(), "\n") != read(t, "error.json") {
		t.Error(ok, out.String())
	}
	// A newer capiops can say more.
	newer := strings.Replace(read(t, "request.json"), `"params":{"check"`, `"new":[1],"params":{"more":{},"check"`, 1)
	if !serve(strings.NewReader(newer), &out, func(*Request) error { return nil }) {
		t.Error(out.String())
	}
	if serve(strings.NewReader("hello"), &out, func(*Request) error { return nil }) {
		t.Error("it took what is not a request")
	}
}

// What is not a request is said clearly, and nothing runs: with no options at
// all, a module could do what nobody asked.
func TestNotRequests(t *testing.T) {
	for in, want := range map[string]string{
		"hello":                   `not a request: invalid character 'h'`,
		"":                        `not a request: it is empty`,
		`{"id":7,"method":`:       `not a request: the JSON ends in the middle`,
		"null":                    "not a request: it has no `method`",
		"{}":                      "not a request: it has no `method`",
		"[1]":                     `not a request: it is a JSON array, and not an object`,
		`{"id":7,"params":{}}`:    "\"id\":7,not a request: it has no `method`",
		`{"id":7,"method":"run"}`: "\"id\":7,not a request: it has no `params`",
		`{"id":7,"method":"undo","params":{"params":{}}}`:            `"id":7,does not know the method "undo"`,
		`{"id":7,"method":"run","params":{"params":{"a":4}}}`:        "\"id\":7,`params.params.a` cannot be a JSON number",
		`{"id":7,"method":"run","params":{"params":{}}} {"id":8}`:    `"id":7,something after the end of the JSON`,
		`{"id":"x","method":"run","params":{"check":1,"params":{}}}`: "\"id\":\"x\",`params.check` cannot be a JSON number",
	} {
		var out strings.Builder
		if serve(strings.NewReader(in), &out, func(*Request) error { t.Errorf("%s: it ran", in); return nil }) {
			t.Errorf("%s: it worked", in)
		}
		var got answer
		if err := json.Unmarshal([]byte(out.String()), &got); err != nil || got.Error == nil {
			t.Errorf("%s: %v %s", in, err, out.String())
			continue
		}
		id := "1"
		if rest, ok := strings.CutPrefix(want, `"id":`); ok {
			id, want, _ = strings.Cut(rest, ",")
		}
		if string(got.ID) != id || !strings.Contains(got.Error.Message, want) || strings.Contains(got.Error.Message, "sdk.") {
			t.Errorf("%s: the id %s, %s", in, got.ID, got.Error.Message)
		}
	}
}

// There is an answer even when the module has a defect.
func TestPanic(t *testing.T) {
	var out strings.Builder
	if serve(strings.NewReader(read(t, "request.json")), &out, func(*Request) error { var m map[string]int; m["a"] = 1; return nil }) ||
		!strings.Contains(out.String(), `"error":{"code":1,"message":"the module has a defect and stopped in the middle: assignment to entry in nil map"}`) {
		t.Error(out.String())
	}
}

func TestList(t *testing.T) {
	for text, want := range map[string][]string{
		`[null,"a"]`: {"", "a"}, `[1.10,true," b "]`: {"1.10", "true", "b"}, `[]`: {},
		`[80,[443]]`: nil, `[{"a":1}]`: nil, `[80] 443`: nil, `["1`: nil,
	} {
		got, err := New(false, map[string]string{"x": text}).List("x")
		if (err == nil) != (want != nil) || !slices.Equal(got, want) || err != nil && !strings.HasPrefix(err.Error(), "x: ") {
			t.Errorf("%s: %q %v", text, got, err)
		}
	}
	// The value can be a secret.
	if _, err := New(false, map[string]string{"x": `["a",["s3cret"]]`}).List("x"); err == nil || !strings.Contains(err.Error(), "the item 2 ") || strings.Contains(err.Error(), "s3cret") {
		t.Error(err)
	}
	for _, text := range []string{`{"a":1} b`, "null"} {
		if got, err := New(false, map[string]string{"x": text}).Group("x"); err == nil {
			t.Error(text, got)
		}
	}
}

func TestRequest(t *testing.T) {
	r := New(false, map[string]string{"one": "80", "two": "80, 443", "none": "", "yes": "true", "bad": "yes", "list": `["1`})
	for name, want := range map[string][]string{"one": {"80"}, "two": {"80", "443"}, "none": nil, "other": nil} {
		if got, err := r.List(name); err != nil || !slices.Equal(got, want) {
			t.Error(name, got, err)
		}
	}
	if _, err := r.List("list"); err == nil {
		t.Error("a broken list")
	}
	if yes, err := r.Flag("yes"); !yes || err != nil {
		t.Error(yes, err)
	}
	if _, err := r.Flag("bad"); err == nil {
		t.Error("yes is not true")
	}
	if err := r.Change("x", func() error { return errors.New("no") }); err == nil {
		t.Error("the error was lost")
	}
	if changed, said := r.Result(); changed || said != "" {
		t.Error(changed, said)
	}
	if out, err := r.Run("sh", "-c", "echo $LC_ALL"); err != nil || out != "C\n" {
		t.Error(out, err)
	}
	if _, err := r.Run("sh", "-c", "echo why >&2; exit 3"); err == nil || err.Error() != "sh: why" {
		t.Error(err)
	}
}

// Anybody can import it: it brings nothing with it.
func TestOnlyTheStandardLibrary(t *testing.T) {
	files, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		if !strings.HasSuffix(f.Name(), ".go") || strings.HasSuffix(f.Name(), "_test.go") {
			continue
		}
		code, err := parser.ParseFile(token.NewFileSet(), f.Name(), nil, parser.ImportsOnly)
		if err != nil {
			t.Fatal(err)
		}
		for _, i := range code.Imports {
			if strings.Contains(i.Path.Value, ".") {
				t.Errorf("%s imports %s", f.Name(), i.Path.Value)
			}
		}
	}
}
