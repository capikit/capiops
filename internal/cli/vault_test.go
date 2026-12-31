package cli

import (
	"encoding/json"
	"encoding/pem"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/capikit/capiops/internal/app"
	"github.com/capikit/capiops/internal/secret"
	"github.com/capikit/capiops/internal/vault"
	"golang.org/x/crypto/ssh"
)

// lockedKey is a new one, closed with a password.
func lockedKey(t *testing.T, password string) string {
	t.Helper()
	text, err := secret.NewKey()
	if err != nil {
		t.Fatal(err)
	}
	k, err := secret.OpenKey(text, "")
	if err != nil {
		t.Fatal(err)
	}
	block, err := ssh.MarshalPrivateKeyWithPassphrase(k.Private, "", []byte(password))
	if err != nil {
		t.Fatal(err)
	}
	return string(pem.EncodeToMemory(block))
}

// All of the vault in the terminal, and in none of it what is secret.
func TestVaultCommands(t *testing.T) {
	shop(t)
	const password = "p4ss-of-the-key"
	key := lockedKey(t, password)
	never := []string{"v4lue", "p4ss", "f1eld", strings.Split(key, "\n")[2]}
	say := func(stdin string, args ...string) (string, error) {
		t.Helper()
		t.Setenv(vault.EnvPassword, "correct horse battery staple") // each command takes it out
		out, err := typed(t, stdin, args...)
		text := out
		if err != nil {
			text += err.Error()
		}
		for _, s := range never {
			if strings.Contains(text, s) {
				t.Errorf("%v gave a secret: %s", args, text)
			}
		}
		return out, err
	}
	good := func(want, stdin string, args ...string) string {
		t.Helper()
		out, err := say(stdin, args...)
		if err != nil || !strings.Contains(out, want) {
			t.Errorf("%v: %v\n%s", args, err, out)
		}
		return out
	}
	bad := func(want, stdin string, args ...string) {
		t.Helper()
		if out, err := say(stdin, args...); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%v: %v\n%s", args, err, out)
		}
	}
	for name, text := range map[string]string{"key": key, "pass": password + "\n", "hosts.yaml": "hosts:\n  web1:\n  web2:\n  db:\n", "tasks/use.yaml": "- name: use\n  hosts: web1\n  steps:\n    - run: test ${{ vault.db }}\n"} {
		if err := os.WriteFile(name, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	good("In a task: `${{ vault.db }}`", "v4lue\n", "vault", "set", "db")
	good("its value is the same", "", "vault", "edit", "db", "--description", "the shop", "--expires", time.Now().AddDate(0, 0, 9).Format(time.DateOnly))
	good("Open a terminal on each host as deploy, the way you always do. Paste this there, and press Enter:\n\n  k='ssh-ed25519 ", "", "vault", "set", "production", "--kind", "ssh_key", "--user", "deploy", "--generate")
	good("access: old", "", "vault", "set", "old", "--kind", "ssh_key", "--file", "key", "--password-file", "pass")
	bad("this key has a password", key, "vault", "set", "locked", "--kind", "ssh_key")
	bad("not right", key, "vault", "set", "locked", "--kind", "ssh_key", "--password-file", "tasks/use.yaml")
	bad("with --user", "p4ss", "vault", "set", "site", "--kind", "login")
	good("${{ vault.site.password }}", "p4ss-one", "vault", "set", "site", "--kind", "login", "--user", "robot")
	good("", "p4ss-two", "vault", "set", "site") // what it already is, with the same user
	good("robot", "", "vault", "show", "site")
	good("${{ vault.store.two }}", "one: f1eld-one\ntwo: f1eld-two\n", "vault", "set", "store", "--kind", "fields")
	bad("name: value", "f1eld", "vault", "set", "store")
	bad("only for the kind fields", "v4lue", "vault", "set", "db", "--field", "a")
	bad("unknown kind", "v4lue", "vault", "set", "x", "--kind", "nope")
	bad("say what changes", "", "vault", "edit", "db")
	bad("too big", strings.Repeat("v4lue", secret.Most/4), "vault", "set", "huge")

	list := good("production", "", "vault", "list")
	if !strings.Contains(list, "deploy") || !strings.Contains(list, "1 place") || !strings.Contains(list, "the secret db expires on") {
		t.Error(list)
	}
	if out := good("task use (tasks/use.yaml)", "", "vault", "show", "db"); !strings.Contains(out, "the shop") || !strings.Contains(out, "value") || !strings.Contains(out, "it expires on") {
		t.Error(out)
	}
	good("the secret db expires on", "", "status")
	bad("cops vault delete db --force", "", "vault", "delete", "db")
	good("db deleted", "", "vault", "delete", "db", "--force")
	bad("not found", "", "vault", "show", "db")

	var x app.SecretView
	if err := json.Unmarshal([]byte(good("", "", "vault", "show", "production", "-o", "json")), &x); err != nil || x.Kind != secret.SSHKey || x.Tasks || !strings.HasPrefix(x.Fields[secret.PublicKey], "ssh-ed25519 ") {
		t.Errorf("%+v %v", x, err)
	}
	good("changed", "", "vault", "edit", "production", "--allow-tasks")
	good("can use the private key", "", "vault", "show", "production")

	good("created", "", "host", "create", "web8", "192.0.2.8", "--access", "production", "--no-check", "-o", "json")
	good("host web8", "", "vault", "show", "production")
	good("production", "", "host", "show", "web8")
	good("production", "", "host", "list")
	bad("host web8 (hosts.yaml). The safe way: make another one with another name, put it on the hosts, change `access` to it, and then delete this one. To do it even so: the same command with --force", "", "vault", "set", "production", "--generate")
	good("Secret production saved", "", "vault", "set", "production", "--generate", "--force")
	bad("no credential called nope", "", "host", "create", "web9", "192.0.2.9", "--access", "nope", "--no-check")
	bad("none of the others can be", "", "host", "create", "web9", "192.0.2.9", "--access", "site", "--ask-password", "--no-check")
	if out := good("production\tssh_key deploy", "", "__complete", "host", "create", "web9", "192.0.2.9", "--access", ""); strings.Contains(out, "store") {
		t.Error(out)
	}
	good("store\tfields", "", "__complete", "vault", "show", "")
	good("ssh_key\tA private SSH key", "", "__complete", "vault", "set", "a", "--kind", "")
}
