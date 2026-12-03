package targets

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestValidateAcceptsTheCommandsOfTheRules(t *testing.T) {
	t.Parallel()
	good := []Target{
		{Argv: []string{"make", "-C", "policies/x", "lint"}},
		{Argv: []string{"make", "-C", "policies/crates/crates-wasi-test", "check"}},
		{Argv: []string{"cargo", "fmt", "--check", "--manifest-path", "policies/x/Cargo.toml"}},
		{Argv: []string{"bats", "policies/x/e2e/upgrade.bats"}},
	}
	for _, tgt := range good {
		require.NoError(t, tgt.Validate(), "Validate(%v)", tgt)
	}
}

func TestValidateRefusesTheRest(t *testing.T) {
	t.Parallel()
	bad := map[string]Target{
		"empty":            {Argv: nil},
		"a second command": {Argv: []string{"make; x"}},
		"an expansion":     {Argv: []string{"make", "$HOME"}},
		"a glob":           {Argv: []string{"make", "*"}},
		"sneaky":           {Argv: []string{"make", "-C", "../../../etc"}},
		"a parent in it":   {Argv: []string{"make", "-C", "policies/../etc"}},
		"an absolute one":  {Argv: []string{"/bin/sh", "-c", "x"}},
		"NUL":              {[]string{"ma\x00ke"}},
	}
	for name, tgt := range bad {
		require.Error(t, tgt.Validate(), "%s must be refused", name)
	}
}

func TestSafeChecksTheDirectories(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "policies", "x"), 0o755))
	t.Chdir(dir)
	good := Target{Argv: []string{"make", "-C", "policies/x", "lint"}}
	require.NoError(t, good.Safe(), "a directory that exists is safe")
	missing := Target{Argv: []string{"make", "-C", "policies/absent", "lint"}}
	require.Error(t, missing.Safe(), "a directory that does not exist is not safe")
	require.NoError(t, os.WriteFile(filepath.Join(dir, "f"), []byte("x"), 0o644))
	aFile := Target{Argv: []string{"make", "-C", "f", "lint"}}
	require.Error(t, aFile.Safe(), "a file is not a directory for -C")
}

func TestWriteReadRoundTrip(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "targets.json")
	in := []Target{
		{Argv: []string{"make", "-C", "policies/b", "lint"}},
		{Argv: []string{"make", "-C", "policies/a", "lint"}},
		{Argv: []string{"make", "-C", "policies/b", "lint"}}, // the same as the first
	}
	require.NoError(t, WriteFile(path, in))
	got, err := ReadFile(path)
	require.NoError(t, err)
	require.Len(t, got, 2, "want the 2 unique ones")
	assert.Equal(t, "make -C policies/a lint", got[0].String())
}

func TestReadFileRefusesGarbage(t *testing.T) {
	t.Parallel()
	cases := map[string]string{
		"plain lines": "policies/x lint\n",
		"broken json": "{\"argv\":[\"make\"}\n",
		"no argv":     "{\"dir\":\"policies/x\"}\n",
	}
	for name, content := range cases {
		path := filepath.Join(t.TempDir(), "targets.json")
		require.NoError(t, os.WriteFile(path, []byte(content), 0o644))
		_, err := ReadFile(path)
		require.Error(t, err, "%s must be refused", name)
	}
	// A blank line is fine: it carries no command that could be meant as anything.
	path := filepath.Join(t.TempDir(), "targets.json")
	require.NoError(t, os.WriteFile(path, []byte("\n{\"argv\":[\"make\"]}\n"), 0o644))
	ts, err := ReadFile(path)
	require.NoError(t, err)
	assert.Equal(t, []Target{{Argv: []string{"make"}}}, ts, "blank lines are skipped")
}

func TestWriteFileDropsTheInvalidOnes(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "targets.json")
	in := []Target{{[]string{"make; x"}}, {Argv: []string{"make"}}}
	require.NoError(t, WriteFile(path, in))
	b, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.NotContains(t, string(b), ";", "the invalid command must not be in the file")
}
