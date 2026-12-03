package main

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestCommandRouting runs a subcommand through urfave/cli and checks that the
// framework routes it to its action.
func TestCommandRouting(t *testing.T) {
	t.Parallel()
	err := newCommand().Run(context.Background(), []string{"hammock", "ci-fix", "sandbox-check"})
	require.ErrorContains(t, err, "usage: hammock ci-fix sandbox-check")
}
