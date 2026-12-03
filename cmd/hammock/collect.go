package main

import (
	"context"
	"fmt"
	"os"

	"github.com/moio/hammock/internal/collect"

	"github.com/urfave/cli/v3"
)

// cmdCollectLogs saves what the agent needs to know about the failed run: the
// log of every failed job, the commands that verify a fix, the diff of the pull
// request and the context of the run.
func cmdCollectLogs(ctx context.Context, _ *cli.Command) error {
	conf, err := loadConf()
	if err != nil {
		return err
	}
	cfg := collect.Config{
		Repo:     env("GITHUB_REPOSITORY"),
		RunID:    env("GITHUB_RUN_ID"),
		Scope:    env("HAMMOCK_SCOPE"),
		OutDir:   env("OUT_DIR"),
		Conf:     conf,
		PRNumber: env("PR_NUMBER"),
		HeadRef:  env("HEAD_REF"),
		HeadSHA:  env("HEAD_SHA"),
		BaseRef:  env("BASE_REF"),
	}
	jobs, targets, err := collect.Run(ctx, cfg)
	if err != nil {
		return err
	}
	fmt.Fprintf(os.Stdout, "failed jobs: %d, commands to verify: %d\n", jobs, targets)
	return nil
}
