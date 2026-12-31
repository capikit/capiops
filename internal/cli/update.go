package cli

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/capikit/capiops/internal/service"
	"github.com/capikit/capiops/internal/steps"
	"github.com/capikit/capiops/internal/update"
	"github.com/spf13/cobra"
)

func updateCmd(o *options) *cobra.Command {
	var yes bool
	// Of this computer, whatever server is in use.
	here := func() error {
		if o.context != "" && o.context != thisComputer {
			return fmt.Errorf("this updates only the capiops of this computer. For the one of %s, run it there", o.context)
		}
		return nil
	}
	c := &cobra.Command{
		Use: "update [VERSION]", Short: "Update capiops in this computer, to the latest version or to another", Args: takes("[VERSION]"),
		Long: "Update capiops in this computer, to the latest version or to the one that you say. It takes only\n" +
			"releases that were signed, and tries the new program before changing anything. Your projects stay\nas they are.\n\n" +
			"In the computer of a server, run it with sudo: it updates the program and restarts the server,\nwhich stops what is running there. If the new version does not open, the old one comes back.",
		Example: "  cops update\n  cops update v1.2.3\n  sudo cops update",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := here(); err != nil {
				return err
			}
			ctx, cancel := context.WithTimeout(cmd.Context(), 15*time.Minute)
			defer cancel()
			self, err := ownPath()
			if err != nil {
				return err
			}
			u := updater{o: o, self: self, now: version, server: service.Installed() && self == service.Program, restart: service.Renew}
			return u.run(ctx, strings.Join(args, ""), yes)
		},
	}
	c.Flags().BoolVarP(&yes, "yes", "y", false, "in a server, do not ask before restarting it")
	c.AddCommand(&cobra.Command{
		Use: "list", Aliases: []string{"ls"}, Short: "List the versions", Args: takes(),
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := here(); err != nil {
				return err
			}
			all, err := update.Releases(cmd.Context())
			if err != nil {
				return err
			}
			type release struct {
				Version   string    `json:"version"`
				Published time.Time `json:"published"`
				URL       string    `json:"url"`
				Current   bool      `json:"current"`
			}
			data := []release{}
			rows := [][]string{{"", "VERSION", "PUBLISHED", "WHAT CHANGED"}}
			for _, r := range all {
				mark := ""
				if r.Version == version {
					mark = "*"
				}
				data = append(data, release{r.Version, r.Published, r.URL, r.Version == version})
				rows = append(rows, []string{mark, r.Version, r.Published.Local().Format(time.DateOnly), r.URL})
			}
			return o.list(data, rows, "")
		},
	})
	return c
}

// ownPath is the file of this program.
func ownPath() (string, error) {
	self, err := os.Executable()
	if err != nil {
		return "", err
	}
	return filepath.EvalSymlinks(self)
}

type updater struct {
	o         *options
	self, now string
	server    bool // this program is the one of the server of this computer
	restart   func(context.Context) error
}

// stopped is what to say when it was the person who gave up.
func stopped(ctx context.Context, err error) error {
	if errors.Is(ctx.Err(), context.Canceled) {
		return errors.New("stopped. Nothing was changed")
	}
	return err
}

func (u updater) run(ctx context.Context, want string, yes bool) error {
	if want == "" {
		if err := steps.Do(os.Stderr, "Looking for the latest version", func(s *steps.Step) error {
			s.Hide() // what comes next says it
			all, err := update.Releases(ctx)
			if err == nil {
				want = all[0].Version
			}
			return err
		}); err != nil {
			return stopped(ctx, err)
		}
		if !update.Valid(u.now) {
			return fmt.Errorf("this program is a build of your own (%s). To change it for the latest release: `cops update %s`", u.now, want)
		}
		if !update.Newer(want, u.now) {
			u.o.say().done("capiops "+u.now+" is the latest version", "")
			return u.result("unchanged", u.now)
		}
	}
	if want = "v" + strings.TrimPrefix(want, "v"); want == u.now {
		u.o.say().done("capiops is already "+want, "")
		return u.result("unchanged", u.now)
	}
	if u.server && !yes {
		if !interactive() {
			return errors.New("this restarts the server, and what is running there stops. To do it without a question, add --yes")
		}
		if ok, err := confirm("Update the server from "+u.now+" to "+want+"?", "It restarts, and what is running there stops.", "Update"); err != nil || !ok {
			return cmp.Or(err, errUnchanged)
		}
	}
	var sum update.Sum
	if err := during("Checking who signed "+want, "The signature is the one of capiops", func() (err error) {
		sum, err = update.Signed(ctx, want)
		return err
	}); err != nil {
		return stopped(ctx, err)
	}
	var path string
	err := steps.Do(os.Stderr, "Downloading "+want, func(s *steps.Step) (err error) {
		path, err = update.Get(ctx, sum, u.self, func(r io.Reader, total int64) io.Reader {
			s.Done("Downloaded "+want, steps.Size(total))
			return s.Reader(r, total)
		})
		return err
	})
	if errors.Is(err, fs.ErrPermission) {
		if _, err := os.Stat("/.dockerenv"); err == nil {
			return errors.New("in a container the program comes with the image: update it with `docker compose pull` and `docker compose up -d`")
		}
		return fmt.Errorf("only root changes %s. Run it with sudo: sudo %s update", u.self, u.self)
	}
	if err != nil {
		return stopped(ctx, err)
	}
	defer os.Remove(path)
	if err := during("Trying it on this computer", "It works on this computer", func() error { return update.Try(ctx, path, want) }); err != nil {
		return err
	}
	old := filepath.Join(filepath.Dir(u.self), ".capiops-previous")
	if u.server {
		if err := os.Remove(old); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		if err := os.Link(u.self, old); err != nil {
			return err
		}
		defer os.Remove(old)
	}
	if err := os.Rename(path, u.self); err != nil {
		return err
	}
	if u.server {
		if err := during("Restarting the server", "The server is open again", func() error { return u.restart(ctx) }); err != nil {
			// Also when the person gave up: the server cannot stay closed.
			if back := errors.Join(os.Rename(old, u.self), u.restart(context.WithoutCancel(ctx))); back != nil {
				return fmt.Errorf("%s did not open, and %s did not come back either: %w", want, u.now, errors.Join(err, back))
			}
			return fmt.Errorf("%s did not open, so %s is there again: %w", want, u.now, err)
		}
	}
	s := u.o.say()
	s.done("capiops is now "+want, "it was "+u.now)
	s.text("What changed: %s", update.Page(want))
	if !u.server && service.Installed() {
		s.text("There is a server in this computer too. To update it: `sudo %s update`", service.Program)
	}
	return u.result("updated", want)
}

func (u updater) result(result, now string) error {
	return u.o.result(outcome{Kind: "capiops", Name: "capiops", Result: result, Detail: change{From: u.now, To: now}})
}

type change struct {
	From string `json:"from"`
	To   string `json:"to"`
}
