package prepare

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/moio/hammock/internal/config"
	"github.com/moio/hammock/internal/profile"
)

func conf() config.Config {
	return config.Config{
		Version: config.Version,
		Checkout: config.Checkout{
			Writable: []string{"policies"},
			Protected: []config.Protected{
				{Glob: "**/Cargo.lock", Reason: "the lock file follows Cargo.toml"},
			},
		},
		Sandbox: config.Sandbox{
			Caches:  []string{"$HOME/go/pkg"},
			Created: []string{"$HOME/.cache/go-build"},
		},
		Prompt: config.Prompt{Addendum: "ADDENDUM.md"},
	}
}

func TestRunPreparesTheFilesAndTheCaches(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	require.NoError(t, os.WriteFile("ADDENDUM.md", []byte("## The addendum\n\nwith text.\n"), 0o644))
	t.Cleanup(func() { os.Remove("ADDENDUM.md") })
	pdir := t.TempDir()

	require.NoError(t, Run(Runner{
		Conf: conf(), Base: dir, LLM: "https://upstream", PIDir: pdir,
		Model: "m", LLMAPI: "openai-completions", LLMAPIHeaders: `{"X":"y"}`,
	}))

	// The caches are on the real home directory, and so are the directories
	// that are only created, never granted.
	home, err := os.UserHomeDir()
	require.NoError(t, err)
	assert.DirExists(t, filepath.Join(home, "go", "pkg"), "the cache $HOME/go/pkg must exist")
	assert.DirExists(t, filepath.Join(home, ".cache", "go-build"), "the created $HOME/.cache/go-build must exist")

	// The profile is there, and the prompt carries the bounds and the addendum.
	profileJSON, err := os.ReadFile(filepath.Join(dir, "profile.json"))
	require.NoError(t, err)
	assert.Contains(t, string(profileJSON), "hammock", "the profile holds no run")
	// A directory that is only created must not end up in the profile.
	assert.NotContains(t, string(profileJSON), "go-build", "the profile must not grant a created directory")
	p, err := os.ReadFile(filepath.Join(dir, "prompt.md"))
	require.NoError(t, err)
	for _, want := range []string{"  - policies", "**/Cargo.lock - the lock file follows Cargo.toml", "## The addendum"} {
		assert.Contains(t, string(p), want)
	}

	// The provider configuration of pi points at the proxy of the sandbox.
	models, err := os.ReadFile(filepath.Join(pdir, "models.json"))
	require.NoError(t, err)
	assert.Contains(t, string(models), "http://127.0.0.1:"+profile.ProxyPort+"/llm")
	assert.Contains(t, string(models), "$HAMMOCK_LLM_TOKEN")
}

func TestRunRefusesTheWrongInput(t *testing.T) {
	t.Parallel()
	pdir := t.TempDir()
	full := func() Runner {
		return Runner{Conf: conf(), Base: t.TempDir(), LLM: "https://upstream", PIDir: pdir,
			Model: "m", LLMAPI: "openai-completions", LLMAPIHeaders: `{"X":"y"}`}
	}
	r := full()
	r.Base = ""
	require.Error(t, Run(r), "a run without a directory must be refused")
	r = full()
	r.LLM = ""
	require.Error(t, Run(r), "a run without an upstream must be refused")
	r = full()
	r.Conf = config.Config{}
	require.Error(t, Run(r), "a run without its configuration must be refused")
	r = full()
	r.PIDir = ""
	require.Error(t, Run(r), "a run without the directory of pi must be refused")
	r = full()
	r.LLMAPIHeaders = "not json"
	require.Error(t, Run(r), "headers that are not a JSON object must be refused")
}

func TestRunRefusesAMissingAddendum(t *testing.T) {
	t.Parallel()
	text, err := addendum(config.Config{})
	require.NoError(t, err)
	assert.Empty(t, text, "a configuration without an addendum names none")
	c := conf()
	c.Prompt.Addendum = "no-such-file.md"
	_, err = addendum(c)
	require.Error(t, err, "a missing addendum file must stop the run")
}
