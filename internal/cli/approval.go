package cli

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/capikit/capiops/internal/api"
	"github.com/capikit/capiops/internal/store"
	"github.com/spf13/cobra"
)

// errWaits means that nothing ran, because it waits for another person. A script
// knows it by the exit code.
var errWaits = errors.New("it waits for approval")

const codeWaits = 3

var states = []string{string(store.Waiting), string(store.Approved), string(store.Refused), string(store.Withdrawn), string(store.Expired), string(store.Outdated)}

func approvalCmd(o *options) *cobra.Command {
	var state, reason string
	var check bool
	list := &cobra.Command{
		Use: "list", Aliases: []string{"ls"}, Short: "List what was asked to run on protected hosts, the newest first", Args: takes(),
		Example: "  cops approval list\n  cops approval list --state waiting",
		RunE: o.there(o.with, func(ctx context.Context, c *client, _ []string) error {
			all, err := c.approvals(ctx, state)
			if err != nil {
				return err
			}
			rows := [][]string{{"NUMBER", "ASKED", "WHAT", "HOSTS", "STATE", "BY"}}
			for _, x := range all {
				rows = append(rows, []string{fmt.Sprint(x.ID), x.Asked.Local().Format("2006-01-02 15:04"), shorter(whatOf(x)), fmt.Sprint(len(x.Hosts)), string(x.State), x.Who()})
			}
			return o.list(all, rows, "Nothing here. What waits is only for the hosts of the setting approval: `cops config edit approval production`")
		}),
	}
	list.Flags().StringVar(&state, "state", "", "only the ones in this `state`: "+strings.Join(states, ", "))
	_ = list.RegisterFlagCompletionFunc("state", cobra.FixedCompletions(states, noFiles))
	show := &cobra.Command{
		Use: "show NUMBER", Short: "Show a request, and what it would change", Args: takes("NUMBER"),
		Example:           "  cops approval show 12\n  cops approval show 12 --check",
		ValidArgsFunction: o.approvalNumbers(false),
		RunE: o.there(o.with, func(ctx context.Context, c *client, args []string) error {
			x, err := c.approval(ctx, args[0])
			if err != nil {
				return err
			}
			if !check {
				if o.data() {
					return o.write(x)
				}
				o.say().fields(approvalRows(x))
				return nil
			}
			var started api.Started
			if err := c.Do(ctx, http.MethodPost, fmt.Sprintf("/approvals/%d/check", x.ID), nil, &started); err != nil {
				return err
			}
			_, err = follow(ctx, c, started.ID, true, o.screen(false, false, true))
			return err
		}),
	}
	show.Flags().BoolVar(&check, "check", false, "connect to the hosts and show what would change, without changing it")
	refuse := &cobra.Command{
		Use: "refuse NUMBER", Short: "Refuse a request, or take back your own", Args: takes("NUMBER"),
		Example:           "  cops approval refuse 12 --reason \"not on a Friday\"",
		ValidArgsFunction: o.approvalNumbers(true),
		RunE: o.there(o.with, func(ctx context.Context, c *client, args []string) error {
			x, err := c.approval(ctx, args[0])
			if err != nil {
				return err
			}
			if err := c.Do(ctx, http.MethodPost, fmt.Sprintf("/approvals/%d/refuse", x.ID), api.Reason{Reason: reason}, nil); err != nil {
				return err
			}
			if x, err = c.approval(ctx, args[0]); err != nil {
				return err
			}
			o.say().done(fmt.Sprintf("Request %d was %s", x.ID, x.State), "nothing ran")
			return o.result(outcome{Kind: "approval", Name: fmt.Sprint(x.ID), Result: string(x.State)})
		}),
	}
	refuse.Flags().StringVar(&reason, "reason", "", "why, for who asked, as a `text`")
	return thing("approval", "What waits for another person before it runs on protected hosts", []string{"request", "pending"},
		list, show,
		&cobra.Command{
			Use: "approve NUMBER", Short: "Approve a request, which runs at once", Args: takes("NUMBER"),
			Long: "Approve a request, which runs at once, only once.\n\nIt shows the request and asks before, so it needs a terminal with a person: a script or an AI agent\n" +
				"does not approve. Who asked does not approve it either: another admin of the project has to.",
			ValidArgsFunction: o.approvalNumbers(true),
			RunE: o.there(o.with, func(ctx context.Context, c *client, args []string) error {
				if !interactive() {
					return errors.New("only a person approves: run it in a terminal, or use the browser")
				}
				x, err := c.approval(ctx, args[0])
				if err != nil {
					return err
				}
				s := o.say()
				s.fields(approvalRows(x))
				if x.State != store.Waiting {
					return fmt.Errorf("the request %d does not wait anymore: it is %s", x.ID, x.State)
				}
				s.print("\n")
				yes, about := "Approve and run", "It runs now, on "+count(len(x.Hosts), "host")+". To see first what would change: `cops approval show "+args[0]+" --check`"
				if x.Schedule != "" {
					yes, about = "Approve", "It runs at its times, until it changes."
				}
				ok, err := confirm("Approve it?", about, yes)
				if err != nil || !ok {
					return cmp.Or(err, errUnchanged)
				}
				var started api.Started
				if err := c.unlocked(ctx, func() error {
					return c.Do(ctx, http.MethodPost, fmt.Sprintf("/approvals/%d/approve", x.ID), nil, &started)
				}); err != nil {
					return err
				}
				if started.ID == 0 {
					s.done("Approved", "")
					s.text("The schedule %s runs at its times.", x.Schedule)
					return nil
				}
				s.done("Approved", "")
				s.text("It is the execution %d. Ctrl+C only stops watching it.", started.ID)
				_, err = follow(ctx, c, started.ID, false, o.screen(x.Command != "", false, false))
				return err
			}),
		},
		refuse,
	)
}

