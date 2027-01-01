package api

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/capikit/capiops/internal/app"
	"github.com/capikit/capiops/internal/store"
)

func TestSchedules(t *testing.T) {
	ctx := t.Context()
	h := openHome(t, newProject(t), "")
	open := func() *Client {
		srv := httptest.NewServer(Serve(withOwner(t, h), Network{Log: slog.New(slog.DiscardHandler)}))
		t.Cleanup(srv.Close)
		return as(srv.URL, "the-owner")
	}
	all, err := h.Projects()
	if err != nil {
		t.Fatal(err)
	}
	const night = "every day at 03:00"
	path := "/projects/" + all[0] + "/schedules"
	if err := Local(New(h)).Do(ctx, http.MethodGet, path, nil, nil); code(err) != "not_central" {
		t.Error(err)
	}
	c := open()
	in := Schedule{Name: "nightly", Task: "lento", When: "Every  day at 3:00"}
	if err := c.Do(ctx, http.MethodPost, path, in, nil); err != nil {
		t.Fatal(err)
	}
	for want, err := range map[string]error{
		"exists":  c.Do(ctx, http.MethodPost, path, in, nil),
		"invalid": c.Do(ctx, http.MethodPut, path+"/nightly", Schedule{Name: "other", Task: "lento", When: night}, nil),
		// Also when it is paused, or it would only be known much later.
		"invalid ":  c.Do(ctx, http.MethodPut, path+"/nightly", Schedule{Task: "lento", When: night, Hosts: []string{""}, Paused: true}, nil),
		"not_found": c.Do(ctx, http.MethodPut, path+"/other", Schedule{Task: "lento", When: night}, nil),
	} {
		if code(err) != strings.TrimSpace(want) {
			t.Errorf("%s: %v", want, err)
		}
	}
	// Nobody can say that a schedule started what they run.
	var started Started
	if err := c.Do(ctx, http.MethodPost, "/projects/"+all[0]+"/runs", map[string]any{"task": "lento", "check": true, "schedule": "nightly"}, &started); err == nil {
		t.Error("the request said its schedule")
	}
	var got []store.Schedule
	if err := c.Do(ctx, http.MethodGet, path, nil, &got); err != nil || len(got) != 1 || got[0].Next == nil || got[0].Last != nil || got[0].Task != "lento" {
		t.Errorf("%+v %v", got, err)
	}
	if err := c.Do(ctx, http.MethodPut, path+"/nightly", Schedule{Task: "lento", When: night, Paused: true}, nil); err != nil {
		t.Error(err)
	}
	var me app.Me
	if err := c.Do(ctx, http.MethodGet, "/auth/me", nil, &me); err != nil || len(me.Zone) != 6 {
		t.Errorf("%+v %v", me, err)
	}
	if err := c.Do(ctx, http.MethodDelete, path+"/nightly", nil, nil); err != nil {
		t.Error(err)
	}
	if err := c.Do(ctx, http.MethodDelete, path+"/nightly", nil, nil); code(err) != "not_found" {
		t.Error(err)
	}
}
