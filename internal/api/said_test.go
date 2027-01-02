package api

import (
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"
)

// gap is what the server fills in when it writes a message.
const gap = "\x00"

var (
	verb  = regexp.MustCompile(`%[-+#0-9.]*(\[\d+\])?[a-zA-Z]`)
	blank = regexp.MustCompile(`\{\d\}`)
	// The messages of YAML are made by replacing with a regexp.
	group = regexp.MustCompile(`\$\d`)
)

// The web interface shows what the server says in the language of each person: it
// looks for the words of the server in said.json. One that is written in another
// way here has to change there too, or people read it in English again.
func TestSaidIsWhatTheServerSays(t *testing.T) {
	b, err := os.ReadFile("../ui/web/src/lib/i18n/said.json")
	if err != nil {
		t.Fatal(err)
	}
	var said map[string][]string
	if err := json.Unmarshal(b, &said); err != nil {
		t.Fatal(err)
	}
	server := saidByTheServer(t)
	blanks := func(s string) []string {
		all := blank.FindAllString(s, -1)
		slices.Sort(all)
		return all
	}
	for en, texts := range said {
		if !server[blank.ReplaceAllString(en, gap)] {
			t.Errorf("the server does not say %q", en)
		}
		if len(texts) != 2 {
			t.Errorf("%q has %d translations, and not 2", en, len(texts))
		}
		for _, text := range texts {
			if text == "" || !slices.Equal(blanks(text), blanks(en)) {
				t.Errorf("%q does not have the same blanks in %q", en, text)
			}
		}
	}
}

// saidByTheServer has every text of the program, with a gap in the place of what
// is only known when it runs.
func saidByTheServer(t *testing.T) map[string]bool {
	out := map[string]bool{}
	add := func(s string) {
		out[s] = true
		out[verb.ReplaceAllString(s, gap)] = true
		out[strings.ReplaceAll(group.ReplaceAllString(s, gap), "$$", "$")] = true
	}
	for _, root := range []string{"..", "../../modules", "../../pkg", "../../templates"} {
		err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			switch {
			case err != nil:
				return err
			case d.IsDir() && path == filepath.Join("..", "ui"):
				return filepath.SkipDir
			case strings.HasSuffix(path, ".yaml"):
				return yamlTexts(path, add)
			case !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go"):
				return nil
			}
			file, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
			if err != nil {
				return err
			}
			ast.Inspect(file, func(n ast.Node) bool {
				switch n := n.(type) {
				case *ast.Field:
					if n.Tag != nil {
						tag, _ := strconv.Unquote(n.Tag.Value)
						add(strings.TrimSuffix(reflect.StructTag(tag).Get("help"), " Required."))
					}
				case *ast.BinaryExpr:
					add(joined(n))
				case *ast.BasicLit:
					s := joined(n)
					add(s)
					if strings.HasSuffix(s, ": ") { // a constant, with the reason after it
						add(s + gap)
					}
				}
				return true
			})
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	return out
}

// joined is the text that "one " + name + " two" makes.
func joined(e ast.Expr) string {
	switch e := e.(type) {
	case *ast.BasicLit:
		if s, err := strconv.Unquote(e.Value); err == nil && e.Kind == token.STRING {
			return s
		}
	case *ast.BinaryExpr:
		if e.Op == token.ADD {
			return joined(e.X) + joined(e.Y)
		}
	}
	return gap
}

// yamlTexts are the ones of a module or of a template.
func yamlTexts(path string, add func(string)) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var doc yaml.Node
	if err := yaml.Unmarshal(b, &doc); err != nil {
		return err
	}
	var each func(*yaml.Node)
	each = func(n *yaml.Node) {
		if n.Kind == yaml.ScalarNode {
			add(n.Value)
		}
		for _, c := range n.Content {
			each(c)
		}
	}
	each(&doc)
	return nil
}

// The panel says what somebody did in the language of who reads the audit.
func TestActionsAreTranslated(t *testing.T) {
	b, err := os.ReadFile("../ui/web/src/lib/i18n/texts/actions.ts")
	if err != nil {
		t.Fatal(err)
	}
	said := map[string]bool{}
	for _, m := range regexp.MustCompile(`'?([a-z ]+)\|audit'`).FindAllStringSubmatch(string(b), -1) {
		said[m[1]] = true
	}
	action := regexp.MustCompile(`(?:Action: +|action :?= |, action = [a-zA-Z.]+, |c\.Action, c\.Before = |s\.refused\(r, )"([a-z ]+)"`)
	for _, dir := range []string{"../app", "../api"} {
		files, err := filepath.Glob(dir + "/*.go")
		if err != nil {
			t.Fatal(err)
		}
		for _, f := range files {
			if strings.HasSuffix(f, "_test.go") {
				continue
			}
			text, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			for _, m := range action.FindAllStringSubmatch(string(text), -1) {
				if !said[m[1]] {
					t.Errorf("%s: nobody translated the action %q, in texts/actions.ts", f, m[1])
				}
			}
		}
	}
}
