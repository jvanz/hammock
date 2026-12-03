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
		Verify: []VerifyRule{{Job: "^x \\((?P<dir>[a-z0-9./_-]+)\\)$", Run: []string{"make", "-C", "{dir}", "lint"}}},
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
	_, err := Read(strings.NewReader(`{"version":1,"checkot":{"writable":["policies"]}}`))
	require.ErrorContains(t, err, "checkot", "a wrong field name must be refused")
}

func TestTrailingContentIsRefused(t *testing.T) {
	t.Parallel()
	_, err := Read(strings.NewReader(`{"version":1} {}`))
	require.Error(t, err, "content after the object must be refused")
}

func TestWritableChecks(t *testing.T) {
	t.Parallel()
	cases := map[string]string{
		"":            "empty",
		"policies/":   "trailing slash",
		"/policies":   "absolute",
		"..":          "parent",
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
	c.Checkout.Protected = append(c.Checkout.Protected, Protected{Glob: "a[b"})
	require.Error(t, c.Validate(), "a glob with broken syntax must be refused")
	c = testConfig()
	c.Checkout.Protected = append(c.Checkout.Protected, Protected{Glob: "**/x"})
	require.Error(t, c.Validate(), "a protection without a reason must be refused")
	c = testConfig()
	require.NoError(t, c.Validate())
	// The same glob twice is fine: the check must not name its own dedup as an error.
	c.Checkout.Protected = append(c.Checkout.Protected, Protected{Glob: "**/Makefile", Reason: "again"})
	require.NoError(t, c.Validate(), "a repeated glob with its own reason is accepted")
}

func TestVerifyChecks(t *testing.T) {
	t.Parallel()
	c := testConfig()
	c.Verify = []VerifyRule{{Job: "^x [", Run: []string{"make"}}}
	require.Error(t, c.Validate(), "a broken regular expression must be refused")
	c = testConfig()
	c.Verify = []VerifyRule{{Job: "^x$", Run: []string{}}}
	require.Error(t, c.Validate(), "a rule without a command must be refused")
	c = testConfig()
	c.Verify = []VerifyRule{{Job: "^x$", Run: []string{"make", "-C", "{dir}"}}}
	require.Error(t, c.Validate(), "a placeholder without a named capture must be refused")
	c = testConfig()
	c.Verify = []VerifyRule{{Job: "(?P<dir>.*)$", Run: []string{"make", "-C", "{dir}"}}}
	require.NoError(t, c.Validate(), "a capture with a loose regular expression is accepted at load")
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

func TestTargetFor(t *testing.T) {
	t.Parallel()
	c := testConfig()
	_, err := c.Rules()
	require.NoError(t, err)
	argv, ok, err := c.TargetFor("x (policies/y)")
	require.NoError(t, err)
	require.True(t, ok)
	assert.Equal(t, []string{"make", "-C", "policies/y", "lint"}, argv)
	_, ok, err = c.TargetFor("other job")
	require.NoError(t, err)
	assert.False(t, ok, "an unmatched job must report not ok")
}

func TestTargetForRefusesAnUnsafeCapture(t *testing.T) {
	t.Parallel()
	c := testConfig()
	_, ok, err := c.TargetFor("x (../etc)")
	assert.True(t, ok)
	require.Error(t, err, "a capture that escapes the checkout must be refused")
	c.Verify = []VerifyRule{{Job: "(?P<v>.*)", Run: []string{"t", "{v}"}}}
	for _, job := range []string{"a; rm", "/etc", "a\tb"} {
		_, ok, err = c.TargetFor(job)
		assert.True(t, ok)
		require.Error(t, err, "the capture value %q must be refused", job)
	}
}

func TestFirstRuleWins(t *testing.T) {
	t.Parallel()
	c := testConfig()
	c.Verify = []VerifyRule{
		{Job: "^a (?P<v>c)$", Run: []string{"one", "{v}"}},
		{Job: "^a b$", Run: []string{"two"}},
	}
	argv, ok, err := c.TargetFor("a c")
	require.NoError(t, err)
	require.True(t, ok)
	assert.Equal(t, []string{"one", "c"}, argv, "the first rule must win")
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

func TestValueSafe(t *testing.T) {
	t.Parallel()
	cases := map[string]bool{
		"policies/x": true, "a_b.c": true, "": false, ".": false, "..": false,
		"../etc": false, "a/../b": false, "/etc": false, "a b": false, "a/..": false,
	}
	for s, want := range cases {
		assert.Equal(t, want, valueSafe(s), "valueSafe(%q)", s)
	}
}
