package agent

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/moio/hammock/internal/config"
)

func TestValidate(t *testing.T) {
	t.Parallel()
	conf := config.Config{Version: config.Version}
	full := Config{LogsDir: "/logs", OutDir: "/out", PromptFile: "/p.md", Model: "m", PIDir: "/pi", Conf: conf}
	require.NoError(t, full.Validate(), "a complete config must be valid")
	err := Config{}.Validate()
	require.Error(t, err, "an empty config must be invalid")
	for _, field := range []string{"LogsDir", "OutDir", "PromptFile", "Model", "PIDir", "Conf"} {
		require.ErrorContains(t, err, field, "the error must name %s", field)
	}
}

func TestReadSummary(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	cfg := Config{OutDir: dir}
	assert.Empty(t, readSummary(cfg), "an absent summary must be empty")
	require.NoError(t, os.WriteFile(filepath.Join(dir, "summary.md"), []byte("the fix\n"), 0o644))
	assert.Equal(t, "the fix\n", readSummary(cfg))
	// A summary that is only whitespace is no summary.
	require.NoError(t, os.WriteFile(filepath.Join(dir, "summary.md"), []byte("  \n"), 0o644))
	assert.Empty(t, readSummary(cfg), "a whitespace summary must be empty")
}

type failWriter struct{}

func (failWriter) Write([]byte) (int, error) { return 0, assert.AnError }

func TestStreamDrainsAfterWriteError(t *testing.T) {
	t.Parallel()
	in := strings.NewReader("{\"type\":\"x\"}\n{\"type\":\"y\"}\n")
	require.ErrorIs(t, stream(in, failWriter{}), assert.AnError)
	assert.Zero(t, in.Len(), "the pipe must be read to the end, so that pi never blocks")
}
