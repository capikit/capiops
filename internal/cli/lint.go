package cli

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/capikit/capiops/internal/project"
	"github.com/spf13/cobra"
)

func lintCmd(o *options) *cobra.Command {
	var strict bool
	cmd := &cobra.Command{
		Use: "lint [FILE]...", SuggestFor: []string{"check"}, Short: "Look for mistakes in the project files, without connecting to anything",
		Example: "  cops lint\n  cops lint tasks/site.yaml\n  cops lint --strict",
		ValidArgsFunction: func(*cobra.Command, []string, string) ([]string, cobra.ShellCompDirective) {
			return []string{"yaml"}, cobra.ShellCompDirectiveFilterFileExt
		},
		RunE: o.with(func(ctx context.Context, c *client, args []string) error {
			q := url.Values{}
			for _, f := range args {
				q.Add("file", c.inProject(f))
			}
			var all []project.Problem
			if err := c.Do(ctx, http.MethodGet, "/lint?"+q.Encode(), nil, &all); err != nil {
				return err
			}
			wrong := 0
			if o.data() {
				if err := o.write(all); err != nil {
					return err
				}
			}
			for _, p := range all {
				kind := o.paint(notice, "warning")
				if !p.Warning {
					kind = o.paint(bad, "error")
					wrong++
				}
				if o.data() {
					continue
				}
				rule := ""
				if p.Rule != "" {
					rule = " [" + p.Rule + "]"
				}
				fmt.Printf("%s:%d: %s: %s%s\n", p.File, p.Line, kind, p.Message, rule)
			}
			if wrong > 0 || strict && len(all) > 0 {
				return errFailed
			}
			if len(all) == 0 && !o.data() {
				if o.pretty() {
					fmt.Print(o.paint(good, "✓") + " ")
				}
				fmt.Println("All good.")
			}
			return nil
		}),
	}
	cmd.Flags().BoolVar(&strict, "strict", false, "end with an error for a warning too, as before a commit")
	return cmd
}

// inProject is the name that a file of this directory has in the project.
func (c *client) inProject(file string) string {
	if c.at != nil {
		return file // of the server
	}
	if at, err := filepath.Abs(file); err == nil {
		if _, err := os.Stat(at); err == nil {
			if name, err := filepath.Rel(c.dir, at); err == nil && !strings.HasPrefix(name, "..") {
				return filepath.ToSlash(name)
			}
		}
	}
	return file
}
