package main

import (
	"context"
	"fmt"
	"os"

	"github.com/moio/hammock/internal/gh"
	"github.com/moio/hammock/internal/git"
	"github.com/moio/hammock/internal/openpr"

	"github.com/urfave/cli/v3"
)

// cmdOpenPR applies the patch that the agent made and opens the draft pull
// request for it. It runs with a token that can write, so it never runs the
// code of the repository.
func cmdOpenPR(ctx context.Context, _ *cli.Command) error {
	conf, err := loadConf()
	if err != nil {
		return err
	}
	number, err := openpr.ParseNumber(env("PR_NUMBER"))
	if err != nil {
		return err
	}
	cfg := openpr.Config{
		Repo:        env("GITHUB_REPOSITORY"),
		PRNumber:    number,
		BaseBranch:  env("BASE_BRANCH"),
		HeadSHA:     env("HEAD_SHA"),
		Scope:       env("SCOPE"),
		ResultDir:   env("RESULT_DIR"),
		Model:       envOr("HAMMOCK_MODEL", ""),
		Label:       envOr("PR_LABEL", conf.PullRequest.Label),
		TitlePrefix: conf.PullRequest.TitlePrefix,
		Signoff:     conf.PullRequest.Signoff,
		Author:      git.Author{Name: conf.PullRequest.Author.Name, Email: conf.PullRequest.Author.Email},
	}
	res, err := openpr.Run(ctx, cfg, git.Checkout{Signoff: cfg.Signoff}, gh.Client{})
	if err != nil {
		return err
	}
	if res.Outcome == openpr.Stale {
		fmt.Fprintf(
			os.Stdout,
			"::notice::The branch %s moved since CI ran. A new run will make a new attempt.\n",
			cfg.BaseBranch,
		)
		return nil
	}
	fmt.Fprintf(os.Stdout, "%s: %s\n", res.Outcome, res.Ref)
	return nil
}
