package cli

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"path"
	"strings"

	"github.com/capikit/capiops/internal/api"
	"github.com/capikit/capiops/internal/project"
	"github.com/spf13/cobra"
)

func templateCmd(o *options) *cobra.Command {
	return thing("template", "Ready tasks, to start new ones from", nil,
		&cobra.Command{
			Use: "list", Aliases: []string{"ls"}, Short: "List the templates, yours and the ones of capiops", Args: takes(),
			RunE: o.perhaps(func(ctx context.Context, c *client, _ []string) error {
				all, err := c.templates(ctx)
				if err != nil {
					return err
				}
				rows := [][]string{{"TEMPLATE", "FROM", "DESCRIPTION"}}
				for _, t := range all {
					from, about := "capiops", t.Description
					if t.Mine {
						from = "templates/"
					}
					if t.Error != "" {
						about = "has a mistake: " + t.Error
					}
					rows = append(rows, []string{t.Name, from, about})
				}
				return o.list(all, rows, "")
			}),
		},
		&cobra.Command{
			Use: "show NAME", Short: "Print a template", Args: takes("NAME"), ValidArgsFunction: o.templateNames(),
			Example: "  cops template show nginx\n  cops template show nginx > templates/nginx.yaml   # to have your own",
			RunE: o.perhaps(func(ctx context.Context, c *client, args []string) error {
				text, err := c.template(ctx, args[0], "")
				if err != nil {
					return err
				}
				o.say().print(text)
				return o.result(source{Name: args[0], Text: text})
			}),
		},
	)
}

func taskCreateCmd(o *options) *cobra.Command {
	var from string
	c := &cobra.Command{
		Use: "create NAME", Short: "Start a new task in your editor, from zero or from a template", Args: takes("NAME"),
		Long: `Start a new task in your editor. NAME is the name of the task. It starts almost
empty or, with --from, as a copy of a template: see them with
` + "`cops template list`" + `.

The file goes to tasks/, or to a directory in it, as in web/shop. The
directory is not part of the name.`,
		Example:           "  cops task create shop\n  cops task create web/shop --from nginx",
		ValidArgsFunction: cobra.NoFileCompletions,
		RunE: o.with(func(ctx context.Context, c *client, args []string) error {
			name := path.Base(args[0])
			file := "tasks/" + strings.ReplaceAll(args[0], " ", "-") + ".yaml"
			tasks, err := c.tasks(ctx)
			if err != nil {
				return err
			}
			for _, t := range tasks {
				if t.Name == name {
					return fmt.Errorf("the task %q already exists: use `cops task edit %s`", name, shown(name))
				}
				if t.File == file {
					return fmt.Errorf("%s already exists, with the task %q", file, t.Name)
				}
			}
			text, err := c.template(ctx, from, name)
			if err != nil {
				return err
			}
			return c.edit(ctx, file, text, from != project.EmptyTemplate)
		}),
	}
	c.Flags().StringVar(&from, "from", project.EmptyTemplate, "the `template` to start from")
	_ = c.RegisterFlagCompletionFunc("from", func(cmd *cobra.Command, _ []string, typed string) ([]string, cobra.ShellCompDirective) {
		return o.templateNames()(cmd, nil, typed)
	})
	return c
}

func (c *client) templates(ctx context.Context) (all []project.Template, err error) {
	return all, c.near().Do(ctx, http.MethodGet, "/templates", nil, &all)
}

func (c *client) template(ctx context.Context, name, as string) (string, error) {
	var f api.File
	err := c.near().Do(ctx, http.MethodGet, "/templates/"+url.PathEscape(name)+"?as="+url.QueryEscape(as), nil, &f)
	return f.Text, err
}

func (o *options) templateNames() complete {
	return first(o.offer(o.anywhere, func(ctx context.Context, c *client, _ []string, _ string) (out []string) {
		all, _ := c.templates(ctx)
		for _, t := range all {
			if t.Name != project.EmptyTemplate {
				out = append(out, item(t.Name, t.Description))
			}
		}
		return out
	}))
}
