package main

import (
	"context"
	"fmt"
	"os"

	"github.com/moio/hammock/internal/collect"

	"github.com/urfave/cli/v3"
)

// cmdCollectLogs saves what the agent needs to know about the failed run: the
// log of every failed job, the diff of the pull request and the context of the
// run.
func cmdCollectLogs(ctx context.Context, _ *cli.Command) error {
	conf, err := loadConf()
	if err != nil {
		return err
	}
	cfg := collect.Config{
		Repo:     os.Getenv("GITHUB_REPOSITORY"),
		RunID:    os.Getenv("GITHUB_RUN_ID"),
		OutDir:   os.Getenv("OUT_DIR"),
		Conf:     conf,
		PRNumber: os.Getenv("PR_NUMBER"),
		HeadRef:  os.Getenv("HEAD_REF"),
		HeadSHA:  os.Getenv("HEAD_SHA"),
		BaseRef:  os.Getenv("BASE_REF"),
	}
	jobs, err := collect.Run(ctx, cfg)
	if err != nil {
		return err
	}
	fmt.Fprintf(os.Stdout, "failed jobs: %d\n", jobs)
	return nil
}
