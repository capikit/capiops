package cli

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"os"

	"github.com/capikit/capiops/internal/api"
	"github.com/spf13/cobra"
)

func projectCmd(o *options) *cobra.Command {
	return thing("project", "Your projects, each one a directory with its servers and tasks", nil,
		&cobra.Command{
			Use: "list", Aliases: []string{"ls"}, Short: "List the projects", Args: takes(),
			RunE: o.above(func(ctx context.Context, c *client, _ []string) error {
				all, err := c.projects(ctx)
				if err != nil {
					return err
				}
				rows := [][]string{{"PROJECT", "HOSTS", "LAST EXECUTION", "DIRECTORY"}}
				var broken []string
				for _, p := range all {
					hosts, last := fmt.Sprint(p.Hosts), "never"
					if p.Error != "" {
						hosts, broken = "?", append(broken, fmt.Sprintf("%s: %s", p.Name, p.Error))
					}
					if p.Last != nil {
						last = p.Last.Started.Local().Format("2006-01-02 15:04")
					}
					rows = append(rows, []string{p.Name, hosts, last, tilde(p.Dir)})
				}
				if o.data() {
					return o.write(all)
				}
				showTable(os.Stdout, o.pretty(), rows)
				for _, b := range broken {
					aside().warn("%s", b)
				}
				return nil
			}),
		},
		&cobra.Command{
			Use: "delete NAME", Aliases: []string{"rm", "remove"}, Short: "Take a project out of the list, without deleting its files", Args: takes("NAME"),
			Long:              "Take a project out of the list, also when its directory is not there anymore. No file is deleted:\nto bring it back, run `cops init` in its directory. One that capiops keeps itself, as all in a\nserver, does not have another directory, and stays.",
			ValidArgsFunction: first(o.projectNames()),
			RunE: o.above(func(ctx context.Context, c *client, args []string) error {
				var old api.OldProject
				if err := c.home.Do(ctx, http.MethodDelete, "/projects/"+url.PathEscape(args[0]), nil, &old); err != nil {
					return err
				}
				o.say().done("Project "+args[0]+" is not in the list anymore", "")
				if old.Dir != "" {
					o.say().text("Its files were not changed, in %s. To bring it back, run `cops init --name %s` there.", tilde(old.Dir), args[0])
				}
				return o.result(outcome{Kind: "project", Name: args[0], Result: "deleted", Detail: old})
			}),
		},
	)
}

func (c *client) projects(ctx context.Context) (all []api.Project, err error) {
	return all, c.home.Do(ctx, http.MethodGet, "/projects", nil, &all)
}

func (o *options) projectNames() complete {
	return o.common(func(ctx context.Context, c *client, _ []string, _ string) (out []string) {
		all, _ := c.projects(ctx)
		for _, p := range all {
			out = append(out, item(p.Name, count(p.Hosts, "host")))
		}
		return out
	})
}
