package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/capikit/capiops/internal/api"
	"github.com/capikit/capiops/internal/app"
	"github.com/capikit/capiops/internal/steps"
	"github.com/capikit/capiops/internal/vault"
	"github.com/spf13/cobra"
)

func backupCmd(o *options) *cobra.Command {
	return &cobra.Command{
		Use: "backup [FILE]", Short: "Save all projects in one encrypted file, or one with --project", Args: takes("[FILE]"),
		Long: "Save all projects in one encrypted file: the files, the history, the users and the vault.\nWith --project, only one project, without the users.\n\n" +
			"The master password opens it or, in a server, a password that you choose now. Keep it in\nanother place. Your SSH keys are not in it, because they are not in the projects.",
		Example: "  cops backup\n  cops backup /mnt/disk/\n  cops backup --project web-shop",
		ValidArgsFunction: func(*cobra.Command, []string, string) ([]string, cobra.ShellCompDirective) {
			return nil, cobra.ShellCompDirectiveDefault
		},
		RunE: o.outside(func(ctx context.Context, c *client, args []string) error {
			path := app.BackupName(o.project)
			if len(args) == 1 {
				if info, err := os.Stat(args[0]); err == nil && info.IsDir() {
					path = filepath.Join(args[0], path)
				} else {
					path = args[0]
				}
			}
			f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
			if err != nil {
				return err
			}
			err = c.saveBackup(ctx, f, o.project)
			if err = errors.Join(err, f.Sync(), f.Close()); err != nil {
				return errors.Join(err, os.Remove(path))
			}
			o.say().done("Backup saved and checked", path)
			o.say().text("To bring it back: `cops restore %s`", path)
			return o.result(outcome{Kind: "backup", Name: path, Result: "saved"})
		}),
	}
}

func (c *client) saveBackup(ctx context.Context, f *os.File, only string) error {
	password := ""
	if c.at != nil { // that server does not have the environment of here
		var err error
		if password, err = vault.FromEnv(); err != nil {
			return err
		}
	}
	err := saving(func(to io.Writer) error {
		return c.home.Save(ctx, "/backup", api.NewBackup{Password: password, Project: only}, to)
	}, f)
	var e *api.Error
	if !errors.As(err, &e) || e.Code != api.CodeLocked {
		return err
	}
	if !interactive() {
		return fmt.Errorf("the password of the backup is missing: set %s", vault.EnvPassword)
	}
	var st vault.Status
	if err := c.home.Do(ctx, http.MethodGet, "/vault", nil, &st); err != nil {
		return err
	}
	if st.Exists && !st.Alone {
		password, err = askPassword("Master password, which will also open the backup")
	} else {
		password, err = newPassword("Choose a password for this backup")
	}
	if err != nil {
		return err
	}
	return saving(func(to io.Writer) error {
		return c.home.Save(ctx, "/backup", api.NewBackup{Password: password, Project: only}, to)
	}, f)
}

func restoreCmd(o *options) *cobra.Command {
	return &cobra.Command{
		Use: "restore FILE", Short: "Bring all projects back from a backup, or one with --project", Args: takes("FILE"),
		Long: "Bring projects back from a backup.\n\n" +
			"It never writes over a project that exists. On a computer where capiops was not used yet,\nthe users and the master password come too.",
		Example: "  cops restore capiops-2026-01-31-0900.tar.gz.age\n  cops restore capiops-2026-01-31-0900.tar.gz.age --project web-shop",
		ValidArgsFunction: func(*cobra.Command, []string, string) ([]string, cobra.ShellCompDirective) {
			return nil, cobra.ShellCompDirectiveDefault
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			f, err := os.Open(args[0])
			if err != nil {
				return err
			}
			defer f.Close()
			// Before opening the home, which takes it out of the environment.
			password, err := vault.FromEnv()
			if err != nil {
				return err
			}
			if password == "" {
				if !interactive() {
					return fmt.Errorf("the password of the backup is missing: set %s", vault.EnvPassword)
				}
				if password, err = askPassword("Password of the backup (of a computer, it is the master password of that day)"); err != nil {
					return err
				}
			}
			return o.opening(true, func(ctx context.Context, c *client, _ []string) error {
				c.recall(ctx)
				var out app.Restored
				bring := func() error {
					err := c.unlocked(ctx, func() (err error) {
						return during("Bringing the projects back", "Opened the backup", func() error {
							if _, err = f.Seek(0, io.SeekStart); err == nil {
								out, err = c.restore(ctx, f, password, o.project)
							}
							return err
						})
					})
					return err
				}
				err := bring()
				if errors.Is(err, vault.ErrNoVault) || isCode(err, api.CodeNoVault) {
					if err = c.create(ctx); err == nil {
						err = bring()
					}
				}
				if err != nil {
					return err
				}
				s, where := o.say(), ""
				if c.at == nil {
					where = "in " + tilde(filepath.Join(c.h.Dir, "projects"))
				}
				s.done("Restored: "+strings.Join(out.Projects, ", "), where)
				if out.Whole && c.at != nil {
					s.text("The users and their keys came too.")
				} else if out.Whole {
					s.text("The users, their keys and the master password came too.")
				}
				s.print("\n")
				s.text("The credentials of the vault come in a backup. The SSH keys of `~/.ssh`, and the one of a server itself, do\nnot. See if %s reaches the hosts with `cops exec all -- uptime`.", c.computer())
				return o.result(out)
			})(cmd, nil)
		},
	}
}

// restore of this computer reads the file as it is, without a copy.
func (c *client) restore(ctx context.Context, f *os.File, password, only string) (out app.Restored, err error) {
	if c.at == nil {
		return c.h.Restore(ctx, f, password, only)
	}
	return out, c.home.Upload(ctx, "/restore", map[string]string{"password": password, "project": only}, f, &out)
}

// saving shows how much of a backup has come. Nobody knows how much is left.
func saving(save func(io.Writer) error, f *os.File) error {
	return steps.Do(os.Stderr, "Saving the projects", func(s *steps.Step) error {
		s.Done("Saved the projects", "")
		var size written
		size.step = s
		return later(s, save(io.MultiWriter(f, &size)))
	})
}

type written struct {
	step *steps.Step
	n    int64
}

func (w *written) Write(p []byte) (int, error) {
	w.n += int64(len(p))
	w.step.Bytes(w.n, 0)
	w.step.Done("Saved the projects", steps.Size(w.n))
	return len(p), nil
}
