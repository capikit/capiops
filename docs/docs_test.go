package docs

import (
	"io/fs"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
)

var (
	block   = regexp.MustCompile("(?ms)^ *```.*?^ *```$")
	heading = regexp.MustCompile(`(?m)^#+ `)
	link    = regexp.MustCompile(`\]\(([^)#]*)(#[^)]*)?\)`)
	row     = regexp.MustCompile(`(?m)^ *(\||- |\d+\. )`)
)

// shape is what a guide has in any language: its code, where its links go, its
// headings and how many rows and items there are.
func shape(text string) map[string][]string {
	out := map[string][]string{"code": block.FindAllString(text, -1)}
	text = block.ReplaceAllString(text, "")
	out["headings"] = heading.FindAllString(text, -1)
	out["rows"] = row.FindAllString(text, -1)
	for _, l := range link.FindAllStringSubmatch(text, -1) {
		out["links"] = append(out["links"], l[1])
	}
	slices.Sort(out["links"]) // a sentence can have another order
	return out
}

// A change in a guide is made in the three languages at once.
func TestLanguages(t *testing.T) {
	here := os.DirFS(".")
	list := func(lang string) (out []string) {
		_ = fs.WalkDir(here, lang, func(path string, d fs.DirEntry, err error) error {
			if err == nil && !d.IsDir() {
				out = append(out, strings.TrimPrefix(path, lang+"/"))
			}
			return err
		})
		return out
	}
	pages := list("en")
	if len(pages) < 15 {
		t.Fatal("no guides", pages)
	}
	for _, lang := range []string{"ptbr", "es"} {
		if got := list(lang); !slices.Equal(got, pages) {
			t.Errorf("%s has %v, and en has %v", lang, got, pages)
			continue
		}
		for _, page := range pages {
			a, err := fs.ReadFile(here, "en/"+page)
			if err != nil {
				t.Fatal(err)
			}
			b, err := fs.ReadFile(here, lang+"/"+page)
			if err != nil {
				t.Fatal(err)
			}
			want, got := shape(string(a)), shape(string(b))
			for part, all := range want {
				if !slices.Equal(got[part], all) {
					t.Errorf("%s/%s: its %s are not the ones of en: %d and %d", lang, page, part, len(got[part]), len(all))
				}
			}
		}
	}
}

func TestGuide(t *testing.T) {
	for _, name := range []string{"tasks", "vault", "troubleshooting"} {
		if text, err := Guide(name); err != nil || !strings.HasPrefix(text, "# ") {
			t.Errorf("%s: %v", name, err)
		}
	}
	if _, err := Guide("nope"); err == nil {
		t.Error("a guide that does not exist")
	}
}
