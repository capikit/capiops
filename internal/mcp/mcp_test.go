package mcp

import (
	"context"
	"strings"
	"testing"

	"github.com/google/jsonschema-go/jsonschema"
)

// What the tools do is tested in internal/api, with the two doors together.

func TestAgentToolBreaks(t *testing.T) {
	broken := tools{need: NeedNothing, open: func(context.Context, string, Need, func(context.Context, Desk) error) error { panic("a password") }}
	if out, err := answer(t.Context(), broken, nil, &jsonschema.Schema{}, func(context.Context, Desk, struct{}) (any, error) { return nil, nil }); err == nil || out != "" || strings.Contains(err.Error(), "password") {
		t.Errorf("%q %v", out, err)
	}
}
