package collect

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/moio/hammock/internal/config"
)

func testConfig() Config {
	return Config{
		Repo: "o/r", RunID: "1", OutDir: "/out",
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

	err := Config{}.Validate()
	require.Error(t, err)
	for _, field := range []string{"Repo", "RunID", "OutDir"} {
		require.ErrorContains(t, err, field, "all the empty required fields must be named")
	}
	missingConf := testConfig()
	missingConf.Conf.Version = 0
	require.ErrorContains(t, missingConf.Validate(), "configuration", "a run without its configuration must be refused")
}

func TestIgnoreJobs(t *testing.T) {
	t.Parallel()
	c := config.Config{IgnoreJobs: []string{"^my agent"}}
	assert.Equal(t, []string{"^my agent"}, ignoreJobs(c))
	c.IgnoreJobs = nil
	assert.Equal(t, []string{config.IgnoreJobsDefault}, ignoreJobs(c), "the default must apply")
}
