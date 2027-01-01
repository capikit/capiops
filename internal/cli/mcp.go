package cli

import (
	"cmp"
	"context"
	"errors"
	"os"
	"sync"

	"github.com/capikit/capiops/internal/app"
	"github.com/capikit/capiops/internal/mcp"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

func mcpCmd(o *options) *cobra.Command {
	return &cobra.Command{
		Use: "mcp", Short: "Answer an AI agent, which is who starts this command", Args: takes(),
		Long: `Talk to an AI agent in the Model Context Protocol, over stdin and stdout.
The agent starts this command, not you. It reads the project of the directory
where it is, writes tasks and runs them, as you do in the terminal. It never sees
a password.

In Claude Code, run this once:

  claude mcp add --scope user capiops -- cops mcp`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if term.IsTerminal(int(os.Stdin.Fd())) {
				return errors.New("an AI agent starts this command, not you. To add it to Claude Code: `claude mcp add --scope user capiops -- cops mcp`")
			}
			home := &agentHome{o: o}
			err := mcp.New(version, home.open, false).Run(cmd.Context(), &sdk.StdioTransport{})
			return errors.Join(err, home.close())
		},
	}
}

// agentHome is what an agent works in. It stays open between the calls, because
// what one of them starts goes on after it.
type agentHome struct {
	o    *options
	mu   sync.Mutex
	here *client // of this computer
}

func (a *agentHome) open(ctx context.Context, name string, need mcp.Need, do func(context.Context, mcp.Desk) error) error {
	c, name, err := a.find(ctx, name, need)
	if err != nil {
		return err
	}
	return c.explain(do(ctx, mcp.Desk{Project: name, API: c.api}))
}

func (a *agentHome) find(ctx context.Context, name string, need mcp.Need) (*client, string, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	o := *a.o
	o.quiet = true // nobody can answer a question
	o.project = cmp.Or(name, o.project)
	at, err := o.login() // it can change between two calls
	if err != nil {
		return nil, "", err
	}
	c := &client{at: at}
	if at != nil {
		c.api = at.dial()
	} else {
		if a.here == nil {
			h, err := openHome(need == mcp.NeedNothing)
			if err != nil {
				return nil, "", err
			}
			a.here = &client{api: h.For(app.By{Who: app.Owner}), h: h}
		}
		c = a.here
		if !c.h.Busy() { // a run can need the vault until it ends
			c.recall(ctx)
		}
	}
	if need != mcp.NeedProject {
		return c, "", nil
	}
	name, err = o.pick(ctx, c)
	return c, name, err
}

// close stops what still runs.
func (a *agentHome) close() error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.here == nil {
		return nil
	}
	return a.here.h.Close()
}

func (c *client) explain(err error) error {
	if c.at != nil {
		return c.at.explain(err)
	}
	return err
}
