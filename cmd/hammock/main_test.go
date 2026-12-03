package main

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestCommandRouting runs a subcommand through urfave/cli and checks that the
// framework routes it to its action.
func TestCommandRouting(t *testing.T) {
	t.Parallel()
	err := newCommand().Run(context.Background(), []string{"hammock", "ci-fix", "sandbox-check"})
	require.ErrorContains(t, err, "usage: hammock ci-fix sandbox-check")
}

func TestDurationEnv(t *testing.T) {
	t.Setenv("HAMMOCK_TEST_TIMEOUT", "")
	d, err := durationEnv("HAMMOCK_TEST_TIMEOUT", time.Minute)
	require.NoError(t, err)
	assert.Equal(t, time.Minute, d, "an unset variable gives the default")
	t.Setenv("HAMMOCK_TEST_TIMEOUT", "5m")
	d, err = durationEnv("HAMMOCK_TEST_TIMEOUT", time.Minute)
	require.NoError(t, err)
	assert.Equal(t, 5*time.Minute, d)
	for _, bad := range []string{"soon", "-1m", "0"} {
		t.Setenv("HAMMOCK_TEST_TIMEOUT", bad)
		_, err = durationEnv("HAMMOCK_TEST_TIMEOUT", time.Minute)
		require.ErrorContains(t, err, "HAMMOCK_TEST_TIMEOUT", "%q must be an error", bad)
	}
}
