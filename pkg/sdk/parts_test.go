package sdk

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"
)

// What came after the first contract: parts, data and progress. The same files
// are tried from the other side in internal/helper.
func TestContractOfParts(t *testing.T) {
	var out strings.Builder
	parts := Parts{
		"disk": func(r *Request) error {
			size, err := r.Size("size")
			if err != nil || r.Part() != "disk" {
				t.Error(size, err, r.Part())
			}
			r.ProgressOf("copying", 40, 100)
			r.Return("path", "/srv/disk")
			r.Return("size", int64(size))
			r.Return("used_by", []string{"db"})
			return r.Change("created the disk", func() error { return nil })
		},
	}
	ok := serve(strings.NewReader(read(t, "part_request.json")), &out, parts.Do)
	want := []string{read(t, "progress.json"), read(t, "data_answer.json")}
	if got := strings.FieldsFunc(out.String(), func(r rune) bool { return r == '\n' }); !ok || strings.Join(got, "\n")+"\n" != strings.Join(want, "") {
		t.Error(ok, out.String())
	}
	out.Reset()
	other := strings.Replace(read(t, "part_request.json"), `"disk"`, `"tape"`, 1)
	if serve(strings.NewReader(other), &out, parts.Do) || !strings.Contains(out.String(), `no part \"tape\"`) {
		t.Error(out.String())
	}
	out.Reset()
	if serve(strings.NewReader(read(t, "part_request.json")), &out, func(r *Request) error { r.Return("x", make(chan int)); return nil }) || !strings.Contains(out.String(), "cannot be written") {
		t.Error(out.String())
	}
	// In a test nobody hears the progress.
	r := New(false, nil)
	r.Progress("x")
	r.ProgressOf("x", 1, 0)
	r.Return("a", 1)
	if r.Returned()["a"] != 1 {
		t.Error(r.Returned())
	}
}

func TestSizes(t *testing.T) {
	var all struct {
		Good map[string]int64
		Bad  []string
	}
	if err := json.Unmarshal([]byte(read(t, "sizes.json")), &all); err != nil || len(all.Good) == 0 {
		t.Fatal(err)
	}
	for text, want := range all.Good {
		if got, err := ParseSize(text); err != nil || int64(got) != want {
			t.Error(text, int64(got), err)
		}
	}
	for _, text := range append(all.Bad, "99999999999TB") {
		if got, err := ParseSize(text); err == nil {
			t.Error(text, got)
		}
	}
	for size, want := range map[Size]string{4 << 30: "4GB", 1536 << 20: "1536MB", 0: "0 bytes", 1000: "1000 bytes", 3 << 50: "3072TB"} {
		if size.String() != want {
			t.Error(size.String(), want)
		}
	}
}

type disk struct {
	Name   string            `sdk:"name"`
	Size   Size              `sdk:"size"`
	Copies int               `sdk:"copies"`
	On     *bool             `sdk:"on"`
	Tags   []string          `sdk:"tags"`
	Labels map[string]string `sdk:"labels"`
	Kind   string            `sdk:"kind,fixed"`
	Key    string            `sdk:"key,secret"`
	Path   string            // of the module only
}

func TestOptions(t *testing.T) {
	var got disk
	r := New(false, map[string]string{"name": "a", "size": "1GB", "copies": "3", "on": "false", "tags": `["x","y"]`, "labels": `{"a":1.10,"b":"z"}`})
	if err := r.Options(&got); err != nil {
		t.Fatal(err)
	}
	if got.Name != "a" || got.Size != 1<<30 || got.Copies != 3 || got.On == nil || *got.On || !slices.Equal(got.Tags, []string{"x", "y"}) || got.Labels["a"] != "1.10" || got.Labels["b"] != "z" {
		t.Errorf("%+v", got)
	}
	got = disk{}
	if err := New(false, nil).Options(&got); err != nil || got.On != nil {
		t.Error(got, err)
	}
	// Everything that is wrong, at once.
	err := New(false, map[string]string{"size": "4", "copies": "two", "on": "yes", "labels": `{"a":[1]}`}).Options(&got)
	for _, want := range []string{"size:", "copies:", "on:", "labels: a"} {
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Error(want, err)
		}
	}
	var odd struct {
		X float64 `sdk:"x"`
	}
	if err := New(false, map[string]string{"x": "1"}).Options(&odd); err == nil || New(false, nil).Options(disk{}) == nil {
		t.Error("it took a type that it does not know", err)
	}
}

