package openpr

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/moio/hammock/internal/gh"
	"github.com/moio/hammock/internal/git"
)

type fakeRepo struct {
	tip, head string
	calls     []string
	message   string
	author    git.Author
}

func (r *fakeRepo) Fetch(_ context.Context, branch string) (string, error) {
	r.calls = append(r.calls, "fetch "+branch)
	return r.tip, nil
}
func (r *fakeRepo) Head(context.Context) (string, error) { return r.head, nil }
func (r *fakeRepo) Apply(_ context.Context, patch string) error {
	r.calls = append(r.calls, "apply "+filepath.Base(patch))
	return nil
}
func (r *fakeRepo) Commit(_ context.Context, a git.Author, msg string) error {
	r.calls = append(r.calls, "commit")
	r.author, r.message = a, msg
	return nil
}
func (r *fakeRepo) ForcePush(_ context.Context, branch string) error {
	r.calls = append(r.calls, "push "+branch)
	return nil
}

type fakeForge struct {
	existing int
	created  *gh.NewPullRequest
	updated  string
}

func (f *fakeForge) FindPullRequest(context.Context, string, string, string) (int, bool, error) {
	return f.existing, f.existing != 0, nil
}
func (f *fakeForge) CreatePullRequest(_ context.Context, _ string, pr gh.NewPullRequest) (string, error) {
	f.created = &pr
	return "https://github.com/o/r/pull/9", nil
}
func (f *fakeForge) UpdatePullRequest(_ context.Context, _ string, _ int, _, body string) error {
	f.updated = body
	return nil
}

func config(t *testing.T) Config {
	t.Helper()
	dir := t.TempDir()
	write := func(name, content string) {
		require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644))
	}
	write("fix.patch", "diff")
	write("summary.md", "Fixed it. cc @someone\n")
	write(
		"verify.log",
		"== make -C policies/x lint\n== PASS: policies/x lint\nnoise\n== FAIL: policies/y test\n== PASS: policies/x test\n",
	)
	return Config{
		Repo: "o/r", PRNumber: 7, BaseBranch: "renovate/go", HeadSHA: "abc",
		Scope: "policies", ResultDir: dir, Model: "m1", Label: "kind/automation",
		TitlePrefix: "chore(deps):", Signoff: true, Author: git.Author{Name: "Test bot", Email: "t@example.org"},
	}
}

func TestRunCreates(t *testing.T) {
	t.Parallel()
	repo, forge := &fakeRepo{tip: "abc", head: "abc"}, &fakeForge{}
	res, err := Run(t.Context(), config(t), repo, forge)
	require.NoError(t, err)
	assert.Equal(t, Created, res.Outcome)
	assert.Equal(t, "https://github.com/o/r/pull/9", res.Ref)
	assert.Equal(t, []string{
		"fetch renovate/go", "apply fix.patch", "commit", "push hammock/ci-fix/policies/renovate/go",
	}, repo.calls)
	assert.Contains(t, repo.message, "Assisted-by: m1")
	assert.Equal(t, "t@example.org", repo.author.Email)
	pr := forge.created
	require.NotNil(t, pr)
	assert.Equal(t, "renovate/go", pr.Base)
	assert.Equal(t, "hammock/ci-fix/policies/renovate/go", pr.Head)
	assert.Equal(t, "kind/automation", pr.Label)
	for _, want := range []string{"- `policies/x lint`", "- `policies/x test`", "cc @\u200bsomeone", "#7"} {
		assert.Contains(t, pr.Body, want)
	}
	assert.NotContains(t, pr.Body, "policies/y", "a failed target must not be listed")
}

func TestRunUpdatesExisting(t *testing.T) {
	t.Parallel()
	forge := &fakeForge{existing: 12}
	res, err := Run(t.Context(), config(t), &fakeRepo{tip: "abc", head: "abc"}, forge)
	require.NoError(t, err)
	assert.Equal(t, Updated, res.Outcome)
	assert.Equal(t, "#12", res.Ref)
	assert.Nil(t, forge.created)
	assert.NotEmpty(t, forge.updated)
}

func TestRunStale(t *testing.T) {
	t.Parallel()
	repo, forge := &fakeRepo{tip: "newer", head: "abc"}, &fakeForge{}
	res, err := Run(t.Context(), config(t), repo, forge)
	require.NoError(t, err)
	require.Equal(t, Stale, res.Outcome)
	assert.Len(t, repo.calls, 1, "a stale patch must change nothing")
	assert.Nil(t, forge.created, "a stale patch must change nothing")
}

func TestRunWrongCheckout(t *testing.T) {
	t.Parallel()
	_, err := Run(t.Context(), config(t), &fakeRepo{tip: "abc", head: "other"}, &fakeForge{})
	require.ErrorContains(t, err, "other")
}

func TestRunWithoutSummary(t *testing.T) {
	t.Parallel()
	cfg := config(t)
	require.NoError(t, os.Remove(filepath.Join(cfg.ResultDir, "summary.md")))
	require.NoError(t, os.Remove(filepath.Join(cfg.ResultDir, "verify.log")))
	forge := &fakeForge{}
	_, err := Run(t.Context(), cfg, &fakeRepo{tip: "abc", head: "abc"}, forge)
	require.NoError(t, err)
	require.NotNil(t, forge.created)
	for _, want := range []string{"- none", "The agent did not write a summary."} {
		assert.Contains(t, forge.created.Body, want)
	}
}

func TestValidate(t *testing.T) {
	t.Parallel()
	good := config(t)
	require.NoError(t, good.Validate())
	for name, mutate := range map[string]func(*Config){
		"branch with a space":   func(c *Config) { c.BaseBranch = "a b" },
		"branch with a flag":    func(c *Config) { c.BaseBranch = "x;rm" },
		"empty branch":          func(c *Config) { c.BaseBranch = "" },
		"pull request number 0": func(c *Config) { c.PRNumber = 0 },
		"unknown scope":         func(c *Config) { c.Scope = "all;rm" },
		"empty title primitive": func(c *Config) { c.TitlePrefix = "" },
		"no author":             func(c *Config) { c.Author = git.Author{} },
		"no repository":         func(c *Config) { c.Repo = "" },
	} {
		c := good
		mutate(&c)
		require.Error(t, c.Validate(), "%s must be refused", name)
	}
	require.Error(t, (Config{}).Validate(), "an empty config must be refused")
}

func TestPassedTargetsAreLimited(t *testing.T) {
	t.Parallel()
	log := strings.Repeat("== PASS: d t\n", 50)
	assert.Len(t, passedTargets(log), maxChecks)
}
