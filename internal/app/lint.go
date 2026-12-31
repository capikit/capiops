package app

import (
	"context"
	"fmt"
	"os"
	"slices"

	"github.com/capikit/capiops/internal/project"
	"github.com/capikit/capiops/internal/secret"
)

// Lint reads the files of the project as a run would: all of them, or only some.
func (a *App) Lint(ctx context.Context, only []string) ([]project.Problem, error) {
	secrets, err := a.SecretsKnown(ctx)
	if err != nil {
		return nil, err
	}
	out := []project.Problem{}
	all := (&project.Project{Dir: a.Dir}).Files()
	for _, name := range only {
		if !slices.Contains(all, name) {
			return nil, Invalid(fmt.Errorf("%s is not a file of this project that capiops reads", name))
		}
	}
	for _, name := range all {
		if len(only) > 0 && !slices.Contains(only, name) {
			continue
		}
		text, err := os.ReadFile(project.Path(a.Dir, name))
		if err != nil {
			return nil, err
		}
		out = append(out, project.Problems(a.Dir, name, string(text), secrets)...)
	}
	return out, nil
}

// SecretsKnown works with the vault closed: only the values are sealed.
func (a *App) SecretsKnown(ctx context.Context) ([]secret.About, error) {
	all, err := a.Store.Secrets(ctx)
	out := make([]secret.About, 0, len(all))
	for _, s := range all {
		out = append(out, s.About())
	}
	return out, err
}
