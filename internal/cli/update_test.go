package cli

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"aead.dev/minisign"
	"github.com/capikit/capiops/internal/update"
)

func TestUpdate(t *testing.T) {
	pub, key, _ := minisign.GenerateKey(rand.Reader)
	const program = "#!/bin/sh\necho capiops v1.2.3\n"
	sums := fmt.Sprintf("%x  capiops_%s_%s\n", sha256.Sum256([]byte(program)), runtime.GOOS, runtime.GOARCH)
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		text := program
		switch filepath.Base(r.URL.Path) {
		case "releases":
			text = `[{"tag_name":"v1.2.3","assets":[{"name":"SHA256SUMS.minisig"}]}]`
		case "SHA256SUMS":
			text = sums
		case "SHA256SUMS.minisig":
			text = string(minisign.SignWithComments(key, []byte(sums), "capiops v1.2.3", ""))
		}
		_, _ = w.Write([]byte(text))
	}))
	defer s.Close()
	api, download, own := update.API, update.Download, update.Key
	update.API, update.Download, update.Key = s.URL, s.URL, pub.String()
	defer func() { update.API, update.Download, update.Key = api, download, own }()

	for name, c := range map[string]struct {
		now, want string
		server    bool
		yes       bool
		broken    bool // the new one does not open
		changed   bool
		says      string
	}{
		"to the latest":            {now: "v1.2.2", changed: true},
		"already there":            {now: "v1.2.3"},
		"newer than the latest":    {now: "v1.3.0"},
		"back, on request":         {now: "v1.3.0", want: "1.2.3", changed: true},
		"a build of your own":      {now: "abc1234", says: "cops update v1.2.3"},
		"it, on request":           {now: "abc1234", want: "v1.2.3", changed: true},
		"a server, without asking": {now: "v1.2.2", server: true, says: "--yes"},
		"a server":                 {now: "v1.2.2", server: true, yes: true, changed: true},
		"a server that breaks":     {now: "v1.2.2", server: true, yes: true, broken: true, says: "v1.2.2 is there again"},
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			self := filepath.Join(dir, "capiops")
			if err := os.WriteFile(self, []byte("old"), 0o755); err != nil {
				t.Fatal(err)
			}
			restarted := []string{}
			err := updater{o: new(options), self: self, now: c.now, server: c.server, restart: func(context.Context) error {
				b, _ := os.ReadFile(self)
				restarted = append(restarted, string(b))
				if c.broken && string(b) != "old" {
					return errors.New("closed")
				}
				return nil
			}}.run(t.Context(), c.want, c.yes)
			if (err == nil) != (c.says == "") || err != nil && !strings.Contains(err.Error(), c.says) {
				t.Error(err)
			}
			now, _ := os.ReadFile(self)
			if (string(now) == program) != c.changed || !c.changed && string(now) != "old" {
				t.Errorf("%q", now)
			}
			want := 0
			if c.broken {
				want = 2
			} else if c.server && c.changed {
				want = 1
			}
			if len(restarted) != want {
				t.Error(restarted)
			}
			if left, _ := os.ReadDir(dir); len(left) != 1 {
				t.Error(left)
			}
		})
	}
}
