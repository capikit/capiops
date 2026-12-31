package cli

import (
	_ "embed"
	"errors"
	"io"
	"os"

	"github.com/capikit/capiops/internal/lsp"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

//go:embed editor/capiops.lua
var nvimPlugin string

func lspCmd() *cobra.Command {
	c := &cobra.Command{
		Use: "lsp", Short: "Answer your editor, which is who starts this command", SuggestFor: []string{"editor", "nvim"}, Args: cobra.ArbitraryArgs,
		Long: `Talk to the editor in the Language Server Protocol, over stdin and stdout.
The editor starts this command, not you.

In Neovim with LazyVim, run this once:

  cops lsp nvim > ~/.config/nvim/lua/plugins/capiops.lua`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) > 0 {
				return onlyGroup(cmd, args)
			}
			if term.IsTerminal(int(os.Stdin.Fd())) {
				return errors.New("your editor starts this command, not you. For Neovim with LazyVim: `cops lsp nvim > ~/.config/nvim/lua/plugins/capiops.lua`")
			}
			return lsp.Serve(cmd.Context(), os.Stdin, os.Stdout, version)
		},
	}
	c.Flags().Bool("stdio", true, "it is always so; some editors pass this option")
	_ = c.Flags().MarkHidden("stdio")
	c.AddCommand(&cobra.Command{
		Use: "nvim", Short: "Print the setup for Neovim with LazyVim", Args: takes(),
		RunE: func(cmd *cobra.Command, _ []string) error {
			_, err := io.WriteString(cmd.OutOrStdout(), nvimPlugin)
			return err
		},
	})
	return c
}
