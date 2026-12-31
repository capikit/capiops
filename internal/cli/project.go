package cli

import (
	"context"
	"fmt"
	"net/http"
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
					fmt.Fprintln(os.Stderr, "\n"+b)
				}
				return nil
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
