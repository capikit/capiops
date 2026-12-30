package cli

import (
	"context"
	"errors"
	"net/http"
	"os"
	"testing"

	"github.com/capikit/capiops/internal/api"
)

// The agent starts before there is a project, and sees it as soon as there is.
func TestAgentFindsProject(t *testing.T) {
	t.Setenv(envHome, t.TempDir())
	t.Chdir(t.TempDir())
	a := &agentHome{o: &options{}}
	defer a.close()
	seen := ""
	see := func(_ context.Context, d api.Desk) error { seen = d.Project; return nil }
	if err := a.open(t.Context(), "", api.NeedProject, see); !errors.Is(err, errNoHome) {
		t.Fatalf("without a project: %v", err)
	}
	here, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	err = a.open(t.Context(), "", api.NeedNothing, func(ctx context.Context, d api.Desk) error {
		return d.Home.Do(ctx, http.MethodPost, "/projects", api.NewProject{Name: "shop", Dir: here}, nil)
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := a.open(t.Context(), "", api.NeedProject, see); err != nil || seen != "shop" {
		t.Fatalf("%q %v", seen, err)
	}
	if err := a.open(t.Context(), "nope", api.NeedProject, see); err == nil {
		t.Error("it took a project that does not exist")
	}
}
