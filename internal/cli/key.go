package cli

import (
	"cmp"
	"context"
	"fmt"

	"github.com/spf13/cobra"
)

func keyCmd(o *options) *cobra.Command {
	var readOnly bool
	create := &cobra.Command{
		Use: "create NAME", Short: "Create a key of yours, for a program, and show it", Args: takes("NAME"),
		Example: "  cops key create backup_script\n  cops key create capiflow --read-only",
		RunE: o.there(o.above, func(ctx context.Context, c *client, args []string) error {
			token, err := c.api.AddKey(ctx, args[0], readOnly)
			if err != nil {
				return err
			}
			o.say().done("Key "+args[0]+" created", "")
			o.say().value("It is not shown again:", token)
			if readOnly {
				o.say().text("It sees everything that you see, and changes nothing.")
			} else {
				o.say().text("It does everything that you do, on all the hosts. Treat it like a password.")
			}
			return nil
		}),
	}
	create.Flags().BoolVar(&readOnly, "read-only", false, "it sees everything and changes nothing")
	return thing("key", "Your keys on the server, for programs and terminals", []string{"api-key", "apikey"},
		&cobra.Command{
			Use: "list", Aliases: []string{"ls"}, Short: "List your keys", Args: takes(),
			RunE: o.there(o.above, func(ctx context.Context, c *client, _ []string) error {
				keys, err := c.api.Keys(ctx)
				if err != nil {
					return err
				}
				rows := [][]string{{"NAME", "STARTS WITH", "ACCESS", "LAST USED"}}
				for _, k := range keys {
					access := "everything"
					if k.ReadOnly {
						access = "read-only"
					}
					rows = append(rows, []string{k.Name, k.Prefix, access, lastUsed(k.Used)})
				}
				return o.list(keys, rows, "No API keys yet. Make one with `cops key create NAME`")
			}),
		},
		create,
		&cobra.Command{
			Use: "delete NAME", Aliases: []string{"rm"}, Short: "Delete a key, which stops working at once", Args: takes("NAME"),
			ValidArgsFunction: first(o.common(func(ctx context.Context, c *client, _ []string, _ string) (out []string) {
				keys, _ := c.api.Keys(ctx)
				for _, k := range keys {
					out = append(out, item(k.Name, k.Prefix))
				}
				return out
			})),
			RunE: o.there(o.above, func(ctx context.Context, c *client, args []string) error {
				keys, err := c.api.Keys(ctx)
				if err != nil {
					return err
				}
				for _, k := range keys {
					if k.Name != args[0] {
						continue
					}
					if interactive() {
						ok, err := confirm("Delete "+k.Name+"?", "What uses this key stops working at once.", "Delete")
						if err != nil || !ok {
							return cmp.Or(err, errUnchanged)
						}
					}
					if err := c.api.DeleteKey(ctx, k.ID); err != nil {
						return err
					}
					o.say().done("Key "+k.Name+" deleted", "it does not work anymore")
					return o.result(outcome{Kind: "key", Name: k.Name, Result: "deleted"})
				}
				return fmt.Errorf("unknown key %q", args[0])
			}),
		},
	)
}
