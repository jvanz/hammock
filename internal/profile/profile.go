// Package profile renders the profile of the nono sandbox from the
// configuration of the run.
//
// The base of the profile is built in: it holds the parts that are not open
// for tuning, because they are what keeps the agent inside the sandbox. The
// values of the configuration only add what the build of the repository needs:
// the groups of its toolchains, the files that its tools read, the caches that
// they write, and the hosts of its package registries.
package profile

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/moio/hammock/internal/config"
)

// Input is everything one profile needs.
type Input struct {
	Conf config.Config
	// Upstream is the endpoint of the model provider, which the proxy of the
	// sandbox forwards to.
	Upstream string
	// Description describes the run in the file, for the person who reads it.
	Description string
}

// GitHubDomains are the hosts that every run needs, on top of the ones of the
// configuration: the code that the agent builds fetches modules and crates
// from the package registries and from the GitHub releases of their tools.
//
//nolint:gochecknoglobals // read-only table
var GitHubDomains = []string{"github.com", "codeload.github.com", "objects.githubusercontent.com"}

// ProxyPort is the port on which the agent inside the sandbox reaches the
// proxy of nono. The provider configuration of pi names it, and the run of the
// sandbox fixes the proxy to it. A fixed port keeps the two from drifting
// apart.
const ProxyPort = "18080"

// envBuiltIn keeps the values that every run needs: the settings of the
// runner, and the settings of the run itself. The settings of the toolchains
// of the build come from the configuration of the repository.
//
//nolint:gochecknoglobals // read-only table
var envBuiltIn = []string{
	"PATH", "HOME", "USER", "LOGNAME", "LANG", "LC_*", "TERM", "TZ", "CI",
	"HAMMOCK_OUT", "HAMMOCK_LOGS", "HAMMOCK_PROMPT", "HAMMOCK_MODEL", "HAMMOCK_PI_DIR", "HAMMOCK_CONFIG",
	// The payload of the sandbox that the run checks reads these.
	"HAMMOCK_CANARY", "HAMMOCK_WRITABLE", "HAMMOCK_DOMAIN",
}

// groupsBuiltIn are the groups of the sandbox that every run needs, no matter
// what the repository builds: the tool that drives the agent runs on Node, and
// it reads and writes git configuration.
//
//nolint:gochecknoglobals // read-only table
var groupsBuiltIn = []string{"node_runtime", "git_config", "linux_temp_read"}

// Render builds the profile and returns it as the JSON file for nono.
func Render(in Input) ([]byte, error) {
	if in.Upstream == "" {
		return nil, fmt.Errorf("the profile needs the URL of the model provider")
	}
	if in.Conf.Version != config.Version {
		return nil, fmt.Errorf("the profile needs the configuration of the run")
	}
	allow := make([]string, 0, len(in.Conf.Checkout.Writable)+len(in.Conf.Sandbox.Caches))
	for _, w := range in.Conf.Checkout.Writable {
		allow = append(allow, "$WORKDIR/"+w)
	}
	allow = append(allow, in.Conf.Sandbox.Caches...)

	profile := map[string]any{
		"extends": "default",
		"meta": map[string]any{
			"name":        "hammock",
			"description": in.Description,
		},
		"groups": map[string]any{
			// The groups of the repository first, so that the order of the file
			// follows the order of the configuration.
			"include": slices.Concat(in.Conf.Sandbox.Groups, groupsBuiltIn),
		},
		"security": map[string]any{
			"signal_mode":          "isolated",
			"capability_elevation": false,
		},
		"linux": map[string]any{
			"af_unix_mediation": "pathname",
		},
		"filesystem": map[string]any{
			"allow": allow,
			"read":  in.Conf.Sandbox.Read,
		},
		"environment": map[string]any{
			"allow_vars": slices.Concat(envBuiltIn, in.Conf.Sandbox.Env),
			"set_vars":   map[string]string{"GIT_CONFIG_NOSYSTEM": "1"},
		},
		"network": map[string]any{
			"block": false,
			// The values of the validated configuration are already clean; the
			// built-in hosts go last, and never on top of the values of one run.
			"allow_domain": slices.Concat(in.Conf.Sandbox.Domains, GitHubDomains),
			"credentials":  []string{"llm"},
			"custom_credentials": map[string]any{
				"llm": map[string]string{ //nolint:gosec // env:// names the variable of the key, not a key
					"upstream":          in.Upstream,
					"credential_key":    "env://HAMMOCK_LLM_KEY",
					"env_var":           "HAMMOCK_LLM_TOKEN",
					"inject_header":     "Authorization",
					"credential_format": "Bearer {}",
				},
			},
		},
		"workdir": map[string]any{"access": "read"},
	}
	return json.MarshalIndent(profile, "", "  ")
}

// Write writes the profile file of path, with its parent directory. A file
// that is already there is replaced.
func Write(path string, in Input) error {
	b, err := Render(in)
	if err != nil {
		return err
	}
	if err = os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o600)
}