// store is a world with one disk or none.
type store struct {
	now *disk
	did []string
}

func (s *store) keep(r *Request, want *disk, rebuild bool) error {
	return Keep(r, Resource[disk]{
		Name: "the disk a", Want: want, Rebuild: rebuild,
		Find:   func() (*disk, error) { return s.now, nil },
		Create: func() error { s.did = append(s.did, "create"); s.now = want; return nil },
		Change: func(_ *disk, names []string) error {
			s.did = append(s.did, "change "+strings.Join(names, " "))
			s.now = want
			return nil
		},
		Delete: func(*disk) error { s.did = append(s.did, "delete"); s.now = nil; return nil },
	})
}

func TestKeep(t *testing.T) {
	no := false
	first := &disk{Name: "a", Size: 1 << 30, Kind: "fast", Key: "old"}
	for _, x := range []struct {
		what      string
		now, want *disk
		rebuild   bool
		said, did string
		wrong     string
	}{
		{what: "new", want: first, said: "created the disk a", did: "create"},
		{what: "the same", now: first, want: first},
		{what: "what was not asked", now: first, want: &disk{Name: "a"}},
		{what: "bigger", now: first, want: &disk{Name: "a", Size: 2 << 30}, said: "changed the disk a (size: from 1GB to 2GB)", did: "change size"},
		{what: "a secret", now: first, want: &disk{Name: "a", Key: "s3cret"}, said: "changed the disk a (key)", did: "change key"},
		{what: "false is a value", now: first, want: &disk{Name: "a", On: &no}, said: "changed the disk a (on: from nothing to false)", did: "change on"},
		{what: "fixed", now: first, want: &disk{Name: "a", Kind: "slow"}, wrong: "the disk a exists and this cannot be changed in it: kind: from fast to slow"},
		{what: "again", now: first, want: &disk{Name: "a", Kind: "slow", Size: 2 << 30}, rebuild: true, said: "rebuilt the disk a (size: from 1GB to 2GB, kind: from fast to slow)", did: "delete create"},
		{what: "gone", now: first, said: "deleted the disk a", did: "delete"},
		{what: "already gone"},
	} {
		for _, check := range []bool{true, false} {
			s := &store{now: x.now}
			r := New(check, nil)
			err := s.keep(r, x.want, x.rebuild)
			changed, said := r.Result()
			did := x.did
			if check {
				did = ""
			}
			if text := ""; err != nil {
				if text = err.Error(); text != x.wrong {
					t.Errorf("%s: %s", x.what, text)
				}
			} else if x.wrong != "" {
				t.Errorf("%s: no error", x.what)
			}
			if said != x.said || changed != (x.said != "") || strings.Join(s.did, " ") != did {
				t.Errorf("%s, check %v: %v %q %v", x.what, check, changed, said, s.did)
			}
		}
	}
	bad := errors.New("cannot look")
	if err := Keep(New(false, nil), Resource[disk]{Find: func() (*disk, error) { return nil, bad }}); !errors.Is(err, bad) {
		t.Error(err)
	}
	found := func() (*disk, error) { return first, nil }
	if Keep(New(false, nil), Resource[disk]{Find: found}) == nil || Keep(New(false, nil), Resource[disk]{}) == nil {
		t.Error("it did what it cannot do")
	}
	// A size that only grows.
	type box struct {
		Size *Size `sdk:"size,grows"`
	}
	for size, fixed := range map[Size]bool{1: true, 3: false} {
		was, did := Size(2), false
		err := Keep(New(false, nil), Resource[box]{
			Name: "a", Want: &box{&size}, Find: func() (*box, error) { return &box{&was}, nil },
			Create: func() error { return nil }, Change: func(*box, []string) error { did = true; return nil },
		})
		if errors.As(err, &Fixed{}) != fixed || did == fixed {
			t.Error(size, err, did)
		}
	}
	// Without Change, nothing can be changed.
	if err := Keep(New(false, nil), Resource[disk]{Name: "x", Want: &disk{Size: 1}, Find: found, Create: func() error { return nil }}); !errors.As(err, &Fixed{}) {
		t.Error(err)
	}
}
