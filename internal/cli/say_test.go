package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/capikit/capiops/internal/vault"
	"github.com/spf13/cobra"
)

// All the commands talk in the same way, because only say does it. The others here
// are the table, the data, and the lines of a run while it goes.
func TestOneVoice(t *testing.T) {
	alone := []string{"say.go", "style.go", "output.go", "screen.go"}
	direct := regexp.MustCompile(`fmt\.(Print|Fprint)|\b(os\.Std(out|err)|OutOrStdout\(\)|ErrOrStderr\(\))\.Write|\bprintln\(`)
	files, err := filepath.Glob("*.go")
	if err != nil || len(files) == 0 {
		t.Fatal(files, err)
	}
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") || slices.Contains(alone, name) {
			continue
		}
		text, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		for i, line := range strings.Split(string(text), "\n") {
			if direct.MatchString(line) {
				t.Errorf("%s:%d writes by itself: use o.say(), or aside() for what is not the answer", name, i+1)
			}
		}
	}
}

// Every command takes -o, or is in noFormats with the reason.
func TestEveryCommandHasFormats(t *testing.T) {
	seen := map[string]bool{}
	var look func(*cobra.Command, string)
	look = func(c *cobra.Command, path string) {
		if reason, no := noFormats[path]; no {
			seen[path] = true
			if reason == "" || c.Flags().Lookup("output") != nil {
				t.Errorf("%q is in noFormats without a reason, or takes -o", path)
			}
			return
		}
		if path != "" && c.Runnable() && !c.HasSubCommands() && c.Flags().Lookup("output") == nil {
			t.Errorf("%s has no -o", path)
		}
		for _, x := range c.Commands() {
			look(x, strings.TrimSpace(path+" "+x.Name()))
		}
	}
	look(root(), "")
	for path := range noFormats {
		if !seen[path] {
			t.Errorf("%q is in noFormats, and is not a command", path)
		}
	}
}

// Who asks for -o where there is none hears why, and not only that it is unknown.
func TestWithoutFormats(t *testing.T) {
	onlyHome(t)
	for cmd, want := range map[string]string{
		"key create x -o json":  "`cops key create` does not take -o: it shows a key",
		"server status -o json": "`cops server status` does not take -o: it is for who is in that computer",
		"completion --output=a": "`cops completion` does not take -o: it writes a file",
		"vault -o json":         "-o goes in one of the commands of `cops vault`",
		"vault list --nada":     "unknown flag: --nada",
	} {
		if _, err := typed(t, "", strings.Fields(cmd)...); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v", cmd, err)
		}
	}
}

// What changes something says it in words, and with -o only in data.
func TestActionsHaveData(t *testing.T) {
	user := onlyHome(t)
	for _, c := range []struct {
		args         string
		kind, result string
	}{
		{"init shop", "project", "created"},
		{"host create web1 192.0.2.10 --no-check", "host", "created"},
		{"config edit forks 7", "setting", "saved"},
		{"config reset forks", "setting", "reset"},
		{"vault set db_password", "secret", "saved"},
		{"vault delete db_password", "secret", "deleted"},
		{"vault close", "vault", "closed"},
		{"project delete shop", "project", "deleted"},
	} {
		t.Setenv(vault.EnvPassword, "correct horse battery staple") // each command takes it out
		out, err := typedApart(t, "hidden-value", append(strings.Fields(c.args), "-o", "json")...)
		var got outcome
		if bad := json.Unmarshal([]byte(out), &got); err != nil || bad != nil || got.Kind != c.kind || got.Result != c.result || got.Name == "" {
			t.Errorf("%s: %v %v\n%s", c.args, err, bad, out)
		}
		if strings.Contains(out, "hidden-value") {
			t.Errorf("%s gives a secret", c.args)
		}
		if c.args == "init shop" {
			t.Chdir(filepath.Join(user, "shop"))
		}
	}
}

// In a pipe there are no marks, no colours and no line without words.
func TestPlainInPipe(t *testing.T) {
	onlyHome(t)
	for _, args := range [][]string{{}, {"init", "shop"}, {"status"}, {"project", "delete", "shop"}} {
		out, err := typed(t, "", args...)
		if err != nil || out == "" || strings.ContainsAny(out, "\x1b✓│╭") {
			t.Errorf("%v: %v\n%s", args, err, out)
		}
	}
}

func TestSayPretty(t *testing.T) {
	var b strings.Builder
	s := &say{w: &b, pretty: true}
	s.done("Host web1 added", "192.0.2.10")
	s.fields([][]string{{"Vault", "open"}, {"Data", "~/x", "nothing there yet"}})
	s.next([2]string{"cops lint", "check it"}, [2]string{"cops run TASK", "run it"})
	want := "✓ Host web1 added  192.0.2.10\nVault  open\nData   ~/x  nothing there yet\n\nNext\n  cops lint        check it\n  cops run TASK    run it\n"
	if b.String() != want {
		t.Errorf("%q", b.String())
	}
}
