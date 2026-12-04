package agent

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/moio/hammock/internal/config"
	"github.com/moio/hammock/internal/text"
)

func TestValidate(t *testing.T) {
	t.Parallel()
	conf := config.Config{Version: config.Version}
	full := Config{
		Profile: "/profile.json", PIPrefix: "/pi", LogsDir: "/logs", OutDir: "/out",
		PromptFile: "/p.md", Model: "m", PIDir: "/pi", Log: io.Discard, Conf: conf,
	}
	require.NoError(t, full.Validate(), "a complete config must be valid")
	err := Config{}.Validate()
	require.Error(t, err, "an empty config must be invalid")
	for _, field := range []string{"Profile", "PIPrefix", "LogsDir", "OutDir", "PromptFile", "Model", "PIDir", "Log", "Conf"} {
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
	require.ErrorIs(t, stream(in, failWriter{}, io.Discard), assert.AnError)
	assert.Zero(t, in.Len(), "the pipe must be read to the end, so that pi never blocks")
}

func TestStreamLogsProgress(t *testing.T) {
	t.Parallel()
	const event = `{"type":"tool_execution_start","toolName":"bash","args":{"command":"ls"}}`
	var jsonl, log strings.Builder
	require.NoError(t, stream(strings.NewReader(event+"\nnot json\n"), &jsonl, &log))
	assert.Equal(t, 2, strings.Count(jsonl.String(), "\n"), "every line goes to the session file")
	assert.Contains(t, jsonl.String(), "not json")
	assert.Equal(t, "[agent] bash: ls\n", log.String(), "only the events go to the log")
}

func TestWriteStatusLogsTheError(t *testing.T) {
	t.Parallel()
	var log strings.Builder
	cfg := Config{OutDir: t.TempDir(), Log: &log}
	status, err := writeStatus(cfg, StatusError, assert.AnError)
	require.NoError(t, err)
	assert.Equal(t, StatusError, status)
	assert.Contains(t, log.String(), text.ProcPrefix+"error: "+assert.AnError.Error())
	b, err := os.ReadFile(filepath.Join(cfg.OutDir, "status"))
	require.NoError(t, err)
	assert.Equal(t, StatusError, string(b))
}
