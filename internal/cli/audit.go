package cli

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/capikit/capiops/internal/store"
	"github.com/spf13/cobra"
)

func auditCmd(o *options) *cobra.Command {
	var (
		user, since, until string
		limit              int
	)
	list := &cobra.Command{
		Use: "list", Aliases: []string{"ls"}, Short: "List the last changes, with who made each one", Args: takes(),
		Long: `List the last changes: users, keys, passwords (never what they are), hosts, files,
settings, schedules. What ran on the hosts is in ` + "`cops execution list`" + `.

It shows all the projects that you are an admin of. With --project, only one.`,
		Example: "  cops audit list --since 7d\n  cops audit list --project shop --user maria",
		RunE: o.above(func(ctx context.Context, c *client, _ []string) error {
			query, empty := url.Values{}, "No changes"
			if o.project != "" {
				query.Set("project", o.project)
				empty += " in " + o.project
			}
			if user != "" {
				query.Set("user", user)
				empty += " by " + user
			}
			for _, x := range []struct {
				name, said string
				day        int
			}{{"since", since, 0}, {"until", until, 1}} {
				if x.said == "" {
					continue
				}
				at, err := ago(x.name, x.said, time.Now(), x.day)
				if err != nil {
					return err
				}
				query.Set(x.name, at.Format(time.RFC3339))
				empty += " " + x.name + " " + x.said
			}
			if limit < 1 || limit > 500 {
				return errors.New("--limit goes from 1 to 500")
			}
			query.Set("limit", strconv.Itoa(limit))
			var all []store.Change
			if err := c.home.Do(ctx, http.MethodGet, "/audit?"+query.Encode(), nil, &all); err != nil {
				return err
			}
			return o.list(all, auditRows(all), empty)
		}),
	}
	list.Flags().StringVar(&user, "user", "", "only by this user, or owner")
	list.Flags().StringVar(&since, "since", "", "only from this `time` on: 7d, 12h, 2026-12-01 or \"2026-12-01 14:00\"")
	list.Flags().StringVar(&until, "until", "", "only until this `time`, written in the same way. A day counts whole")
	list.Flags().IntVar(&limit, "limit", 20, "how many, up to 500")
	_ = list.RegisterFlagCompletionFunc("user", o.userNames())
	for _, name := range []string{"since", "until"} {
		_ = list.RegisterFlagCompletionFunc(name, cobra.FixedCompletions([]string{item("1d", "one day ago"), item("7d", "a week ago"), item("30d", "a month ago")}, noFiles))
	}
	_ = list.RegisterFlagCompletionFunc("limit", cobra.NoFileCompletions)
	return thing("audit", "Who changed what, when and from where", []string{"changes", "log", "record"}, list)
}

// auditRows leaves out where and the project when no line has them, as in the
// computer of one person.
func auditRows(all []store.Change) [][]string {
	from := slices.ContainsFunc(all, func(c store.Change) bool { return c.Address != "" })
	in := slices.ContainsFunc(all, func(c store.Change) bool { return c.Project != "" })
	row := func(when, who, address, project, what, change string) []string {
		out := []string{when, who}
		if from {
			out = append(out, address)
		}
		if in {
			out = append(out, project)
		}
		return append(out, what, change)
	}
	rows := [][]string{row("WHEN", "WHO", "FROM", "PROJECT", "WHAT", "CHANGE")}
	for _, c := range all {
		rows = append(rows, row(c.At.Local().Format("2006-01-02 15:04"), c.Who(), c.Address, c.Project, strings.TrimSpace(c.Action+" "+c.Target), changeText(c)))
	}
	return rows
}

func changeText(c store.Change) string {
	before, after := cut(c.Before), cut(c.After)
	out := after
	switch {
	case before != "" && after != "":
		out = before + " → " + after
	case before != "":
		out = "it was " + before
	}
	if c.Detail != "" && out != "" {
		out += ", "
	}
	return out + c.Detail
}

var isMark = regexp.MustCompile(`^[0-9a-f]{64}$`)

// cut gives the start of a fingerprint, that is enough to compare, or any
// other value as it is.
func cut(s string) string {
	if isMark.MatchString(s) {
		return s[:12]
	}
	return s
}

var (
	daysAgo = regexp.MustCompile(`^([0-9]{1,5})d$`)
	timeOf  = []string{time.DateOnly, "2006-01-02 15:04", "2006-01-02T15:04", time.RFC3339}
)

// ago understands a time of this computer, or how long before now. Of a day it
// is the start or, with 1, the end.
func ago(flag, s string, now time.Time, day int) (time.Time, error) {
	if m := daysAgo.FindStringSubmatch(s); m != nil {
		n, _ := strconv.Atoi(m[1])
		return now.AddDate(0, 0, -n), nil
	}
	if d, err := time.ParseDuration(s); err == nil && d > 0 {
		return now.Add(-d), nil
	}
	for _, layout := range timeOf {
		if t, err := time.ParseInLocation(layout, s, time.Local); err == nil {
			if layout == time.DateOnly {
				t = t.AddDate(0, 0, day)
			}
			return t, nil
		}
	}
	return time.Time{}, errors.New("--" + flag + ` takes how long ago, like 7d or 12h, or a day, like 2026-12-01 or "2026-12-01 14:00"`)
}
