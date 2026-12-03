package execx

import (
	"context"
	"os/exec"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestRunStopsWithSIGTERM(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
	defer cancel()
	// The shell traps SIGTERM and exits 42: SIGKILL would give no such code.
	cmd := exec.CommandContext(ctx, "sh", "-c", "trap 'exit 42' TERM; while :; do sleep 0.05; done")
	err := Run(ctx, cmd)
	require.ErrorIs(t, err, context.DeadlineExceeded)
	require.Equal(t, 42, cmd.ProcessState.ExitCode(), "the process must get SIGTERM first")
}
