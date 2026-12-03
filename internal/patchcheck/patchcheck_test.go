package patchcheck

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/moio/hammock/internal/config"
)

// checkout is the part of the configuration of the test that decides the rules.
func checkout() config.Checkout {
	return config.Checkout{
		Writable: []string{"policies"},
		Protected: []config.Protected{
			{
				Glob:   "**/Makefile",
				Reason: "the build files are maintained by people; propose the change in a comment instead",
			},
			{
				Glob:   "**/*.mk",
				Reason: "the make includes are maintained by people; propose the change in a comment instead",
			},
			{
				Glob:   "**/Cargo.toml",
				Reason: "the dependencies are maintained by people; propose the change in a comment instead",
			},
			{Glob: "**/Cargo.lock", Reason: "the lock file follows Cargo.toml; it must not change on its own"},
			{
				Glob:   "**/metadata.yml",
				Reason: "the policy metadata is maintained by people; propose the change in a comment instead",
			},
		},
	}
}

func TestCheck(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name    string
		paths   []string
		wantBad int
	}{
		{"a change inside a policy", []string{"policies/x/policy.rs"}, 0},
		{"the mod files of the agent", []string{"policies/x/go.mod", "policies/x/go.sum"}, 0},
		{"a make file", []string{"policies/x/Makefile"}, 1},
		{"a make file at the root of the writable path", []string{"policies/Makefile"}, 1},
		{"a make include", []string{"policies/shared.mk", "policies/x/go-common.mk"}, 2},
		{"the cargo files", []string{"policies/Cargo.toml", "policies/Cargo.lock"}, 2},
		{"the metadata of a policy", []string{"policies/echo-policy/metadata.yml"}, 1},
		{"a path outside policies", []string{".github/workflows/ci.yml", "policies/x/y.rs"}, 1},
		{"the checkout root itself", []string{""}, 1},
		{"the all-good case", []string{"policies/build.rs", "policies/x/src/lib.rs"}, 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			assert.Len(t, Check(checkout(), c.paths), c.wantBad, "Check(%v)", c.paths)
		})
	}
}

func TestCheckNamesTheFileAndTheReason(t *testing.T) {
	t.Parallel()
	bad := Check(checkout(), []string{"policies/x/Makefile"})
	require.Len(t, bad, 1)
	assert.True(
		t,
		strings.HasPrefix(bad[0].Error(), "policies/x/Makefile:"),
		"the rejection must name the file: %v",
		bad[0],
	)
}

func TestTwoWritablePaths(t *testing.T) {
	t.Parallel()
	c := checkout()
	c.Writable = []string{"policies", "src"}
	bad := Check(c, []string{"policies/x/lib.rs", "src/main.rs", "Makefile"})
	require.Len(t, bad, 1, "a change in either writable path passes")
	require.ErrorContains(t, bad[0], "Makefile")
	for _, w := range c.Writable {
		require.ErrorContains(t, bad[0], w, "the reason must name the writable paths")
	}
}

func TestAProtectedReasonCarriesNoControlCharacters(t *testing.T) {
	t.Parallel()
	c := config.Checkout{
		Writable:  []string{"policies"},
		Protected: []config.Protected{{Glob: "**/x", Reason: "a\treason\x07"}},
	}
	bad := Check(c, []string{"policies/x"})
	require.Len(t, bad, 1)
	assert.NotRegexp(t, `[\x00-\x09\x0b-\x1f]`, bad[0].Error(), "the rejection holds a control character")
}
