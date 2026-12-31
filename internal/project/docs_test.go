package project

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

var (
	yamlBlock = regexp.MustCompile("(?s)```yaml\n# (\\S+\\.yaml)\n(.*?)```")
	mdLink    = regexp.MustCompile(`\]\(([^)#]+\.md)?(#[^)]+)?\)`)
	mdHeading = regexp.MustCompile(`(?m)^#+ (.+)$`)
	mdAnchor  = regexp.MustCompile(`<a name="([^"]+)">`)
	notAnchor = regexp.MustCompile(`[^\p{L}\p{N} _-]`)
	fromFile  = regexp.MustCompile(`(?:from|ssh_keys): ([\w.-]+)`)
)

// programBlock is the program of a module, with its name in the second line.
var programBlock = regexp.MustCompile("(?s)```\\w+\n(#![^\n]*\n# (modules/[^\n]+)\n.*?)```")

// named says whether all the steps of a task have their name first and their
// module after it. The examples teach by what they look like.
func named(text string, steps []Step) bool {
	lines := strings.Split(text, "\n")
	return !slices.ContainsFunc(steps, func(s Step) bool {
		var keys []string
		start := strings.Index(lines[s.Line-1], "- ") + 2
		for i, l := range lines[s.Line-1:] {
			at := len(l) - len(strings.TrimLeft(l, " "))
			if i > 0 && strings.TrimSpace(l) != "" && at < start {
				break
			}
			if key, _, ok := strings.Cut(l[min(start, len(l)):], ":"); ok && (i == 0 || at == start) && key[0] != '#' {
				keys = append(keys, key)
			}
		}
		return len(keys) < 2 || keys[0] != "name" || keys[1] != s.Module
	})
}

func anchor(heading string) string {
	return strings.ReplaceAll(notAnchor.ReplaceAllString(strings.ToLower(heading), ""), " ", "-")
}

// Every example of the guides that starts with the name of its file has to
// work, and every link has to lead somewhere.
func TestGuides(t *testing.T) {
	root := filepath.Join("..", "..")
	var pages []string
	err := filepath.WalkDir(filepath.Join(root, "docs"), func(path string, _ os.DirEntry, err error) error {
		if filepath.Ext(path) == ".md" {
			pages = append(pages, path)
		}
		return err
	})
	if err != nil || len(pages) == 0 {
		t.Fatal("no guides", err)
	}
	pages = append(pages, filepath.Join(root, "README.md"), filepath.Join(root, "SECURITY.md"), filepath.Join(root, "AGENTS.md"), filepath.Join(root, "brand", "README.md"))
	anchors, texts := map[string]bool{}, map[string]string{}
	for _, page := range pages {
		b, err := os.ReadFile(page)
		if err != nil {
			t.Fatal(err)
		}
		texts[page] = string(b)
		anchors[page] = true
		for _, h := range mdHeading.FindAllStringSubmatch(string(b), -1) {
			anchors[page+"#"+anchor(h[1])] = true
		}
		for _, a := range mdAnchor.FindAllStringSubmatch(string(b), -1) {
			anchors[page+"#"+a[1]] = true
		}
	}

	examples := 0
	for page, text := range texts {
		for _, l := range mdLink.FindAllStringSubmatch(text, -1) {
			to := page
			if l[1] != "" {
				to = filepath.Join(filepath.Dir(page), l[1])
			}
			if !anchors[to+l[2]] {
				t.Errorf("%s: broken link %s", page, l[0])
			}
		}

		home := write(t, map[string]string{"shared/hosts/x.yaml": "", "shared/modules/x": "", "shared/tasks/x": ""})
		t.Setenv("HOME", home) // where the shared directories of the examples are
		files := map[string]string{HostsFile: "hosts: {web1: {groups: [web]}}"}
		for _, block := range yamlBlock.FindAllStringSubmatch(text, -1) {
			name, body := block[1], block[2]
			examples++
			for _, f := range fromFile.FindAllStringSubmatch(body, -1) {
				files["files/"+f[1]] = "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAA x"
				files["modules/page/files/"+f[1]] = "x"
			}
			if name == HostsFile {
				if _, err := Load(write(t, map[string]string{HostsFile: body})); err != nil {
					t.Errorf("%s: %v", page, err)
				}
				continue
			}
			files[name] = body
		}
		for _, program := range programBlock.FindAllStringSubmatch(text, -1) {
			files[program[2]] = program[1]
		}
		for _, name := range []string{"firewall", "libvirt"} { // the official ones
			if !strings.Contains(text, "module."+name) {
				continue
			}
			about, err := os.ReadFile(filepath.Join(root, "modules", name, "module.yaml"))
			if err != nil {
				t.Fatal(err)
			}
			at := "modules/" + name + "/"
			files[at+"module.yaml"] = string(about)
			files[at+name+"-amd64"], files[at+name+"-arm64"] = "\x7fELF", "\x7fELF"
		}
		p, err := Load(write(t, files))
		if err != nil {
			t.Fatal(err)
		}
		for _, ref := range p.Tasks() {
			task, err := p.At(ref)
			if err == nil {
				if !named(files[ref.File], task.Steps) {
					t.Errorf("%s, %s: each step has its name first, and then its module", page, task.Name)
				}
				given := Vars{}
				for _, k := range task.needs {
					given[k] = "x"
				}
				_, err = p.Build(task, p.Hosts["web1"], given,
					func(string) (string, error) { return "secret", nil }, false)
			}
			if err != nil {
				t.Errorf("%s: %s: %v", page, ref.File, err)
			}
		}
	}
	if examples < 20 {
		t.Errorf("only %d examples were found", examples)
	}
}
