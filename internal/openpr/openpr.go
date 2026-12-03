// Package openpr publishes the fix that the agent made: it applies the patch to
// the branch of the failing pull request and opens a draft pull request that
// targets that branch. The pull request is never merged here; a person reviews
// it.
//
// This code runs with a token that can write to the repository, so it never runs
// the code of the repository. It only drives git and gh on a checkout.
package openpr

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"text/template"

	"github.com/moio/hammock/internal/gh"
	"github.com/moio/hammock/internal/git"
	"github.com/moio/hammock/internal/text"
)

// maxSummaryRunes limits the text of the agent in the body of the pull request.
const maxSummaryRunes = 6000

// maxChecks limits the list of passed checks in the body.
const maxChecks = 20

// Config is everything that opening the pull request needs.
type Config struct {
	Repo        string     // owner/name
	PRNumber    int        // the failing pull request
	BaseBranch  string     // its branch; the new pull request targets it
	HeadSHA     string     // the commit of BaseBranch that CI ran on
	Scope       string     // a free-form name, part of the branch that holds the fix
	ResultDir   string     // fix.patch, summary.md and verify.log of the agent job
	Model       string     // the model of the agent, for the commit message
	Label       string     // label of the new pull request
	TitlePrefix string     // the start of the title, from the configuration
	Signoff     bool       // add "Signed-off-by", as repositories with a DCO need
	Author      git.Author // the identity of the commit author
}

// branchRe accepts the names that git allows and that need no quoting anywhere
// they go. The branch comes from the pull request, so it is not trusted.
var branchRe = regexp.MustCompile(`^[A-Za-z0-9._/-]+$`)

// Validate checks every field. The values come from the pull request, so they
// are checked before they reach a command.
func (c Config) Validate() error {
	var errs []error
	for name, value := range map[string]string{
		"Repo": c.Repo, "HeadSHA": c.HeadSHA, "ResultDir": c.ResultDir,
		"Model": c.Model, "Label": c.Label, "TitlePrefix": c.TitlePrefix,
	} {
		if value == "" {
			errs = append(errs, fmt.Errorf("%s is empty", name))
		}
	}
	if c.PRNumber <= 0 {
		errs = append(errs, fmt.Errorf("pull request number %d is not valid", c.PRNumber))
	}
	if !branchRe.MatchString(c.BaseBranch) {
		errs = append(errs, fmt.Errorf("branch name %q is not valid", c.BaseBranch))
	}
	if err := text.Identifier(c.Scope); err != nil {
		errs = append(errs, fmt.Errorf("scope %q: %w", c.Scope, err))
	}
	if c.Author.Name == "" || c.Author.Email == "" {
		errs = append(errs, fmt.Errorf("the author must have a name and an email"))
	}
	return errors.Join(errs...)
}

// FixBranch is the branch that holds the fix for a branch in a scope. A new
// attempt for the same branch replaces the previous one.
func (c Config) FixBranch() string {
	return "hammock/ci-fix/" + c.Scope + "/" + c.BaseBranch
}

// Repository is the part of git that publishing needs.
type Repository interface {
	// Fetch downloads a branch of origin and returns the commit it points to.
	Fetch(ctx context.Context, branch string) (sha string, err error)
	// Head returns the commit that the checkout is at.
	Head(ctx context.Context) (string, error)
	// Apply applies a patch file to the working tree and to the index.
	Apply(ctx context.Context, patchFile string) error
	// Commit commits the index.
	Commit(ctx context.Context, author git.Author, message string) error
	// ForcePush makes a branch of origin point to HEAD.
	ForcePush(ctx context.Context, branch string) error
}

// Forge is the part of GitHub that publishing needs.
type Forge interface {
	FindPullRequest(ctx context.Context, repo, head, base string) (number int, found bool, err error)
	CreatePullRequest(ctx context.Context, repo string, pr gh.NewPullRequest) (url string, err error)
	UpdatePullRequest(ctx context.Context, repo string, number int, title, body string) error
}

// Outcome says what Run did.
type Outcome int

const (
	// Stale means that the branch moved since CI ran, so the patch no longer
	// fits. The CI run of the new commit makes a new attempt.
	Stale Outcome = iota
	// Created means that a new pull request was opened.
	Created
	// Updated means that the pull request of an earlier attempt was replaced.
	Updated
)

func (o Outcome) String() string {
	return [...]string{"stale", "created", "updated"}[o]
}

// Result is what Run reports.
type Result struct {
	Outcome Outcome
	// Ref identifies the pull request: its URL when created, its number when updated.
	Ref string
}

