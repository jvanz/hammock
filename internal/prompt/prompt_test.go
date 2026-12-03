package prompt

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/moio/hammock/internal/config"
)

func TestRenderNamesTheBounds(t *testing.T) {
	t.Parallel()
	b, err := render(Data{
		Writable: []string{"policies"},
		Protected: []config.Protected{
			{Glob: "**/Makefile", Reason: "kept by people"},
		},
		Addendum: "## This repository\n\nIt has policies.",
	})
	require.NoError(t, err)
	s := string(b)
	for _, want := range []string{"  - policies", "- **/Makefile - kept by people", "## This repository", "It has policies."} {
		assert.Contains(t, s, want)
	}
	assert.NotContains(t, s, "{{", "the prompt holds an unfilled template")
}

func TestRenderWithoutAddendum(t *testing.T) {
	t.Parallel()
	b, err := render(Data{Writable: []string{"a"}, Protected: []config.Protected{}})
	require.NoError(t, err)
	// An empty addendum must not leave an empty section behind.
	assert.NotContains(t, string(b), "\n\n\n", "an empty addendum must not leave an empty section")
}

func TestWriteReplacesTheOldFile(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "sub", "prompt.md")
	require.NoError(t, Write(path, Data{Writable: []string{"path-one"}}))
	require.NoError(t, Write(path, Data{Writable: []string{"path-two"}}))
	b, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Contains(t, string(b), "path-two", "the second write must replace the file")
	assert.NotContains(t, string(b), "path-one")
}
