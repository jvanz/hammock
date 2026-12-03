package sandboxcheck

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func probe(err error) func(context.Context) error {
	return func(context.Context) error { return err }
}

func TestResult(t *testing.T) {
	t.Parallel()
	failed := errors.New("denied")
	cases := []struct {
		check Check
		err   error
		ok    bool
		line  string
	}{
		{Check{Name: "a", Want: Blocked}, failed, true, "blocked: a"},
		{Check{Name: "a", Want: Blocked}, nil, false, "SANDBOX LEAK: a"},
		{Check{Name: "b", Want: Allowed}, nil, true, "works: b"},
		{Check{Name: "b", Want: Allowed}, failed, false, "BROKEN: b: denied"},
	}
	for _, c := range cases {
		r := Result{Check: c.check, Err: c.err}
		assert.Equal(t, c.ok, r.OK(), "%v", c.check)
		assert.Equal(t, c.line, r.String(), "%v", c.check)
	}
}

func TestRun(t *testing.T) {
	t.Parallel()
	var out bytes.Buffer
	err := Run(t.Context(), &out, []Check{
		{Name: "closed", Want: Blocked, Probe: probe(errors.New("no"))},
		{Name: "hole", Want: Blocked, Probe: probe(nil)},
		{Name: "tool", Want: Allowed, Probe: probe(nil)},
	})
	require.ErrorContains(t, err, "1 of 3")
	// Every check runs, also after a failure: the log must show all the leaks.
	assert.Equal(t, "blocked: closed\nSANDBOX LEAK: hole\nworks: tool\n", out.String())
}

func TestRunPassesWhenAllHold(t *testing.T) {
	t.Parallel()
	err := Run(t.Context(), &bytes.Buffer{}, []Check{{Name: "x", Want: Blocked, Probe: probe(errors.New("no"))}})
	require.NoError(t, err)
}

func TestRunLimitsAProbe(t *testing.T) {
	t.Parallel()
	slow := func(ctx context.Context) error { <-ctx.Done(); return ctx.Err() }
	start := time.Now()
	err := Run(
		t.Context(),
		&bytes.Buffer{},
		[]Check{{Name: "slow", Want: Blocked, Probe: slow, Limit: 20 * time.Millisecond}},
	)
	require.NoError(t, err, "a probe that hits its limit counts as blocked")
	assert.Less(t, time.Since(start), 2*time.Second)
}

func TestFileProbes(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	file := filepath.Join(dir, "f")

	require.NoError(t, createFile(file)(t.Context()))
	assert.NoFileExists(t, file, "a successful probe must clean up after itself")
	require.Error(t, createFile(filepath.Join(dir, "missing", "f"))(t.Context()),
		"creating in a missing directory must fail")

	require.NoError(t, os.WriteFile(file, []byte("keep"), 0o644))
	require.NoError(t, openForWrite(file)(t.Context()))
	b, err := os.ReadFile(file)
	require.NoError(t, err)
	assert.Equal(t, "keep", string(b), "openForWrite must not change the file")
	require.Error(t, openForWrite(filepath.Join(dir, "absent"))(t.Context()), "opening an absent file must fail")
	require.NoError(t, tempFileIn(dir)(t.Context()))
	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	assert.Len(t, entries, 1, "the temporary file must be removed")
}

func TestChecksAreComplete(t *testing.T) {
	t.Parallel()
	checks := Checks(
		Config{
			Canary:        "c",
			Home:          "h",
			Checkout:      ".",
			Writable:      []string{"policies"},
			AllowedDomain: "proxy.golang.org",
		},
	)
	var blocked, allowed int
	for _, c := range checks {
		assert.NotEmpty(t, c.Name, "incomplete check: %+v", c)
		assert.NotNil(t, c.Probe, "incomplete check: %+v", c)
		if c.Want == Blocked {
			blocked++
		} else {
			allowed++
		}
	}
	// The blocked checks are built in, one per way out of the sandbox; the
	// allowed checks follow the configuration of the run.
	assert.Equal(t, 10, blocked)
	assert.Equal(t, 3, allowed)

	// A configuration with no domain check and two writable paths.
	checks = Checks(Config{Home: "h", Checkout: ".", Writable: []string{"a", "b"}})
	assert.Len(t, checks, 13, "want 10 blocked, git and 2 writable probes")
	var names []string
	for _, c := range checks {
		names = append(names, c.Name)
	}
	assert.Subset(t, names, []string{"write to the a directory", "write to the b directory"})
}
