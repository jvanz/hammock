package config

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func testConfig() Config {
	return Config{
		Version: 1,
		Checkout: Checkout{
			Writable: []string{"policies"},
			Protected: []Protected{
				{Glob: "**/Makefile", Reason: "kept by people"},
				{Glob: "**/Cargo.lock", Reason: "follows Cargo.toml"},
			},
		},
		Sandbox: Sandbox{
			Groups:  []string{"go_runtime"},
			Read:    []string{"/opt/hostedtoolcache", "$HOME/.kwctl"},
			Caches:  []string{"$HOME/go/pkg/mod"},
			Env:     []string{"GOFLAGS"},
			Domains: []string{"proxy.golang.org"},
		},
		Prompt:      Prompt{Addendum: ".github/hammock/ci-fix-prompt.md"},
		PullRequest: PullRequest{Label: "kind", TitlePrefix: "chore:", Signoff: true, Author: Author{"n", "e@x"}},
	}
}

func TestValidConfigPasses(t *testing.T) {
	t.Parallel()
	require.NoError(t, testConfig().Validate())
}

func TestVersion(t *testing.T) {
	t.Parallel()
	c := testConfig()
	c.Version = 2
	require.ErrorContains(t, c.Validate(), "version", "a future version must be refused")
	c = testConfig()
	c.Version = 0
	require.Error(t, c.Validate(), "an unset version must be refused")
}

func TestUnknownFieldIsRefused(t *testing.T) {
	t.Parallel()
	_, err := read(strings.NewReader(`{"version":1,"checkot":{"writable":["policies"]}}`))
	require.ErrorContains(t, err, "checkot", "a wrong field name must be refused")
}

func TestTrailingContentIsRefused(t *testing.T) {
	t.Parallel()
	for _, tail := range []string{"{}", "}", "]", "x"} {
		_, err := read(strings.NewReader(`{"version":1} ` + tail))
		require.Error(t, err, "content %q after the object must be refused", tail)
	}
}

func TestWritableChecks(t *testing.T) {
	t.Parallel()
	cases := map[string]string{
		"":            "empty",
		"policies/":   "trailing slash",
		"/policies":   "absolute",
		"..":          "parent",
		"../etc":      "outside the checkout",
		"policies/..": "sneaks out",
		".":           "the whole checkout",
		".github":     "the files of the tool",
		".git/hooks":  "git control files",
	}
	for w, name := range cases {
		c := testConfig()
		c.Checkout.Writable = []string{w}
		require.Error(t, c.Validate(), "%s (%q) must be refused", name, w)
	}
}

func TestProtectedChecks(t *testing.T) {
	t.Parallel()
	c := testConfig()
	c.Checkout.Protected = []Protected{{Glob: "v0/*.go", Reason: "kept by people"}}
	require.NoError(t, c.Validate(), "a glob with the digit 0 must be accepted")
	c = testConfig()
	c.Checkout.Protected = []Protected{{Glob: "a\x00b", Reason: "kept by people"}}
	require.Error(t, c.Validate(), "a glob with a NUL byte must be refused")
	c = testConfig()
	c.Checkout.Protected = append(c.Checkout.Protected, Protected{Glob: "a[b"})
	require.Error(t, c.Validate(), "a glob with broken syntax must be refused")
	c = testConfig()
	c.Checkout.Protected = append(c.Checkout.Protected, Protected{Glob: "**/x"})
	require.Error(t, c.Validate(), "a protection without a reason must be refused")
	c = testConfig()
	require.NoError(t, c.Validate())
	// The same glob twice is fine.
	c.Checkout.Protected = append(c.Checkout.Protected, Protected{Glob: "**/Makefile", Reason: "again"})
	require.NoError(t, c.Validate(), "a repeated glob with its own reason is accepted")
}

func TestSandboxChecks(t *testing.T) {
	t.Parallel()
	c := testConfig()
	c.Sandbox.Groups = []string{"go*"}
	require.Error(t, c.Validate(), "a group with a wildcard must be refused")
	c = testConfig()
	c.Sandbox.Read = []string{"$HOME/x/../../etc"}
	require.Error(t, c.Validate(), "a read path with .. must be refused")
	c = testConfig()
	c.Sandbox.Caches = []string{"go/pkg"}
	require.Error(t, c.Validate(), "a cache outside an absolute path must be refused")
	c = testConfig()
	c.Sandbox.Domains = []string{"proxy.golang.org", "proxy.golang.org"}
	require.Error(t, c.Validate(), "a repeated domain must be refused")
}

func TestLimitsAndPullRequestChecks(t *testing.T) {
	t.Parallel()
	c := testConfig()
	c.Limits.Agent = "bogus"
	require.Error(t, c.Validate(), "a broken duration must be refused")
	c = testConfig()
	c.Limits.Target = "-1h"
	require.Error(t, c.Validate(), "a negative duration must be refused")
	c = testConfig()
	c.PullRequest.Author = Author{}
	require.Error(t, c.Validate(), "an author without a name must be refused")
}

func TestLimitsDefaults(t *testing.T) {
	t.Parallel()
	d, err := Limits{}.AgentLimit(35 * time.Minute)
	require.NoError(t, err)
	assert.Equal(t, 35*time.Minute, d)
	d, err = Limits{Target: "15m"}.TargetLimit(time.Hour)
	require.NoError(t, err)
	assert.Equal(t, 15*time.Minute, d)
}

func TestMatch(t *testing.T) {
	t.Parallel()
	cases := []struct {
		glob, path string
		want       bool
	}{
		{"**/Makefile", "policies/x/Makefile", true},
		{"**/Makefile", "Makefile", true},
		{"**/Makefile", "policies/x/Makefile.go", false},
		{"**/*.mk", "policies/x/go-common.mk", true},
		{"**/Cargo.toml", "policies/Cargo.toml", true},
		{"policies/*/Makefile", "policies/x/Makefile", true},
		{"policies/*/Makefile", "policies/x/y/Makefile", false},
		{"policies/**/Makefile", "policies/x/y/Makefile", true},
		{"**/*.yml", "policies/x/metadata.yml", true},
		{"**/*.yml", "policies/x/metadata.yml2", false},
	}
	for _, c := range cases {
		assert.Equal(t, c.want, Match(c.glob, c.path), "Match(%q, %q)", c.glob, c.path)
	}
}

func TestRequired(t *testing.T) {
	t.Parallel()
	require.NoError(t, Required("x", map[string]bool{"A": true}))
	err := Required("x", map[string]bool{"B": false, "A": false, "C": true})
	require.EqualError(t, err, "x configuration is incomplete: A, B is empty", "the names must come in order")
}
