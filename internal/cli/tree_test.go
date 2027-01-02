package cli

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/capikit/capiops/internal/app"
	"github.com/spf13/cobra"
)

// Commands that are not a thing with verbs. Before adding one here, look for
// the thing it belongs to.
var alone = []string{"run", "exec", "ssh", "init", "status", "lint", "version", "update", "ui", "backup", "restore", "login", "use", "logout", "completion", "lsp", "mcp"}

var verbs = []string{"list", "show", "create", "edit", "delete",
	"init", "set", "reset", "password", "open", "close", // the vault and the settings
	"trust",             // the identity of a host
	"invite",            // a user
	"approve", "refuse", // what waits
	"stop",              // an execution
	"disable", "enable", // a module, that also has install and update
	"install", "update", "uninstall", "run", "setup", "status", "logs", "restart"} // the server, as in capibox

func TestTree(t *testing.T) {
	for _, c := range root().Commands() {
		if c.GroupID == "" || c.Short == "" {
			t.Errorf("%s needs a group and an explanation", c.Name())
		}
		if slices.Contains(alone, c.Name()) || c.Name() == "help" {
			continue
		}
		if c.GroupID != groupThings && c.GroupID != groupServer || !c.HasSubCommands() {
			t.Errorf("%s is loose: put it inside a thing", c.Name())
		}
		names := []string{}
		for _, v := range c.Commands() {
			if v.Hidden { // of another command, and nobody types it
				continue
			}
			names = append(names, v.Name())
			if !slices.Contains(verbs, v.Name()) || v.Short == "" {
				t.Errorf("%s: use one of the verbs, with an explanation", v.CommandPath())
			}
		}
		if !slices.Contains(names, "list") && c.Name() != "server" {
			t.Errorf("%s has no list", c.Name())
		}
	}
}

// The long help fits in 100 columns, and a line only ends early where the
// paragraph does. What has spaces before it is a command to copy.
func TestLongHelp(t *testing.T) {
	var look func(*cobra.Command)
	look = func(c *cobra.Command) {
		for paragraph := range strings.SplitSeq(c.Long, "\n\n") {
			lines := strings.Split(paragraph, "\n")
			for i, line := range lines {
				if len(line) > 100 {
					t.Errorf("%s: %d letters in %q", c.CommandPath(), len(line), line)
				}
				if i < len(lines)-1 && len(line) < 60 && !strings.HasPrefix(line, " ") {
					t.Errorf("%s: %q ends in the middle of the paragraph", c.CommandPath(), line)
				}
			}
		}
		for _, x := range c.Commands() {
			look(x)
		}
	}
	look(root())
}

// A thing answers by its plural too, and its list by ls.
func TestOtherNames(t *testing.T) {
	r := root()
	for _, thing := range []string{"approval", "execution", "host", "key", "module", "project", "task", "template", "user"} {
		for _, line := range []string{thing + " ls", thing + "s list", thing + "s ls"} {
			c, _, err := r.Find(strings.Fields(line))
			if err != nil || c.CommandPath() != "cops "+thing+" list" {
				t.Errorf("%s: %v, %v", line, c.CommandPath(), err)
			}
		}
	}
}

func TestWrongCommands(t *testing.T) {
	home := t.TempDir()
	t.Setenv(envHome, home)
	if err := (&app.Home{Dir: home}).Create("shop", ""); err != nil {
		t.Fatal(err)
	}
	for line, want := range map[string]string{
		"hsot":          "Did you mean `cops host`?",
		"hosts lits":    "Did you mean `cops host list`?",
		"vaults":        "Did you mean `cops vault`?",
		"check":         "Did you mean `cops lint`?",
		"editor lsp":    "Did you mean `cops lsp`?",
		"history":       "Did you mean `cops execution`?",
		"task lits":     "Did you mean `cops task list`?",
		"task xyzxyz":   "See `cops task --help`",
		"help hsot":     "Did you mean `cops host`?",
		"task show":     "missing NAME",
		"task list a":   `unexpected "a"`,
		"run a --nada":  "unknown flag: --nada",
		"ssh":           "say which host",
		"ssh a df -h":   "use: `cops exec a -- df -h`",
		"ssh a -L 1":    "as in: `cops ssh a -- -L 1`",
		"ssh a b -- -t": "use: `cops exec a -- b",
		"exec all":      "say where and what",
		"completion so": "use bash, zsh or fish",
	} {
		c := root()
		c.SetArgs(strings.Fields(line))
		if err := c.ExecuteContext(t.Context()); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v", line, err)
		}
	}
}

var mention = regexp.MustCompile("(?m)(?:[`(]|^ *(?:source <\\()?|with: |use |by |command |\\{\")cops(?:\", \"| )([a-z]+)(?:(?:\", \"| )([a-z]+))?")

// prose are the words that follow the name in a sentence of the guides.
var prose = []string{"only", "helps", "is", "es", "solo"}

// Every command that the guides and the screens mention exists.
func TestMentions(t *testing.T) {
	seen := 0
	look := func(path string) {
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range mention.FindAllStringSubmatch(string(b), -1) {
			if slices.Contains(prose, m[1]) {
				continue
			}
			seen++
			c, _, err := root().Find([]string{m[1]})
			if err != nil || c.Name() != m[1] {
				t.Errorf("%s: %q does not exist", path, m[0])
				continue
			}
			if m[2] != "" && c.HasSubCommands() && !slices.ContainsFunc(c.Commands(), func(x *cobra.Command) bool { return x.Name() == m[2] }) {
				t.Errorf("%s: %q does not exist", path, m[0])
			}
		}
	}
	look("../../README.md")
	for _, dir := range []string{"../../docs", "../../internal"} {
		err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() && slices.Contains([]string{"node_modules", "build", ".svelte-kit"}, d.Name()) {
				return filepath.SkipDir
			}
			ext := filepath.Ext(path)
			if slices.Contains([]string{".md", ".go", ".lua", ".svelte", ".ts", ".yaml"}, ext) && !strings.HasSuffix(path, "_test.go") {
				look(path)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if seen < 40 {
		t.Errorf("only %d mentions found", seen)
	}
}
