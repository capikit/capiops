package sdk

import (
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
