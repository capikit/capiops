package cli

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/capikit/capiops/internal/mcp"
)

// The agent starts before there is a project, and sees it as soon as there is.
func TestAgentFindsProject(t *testing.T) {
	t.Setenv(envHome, t.TempDir())
	t.Chdir(t.TempDir())
	a := &agentHome{o: &options{}}
	defer a.close()
	seen := ""
	see := func(_ context.Context, d mcp.Desk) error { seen = d.Project; return nil }
	if err := a.open(t.Context(), "", mcp.NeedProject, see); !errors.Is(err, errNoHome) {
		t.Fatalf("without a project: %v", err)
	}
	here, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	err = a.open(t.Context(), "", mcp.NeedNothing, func(ctx context.Context, d mcp.Desk) error {
		return d.API.CreateProject(ctx, "shop", here)
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := a.open(t.Context(), "", mcp.NeedProject, see); err != nil || seen != "shop" {
		t.Fatalf("%q %v", seen, err)
	}
	if err := a.open(t.Context(), "nope", mcp.NeedProject, see); err == nil {
		t.Error("it took a project that does not exist")
	}
}
