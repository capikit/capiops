package project

import (
	"strings"
	"testing"
)

func TestModulesSayWhatIsWrong(t *testing.T) {
	for step, want := range map[string]string{
		"package: nginx":                                                   "say how it must be, like `package: { name: nginx, state: installed }`",
		"package: {name: nginx}":                                           "missing `state`: use installed, removed or latest",
		"package: {name: nginx, state: present}":                           `state "present": use installed`,
		"package: {state: installed}":                                      "missing the `name`",
		"service: {name: x, state: started}":                               "use running, stopped",
		"directory: {path: /srv, state: absent}":                           "belongs to the system",
		"directory: {path: /var/lib/, state: absent}":                      "belongs to the system",
		"directory: {path: /srv/a/.., state: absent}":                      "belongs to the system",
		"directory: {path: srv/x, state: present}":                         "full path",
		"file: {path: /x/y, state: present, mode: 9}":                      "invalid mode",
		"link: {path: /x/y, state: present}":                               "missing `target`",
		"lines: {path: /x, content: a, match: '(', state: present}":        "invalid `match`",
		"line: {path: /x, line: a, state: present}":                        "it is `lines:",
		"block: {path: /x, name: a, content: a, state: present}":           "it is `lines:",
		"copy: {to: /x, content: a}":                                       "use `file:",
		"copy: {to: /x}":                                                   "missing `from`",
		"file: {path: /x, content: a, state: absent}":                      "only for `state: present`",
		"lines: {path: /x, state: present}":                                "missing `content`",
		"lines: {path: /x, content: \"a\\n\\nb\", state: present}":         "give it a `name`",
		"lines: {path: /x, content: \"a\\na\", state: present}":            "give it a `name`",
		"lines: {path: /x, content: \"a\\nb\", match: a, state: present}":  "a single line",
		"lines: {path: /x, content: a, match: a, name: n, state: present}": "only one of",
		"lines: {path: /x, content: a, comment: //, state: present}":       "only for when there is a `name`",
		"lines: {path: /x, state: absent}":                                 "which lines to remove",
		"lines: {path: /x, name: , content: a, state: present}":            "`name` must have",
		"http: {url: 'file:///etc/passwd', download_to: /x}":               "http://",
		"http: {url: 'http://a/b', download_to: /x, sha256: abc}":          "64",
		"archive: {to: /srv/x}":                                            "either `from`",
		"git: {repo: 'ext::sh -c id', to: /srv/x}":                         "invalid `repo`",
		"git: {repo: a, to: /srv/x, version: --x}":                         "invalid `version`",
		"user: {name: 'a b', state: present}":                              "invalid user name",
		"user: {name: root, state: absent}":                                "root cannot",
		"user: {name: ana, state: present, ssh_keys: secret.key}":          "private key",
		"user: {name: ana, state: present, ssh_keys: none.pub}":            "not found",
		"group: {name: devs}":                                              "missing `state`",
		"cron: {name: x, state: present, schedule: '* *', run: id}":        "invalid `schedule`",
		"cron: {name: ../x, state: absent}":                                "invalid job name",
		"hostname: -x":                                                     "invalid host name",
		"wait: {port: 80, path: /x}":                                       "use one of",
		"wait: {port: 99999}":                                              "invalid `port`",
	} {
		_, err := build(t, "steps: [{"+step+"}]", map[string]string{"files/secret.key": "-----BEGIN OPENSSH PRIVATE KEY-----"})
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v", step, err)
		}
	}
}

// cron gives its line to a shell: a value cannot bring another command.
func TestCronValues(t *testing.T) {
	for value, ok := range map[string]bool{"prod": true, "/srv/a_b-1.tar": true, "são": true, "x; id": false, "$(id)": false, "a b": false, "a`id`": false, "a\\nb": false, "a'": false} {
		for _, run := range []string{"/opt/x ${{ v }}", "/opt/x '${{ v }}'"} {
			_, err := build(t, "vars: {v: \""+value+"\"}\nsteps:\n  - cron: {name: x, state: present, schedule: '@daily', run: \""+run+"\"}", nil)
			if (err == nil) != ok {
				t.Errorf("%s with %q: %v", run, value, err)
			}
		}
	}
}

func TestModulesBuild(t *testing.T) {
	const key = "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIHj ana@home"
	b, err := build(t, `
steps:
  - user: {name: ana, state: present, ssh_keys: [ana.pub, "`+key+`"]}
  - cron: {name: backup, state: present, schedule: "0 3 * * *", run: "date +%F > /tmp/x"}
  - cron: {name: old, state: absent}
  - hostname: web1
  - wait: {port: "${{ porta }}"}
`, map[string]string{"files/ana.pub": "# mine\n" + key + "\n\n"})
	if err != nil {
		t.Fatal(err)
	}
	s := b.Plan.Steps
	if len(s[0].User.SSHKeys) != 2 || s[0].User.SSHKeys[0] != key {
		t.Errorf("%+v", s[0].User)
	}
	if got := string(b.Files[s[1].Copy.SHA256].content); !strings.HasSuffix(got, "\n0 3 * * * root date +\\%F > /tmp/x\n") {
		t.Errorf("%q", got)
	}
	if !s[2].Path.Absent || s[3].Hostname.Name != "web1" || s[4].Wait.Port != 8080 {
		t.Errorf("%+v", s[2:])
	}
	if _, err := build(t, "steps: [{lines: {x: 1}}]", map[string]string{"modules/lines/module.yaml": "module: lines\nsteps: [{run: id}]"}); err == nil {
		t.Error("the built-in one wins, and it has no x")
	}
}
