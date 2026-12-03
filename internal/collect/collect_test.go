package collect

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/moio/hammock/internal/config"
)

func testConfig() Config {
	return Config{
		Repo: "o/r", RunID: "1", Scope: "policies", OutDir: "/out",
		Conf: config.Config{Version: config.Version},
	}
}

func TestValidate(t *testing.T) {
	t.Parallel()
	ok := testConfig()
	require.NoError(t, ok.Validate(), "a complete config must be valid")
	// The pull request fields are optional.
	ok.PRNumber = "12"
	require.NoError(t, ok.Validate())

	err := Config{Scope: "policies"}.Validate()
	require.Error(t, err)
	for _, field := range []string{"Repo", "RunID", "OutDir"} {
		require.ErrorContains(t, err, field, "all the empty required fields must be named")
	}
	missingConf := testConfig()
	missingConf.Conf.Version = 0
	require.ErrorContains(t, missingConf.Validate(), "configuration", "a run without its configuration must be refused")
}

func TestScopeIsAFreeFormName(t *testing.T) {
	t.Parallel()
	for _, s := range []string{"policies", "crates", "wasm-builds.2", "policy-ci"} {
		cfg := testConfig()
		cfg.Scope = s
		require.NoError(t, cfg.Validate(), "scope %q must be accepted", s)
	}
	for _, s := range []string{"", "../escapes", "a b", "-lead", strings.Repeat("x", 65)} {
		cfg := testConfig()
		cfg.Scope = s
		require.Error(t, cfg.Validate(), "scope %q must be refused", s)
	}
}

func TestIgnoreJobs(t *testing.T) {
	t.Parallel()
	c := config.Config{IgnoreJobs: []string{"^my agent"}}
	assert.Equal(t, []string{"^my agent"}, ignoreJobs(c))
	c.IgnoreJobs = nil
	assert.Equal(t, []string{config.IgnoreJobsDefault}, ignoreJobs(c), "the default must apply")
}
