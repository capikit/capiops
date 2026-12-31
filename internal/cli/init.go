package cli

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/capikit/capiops/internal/api"
	"github.com/capikit/capiops/internal/project"
	"github.com/spf13/cobra"
)

func initCmd(o *options) *cobra.Command {
	var name string
	c := &cobra.Command{
		Use: "init [DIRECTORY]", Short: "Make a project in this directory, or in a new one", Args: takes("[DIRECTORY]"),
		Long: "Make a project, which is a directory: go into it, and the commands are about it.\n\n" +
			"Without a directory, it is the one where you are. If there is a project there already, like\n" +
			"one that came from Git, its files stay as they are.\n\n" +
			"With a server in use, say only a name: the project is made there, and nothing here.\n\n" +
			"capiops remembers where each project is, for the web interface, the backup and --project.",
		Example: "  cops init shop\n  cops init\n  cops init ~/work/shop/servers --name shop",
		ValidArgsFunction: func(*cobra.Command, []string, string) ([]string, cobra.ShellCompDirective) {
			return nil, cobra.ShellCompDirectiveFilterDirs
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			at := "."
			if len(args) > 0 {
				at = args[0]
			}
			_, missing := os.Stat(filepath.Join(at, project.HostsFile))
			// Files that are here already are of a project of this computer.
			if there, err := o.login(); err != nil {
				return err
			} else if there != nil && (o.context != "" || there.fromEnv || missing != nil) {
				return o.initThere(cmd, args, name)
			}
			dir, err := filepath.Abs(at)
			if err != nil {
				return err
			}
			if !cmd.Flags().Changed("name") {
				name = nameOf(dir)
			}
			here := *o
			here.context = thisComputer
			return here.opening(true, func(ctx context.Context, c *client, _ []string) error {
				if err := c.home.Do(ctx, http.MethodPost, "/projects", api.NewProject{Name: name, Dir: dir}, nil); err != nil {
					if isCode(err, "exists") {
						return fmt.Errorf("%w. Give this one another name, as in: `cops init %s --name %s-2`", err, at, name)
					}
					return err
				}
				made, err := c.h.Where(name)
				if err != nil {
					return err
				}
				s, result := o.say(), "created"
				if missing == nil {
					result = "added"
					s.done("Project "+name+" ready, with the files that were there", tilde(made))
				} else {
					s.done("Project "+name+" ready", tilde(made))
					s.print("\n")
					s.names(
						[2]string{project.HostsFile, "your hosts"},
						[2]string{"config.yaml", "its settings"},
						[2]string{"tasks/", "your tasks"},
						[2]string{"templates/", "your own starts for new tasks"},
						[2]string{"files/", "the files that they send"},
						[2]string{"modules/", "your own modules"},
					)
				}
				if missing != nil && temporary(made) {
					s.print("\n")
					aside().warn("%s is a temporary directory, that Linux can empty when it restarts.\nFor a project to keep, use another place, like your home directory.", tilde(made))
				}
				var next [][2]string
				if here, err := os.Getwd(); (err != nil || !same(here, made)) && !strings.ContainsAny(made, " '\"$`\\") {
					next = append(next, [2]string{"cd " + tilde(made), "go into it"})
				}
				s.next(append(next, [2]string{"cops host create NAME ADDRESS", "add a host"})...)
				return o.result(outcome{Kind: "project", Name: name, Result: result, Detail: api.OldProject{Dir: made}})
			})(cmd, args)
		},
	}
	c.Flags().StringVar(&name, "name", "", "the `name` of the project (default: the one of the directory)")
	_ = c.RegisterFlagCompletionFunc("name", cobra.NoFileCompletions)
	return c
}

// temporary says whether the system can empty this directory by itself.
func temporary(dir string) bool {
	for _, at := range []string{os.TempDir(), "/tmp", "/var/tmp"} {
		if in, err := filepath.Rel(at, dir); err == nil && filepath.IsLocal(in) {
			return true
		}
	}
	return false
}

// initThere makes a project in the server, where this directory means
// nothing.
func (o *options) initThere(cmd *cobra.Command, args []string, name string) error {
	if len(args) > 0 && name != "" || len(args)+len(name) == 0 || len(args) > 0 && args[0] != nameOf(args[0]) {
		return errors.New("the project will be in the server, so say only its name, as in `cops init shop`. To make one in this computer, add --context local")
	}
	if len(args) > 0 {
		name = args[0]
	}
	return o.outside(func(ctx context.Context, c *client, _ []string) error {
		if err := c.home.Do(ctx, http.MethodPost, "/projects", api.NewProject{Name: name}, nil); err != nil {
			return err
		}
		o.say().done("Project "+name+" ready", "in "+c.at.Name)
		o.say().next([2]string{"cops use " + name, "make the commands be about it"})
		return o.result(outcome{Kind: "project", Name: name, Result: "created"})
	})(cmd, args)
}

var notInName = regexp.MustCompile(`[^a-z0-9_-]+`)

// nameOf is the name of the directory, as a project can have it.
func nameOf(dir string) string {
	return strings.Trim(notInName.ReplaceAllString(strings.ToLower(filepath.Base(dir)), "-"), "-_")
}