// Run applies the patch, pushes the fix branch and opens or updates the pull
// request.
func Run(ctx context.Context, cfg Config, repo Repository, forge Forge) (Result, error) {
	if err := cfg.Validate(); err != nil {
		return Result{}, err
	}

	// CI ran on HeadSHA. When Renovate pushed since then, the patch is stale.
	tip, err := repo.Fetch(ctx, cfg.BaseBranch)
	if err != nil {
		return Result{}, err
	}
	if tip != cfg.HeadSHA {
		return Result{Outcome: Stale}, nil
	}
	head, err := repo.Head(ctx)
	if err != nil {
		return Result{}, err
	}
	if head != cfg.HeadSHA {
		return Result{}, fmt.Errorf("the checkout is at %s, not at %s", head, cfg.HeadSHA)
	}

	result, err := readResult(cfg.ResultDir)
	if err != nil {
		return Result{}, err
	}

	if err = repo.Apply(ctx, filepath.Join(cfg.ResultDir, "fix.patch")); err != nil {
		return Result{}, err
	}
	title := fmt.Sprintf("%s proposed fix for the CI failure of #%d", cfg.TitlePrefix, cfg.PRNumber)
	if err = repo.Commit(ctx, cfg.Author, commitMessage(title, cfg.Model)); err != nil {
		return Result{}, err
	}
	if err = repo.ForcePush(ctx, cfg.FixBranch()); err != nil {
		return Result{}, err
	}

	body, err := renderBody(cfg, result)
	if err != nil {
		return Result{}, err
	}
	number, found, err := forge.FindPullRequest(ctx, cfg.Repo, cfg.FixBranch(), cfg.BaseBranch)
	if err != nil {
		return Result{}, err
	}
	if found {
		if err = forge.UpdatePullRequest(ctx, cfg.Repo, number, title, body); err != nil {
			return Result{}, err
		}
		return Result{Outcome: Updated, Ref: fmt.Sprintf("#%d", number)}, nil
	}
	url, err := forge.CreatePullRequest(ctx, cfg.Repo, gh.NewPullRequest{
		Title: title, Body: body, Head: cfg.FixBranch(), Base: cfg.BaseBranch, Label: cfg.Label,
	})
	if err != nil {
		return Result{}, err
	}
	return Result{Outcome: Created, Ref: url}, nil
}

// commitMessage is the message of the fix commit.
func commitMessage(title, model string) string {
	return title + "\n\nAn AI agent wrote this change in a sandbox. A person must review it.\n\nAssisted-by: " + model
}

// agentResult is what the agent job left in the result directory.
type agentResult struct {
	Passed  []string // the make targets that passed again
	Summary string   // the text of the agent, safe to put in a pull request
}

// readResult reads the files of the agent job that go in the pull request. The
// agent wrote them, so the summary is cut and defused. A missing file only
// means that the section stays empty.
func readResult(dir string) (agentResult, error) {
	var r agentResult
	verify, err := os.ReadFile(filepath.Join(dir, "verify.log"))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return r, err
	}
	r.Passed = passedTargets(string(verify))

	summary, err := os.ReadFile(filepath.Join(dir, "summary.md"))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return r, err
	}
	r.Summary = text.DefuseMentions(text.Clip(strings.TrimSpace(string(summary)), maxSummaryRunes))
	return r, nil
}

const passPrefix = "== PASS: "

// passedTargets lists the targets that the verification log reports as passed,
// at most maxChecks.
func passedTargets(verifyLog string) []string {
	var passed []string
	for line := range strings.SplitSeq(verifyLog, "\n") {
		if target, ok := strings.CutPrefix(line, passPrefix); ok && len(passed) < maxChecks {
			passed = append(passed, target)
		}
	}
	return passed
}

//nolint:gochecknoglobals // parsed once, read-only
var bodyTemplate = template.Must(template.New("body").Parse(`> [!WARNING]
> An AI agent wrote this draft pull request. Read the change with care before you merge it.

CI failed on #{{.Number}}. This pull request targets its branch ({{.Base}}), not ` + "`main`" + `.
Merge it into that branch if the change is right, or close it.

The agent ran these checks again in its sandbox, and they passed. CI runs on this pull request too.

{{range .Passed}}- ` + "`{{.}}`" + `
{{else}}- none
{{end}}
## Summary of the agent

{{if .Summary}}{{.Summary}}{{else}}The agent did not write a summary.{{end}}
`))

// renderBody renders the description of the pull request.
func renderBody(cfg Config, r agentResult) (string, error) {
	var b bytes.Buffer
	err := bodyTemplate.Execute(&b, struct {
		Number  int
		Base    string
		Passed  []string
		Summary string
	}{cfg.PRNumber, "`" + cfg.BaseBranch + "`", r.Passed, r.Summary})
	return b.String(), err
}

// ParseNumber turns the value of PR_NUMBER into the number of the pull
// request. The workflow hands the value over, so a wrong one is an error of
// the run, not a silent zero.
func ParseNumber(s string) (int, error) {
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("PR_NUMBER is not a number: %w", err)
	}
	return n, nil
}
