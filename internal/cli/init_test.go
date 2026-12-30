package cli

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/capikit/capiops/internal/app"
	"github.com/capikit/capiops/internal/config"
	"github.com/capikit/capiops/internal/project"
)

// Taking the "# " out has to give a file that works.
func TestTemplatesUncommented(t *testing.T) {
	open := regexp.MustCompile(`(?m)^# ?`)
	dir := t.TempDir()
	for name, text := range map[string]string{"hosts.yaml": app.HostsTemplate, "config.yaml": config.Template(config.Project)} {
		// The explanations have two marks, and stay as comments.
		text = regexp.MustCompile(`(?m)^##.*\n`).ReplaceAllString(text, "")
		if err := os.WriteFile(filepath.Join(dir, name), []byte(open.ReplaceAllString(text, "")), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if p, err := project.Load(dir); err != nil || len(p.Hosts) != 2 || p.Hosts["web1"].Port != 22 {
		t.Errorf("%+v %v", p, err)
	}
	if _, err := config.Load(config.Project, dir); err != nil {
		t.Error(err)
	}
}
