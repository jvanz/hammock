package profile

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/moio/hammock/internal/config"
)

// conf loads the configuration of this repository, which must keep rendering
// the profile that the workflow used before the profile became generated.
func conf(t *testing.T) config.Config {
	t.Helper()
	c, err := config.Load(filepath.Join("testdata", "ci-fix.json"))
	require.NoError(t, err, "the configuration of the repository must load")
	return c
}

// TestMatchesTheGoldenProfile compares the generated profile with the profile
// that this repository used before. When the golden file has to change, keep
// in mind that the base of the profile is what holds the sandbox together.
func TestMatchesTheGoldenProfile(t *testing.T) {
	t.Parallel()
	golden, err := os.ReadFile(filepath.Join("testdata", "golden.json"))
	require.NoError(t, err)
	got, err := Render(Input{Conf: conf(t), Upstream: "https://api.githubcopilot.com",
		Description: "Sandbox of the AI agent that proposes a fix for a failing Renovate pull request"})
	require.NoError(t, err)
	assert.JSONEq(t, string(golden), string(got), "the profile drifted from the golden one")
}

func TestDescribe(t *testing.T) {
	t.Parallel()
	b, err := Render(Input{Conf: conf(t), Upstream: "https://upstream", Description: "a test run"})
	require.NoError(t, err)
	assert.Contains(t, string(b), `"a test run"`, "the description must be in the file")
}

func TestRefusesTheWrongInput(t *testing.T) {
	t.Parallel()
	_, err := Render(Input{Conf: conf(t), Upstream: ""})
	require.Error(t, err, "a profile without an upstream must be refused")
	_, err = Render(Input{Conf: config.Config{}, Upstream: "https://up"})
	require.Error(t, err, "a profile without a configuration must be refused")
}

func TestWriteReplacesTheOldFile(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "profile.json")
	in := Input{Conf: conf(t), Upstream: "https://upstream", Description: "first"}
	require.NoError(t, Write(path, in))
	in.Description = "second"
	require.NoError(t, Write(path, in))
	b, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Contains(t, string(b), "second", "the second write must replace the file")
	assert.NotContains(t, string(b), "first")
}