func (c *client) approvals(ctx context.Context, state string) (all []store.Approval, err error) {
	return all, c.Do(ctx, http.MethodGet, "/approvals?state="+url.QueryEscape(state), nil, &all)
}

func (c *client) approval(ctx context.Context, number string) (x store.Approval, err error) {
	id, err := strconv.ParseInt(number, 10, 64)
	if err != nil {
		return x, fmt.Errorf("%q is not the number of a request. See them with `cops approval list`", number)
	}
	return x, c.Do(ctx, http.MethodGet, fmt.Sprintf("/approvals/%d", id), nil, &x)
}

func whatOf(x store.Approval) string {
	switch {
	case x.Schedule != "":
		return "schedule " + x.Schedule + ": " + x.Task
	case x.Command != "":
		return "exec: " + x.Command
	}
	return x.Task
}

func approvalRows(x store.Approval) [][]string {
	rows := [][]string{{"request", fmt.Sprint(x.ID)}, {"state", string(x.State)}, {"asked by", x.Who()}, {"asked", x.Asked.Local().Format("2006-01-02 15:04")}}
	add := func(name, value string) {
		if value != "" {
			rows = append(rows, []string{name, value})
		}
	}
	add("reason", x.Reason)
	add("what", whatOf(x))
	add("hosts", strings.Join(x.Hosts, ", "))
	add("protected", strings.Join(x.Protected, ", "))
	add("variables", strings.Join(x.Vars, ", "))
	if x.Sudo {
		add("sudo", "yes")
	}
	made := make([]string, len(x.Files))
	for i, f := range x.Files {
		made[i] = f.File + " " + cut(f.Mark)
	}
	add("made of", strings.Join(made, ", "))
	if x.State == store.Waiting {
		add("until", x.Until.Local().Format("2006-01-02 15:04"))
	}
	if x.Decided != nil && x.State != store.Expired {
		add("answered", x.Decided.Local().Format("2006-01-02 15:04")+", by "+x.Decider())
	}
	add("why", x.Note)
	if x.Run != 0 {
		add("execution", fmt.Sprint(x.Run))
	}
	return rows
}

func (o *options) approvalNumbers(waiting bool) complete {
	return first(o.names(func(ctx context.Context, c *client, _ []string, _ string) (out []string) {
		state := ""
		if waiting {
			state = string(store.Waiting)
		}
		all, _ := c.approvals(ctx, state)
		for _, x := range all {
			out = append(out, item(fmt.Sprint(x.ID), whatOf(x)+", by "+x.Who()))
		}
		return out
	}))
}

// waits tells what to do with a request that was just made, and with --wait
// stays until somebody answers it. Then it is the number of its execution.
func (o *options) waits(ctx context.Context, c *client, err error) (int64, error) {
	var said *api.Error
	if !errors.As(err, &said) || said.Code != api.CodeWaits {
		return 0, err
	}
	number := fmt.Sprint(said.Approval)
	s := aside()
	s.warn("nothing ran yet: %s", said.Message)
	s.text("An admin can approve it with `cops approval approve %s`, or in the browser. To follow it: `cops approval show %s`", number, number)
	if !o.wait {
		if o.data() {
			x, err := c.approval(ctx, number)
			if err != nil {
				return 0, err
			}
			if err := o.write(x); err != nil {
				return 0, err
			}
		}
		return 0, errWaits
	}
	s.text("Waiting for the answer. With Ctrl+C, the request stays there.")
	for {
		select {
		case <-ctx.Done():
			return 0, errWaits
		case <-time.After(askAgain):
		}
		x, err := c.approval(ctx, number)
		switch {
		case ctx.Err() != nil:
			return 0, errWaits
		case err != nil && errors.As(err, &said):
			return 0, err
		case err != nil: // the network comes back
			continue
		}
		switch x.State {
		case store.Waiting:
		case store.Approved:
			s.done("Approved by "+x.Decider(), "")
			return x.Run, nil
		default:
			why := ""
			if x.Note != "" {
				why = ": " + x.Note
			}
			return 0, fmt.Errorf("nothing ran: the request %s is %s%s", number, x.State, why)
		}
	}
}

var askAgain = 2 * time.Second
