package main

import (
	"context"
	"fmt"

	"github.com/moio/hammock/internal/prepare"

	"github.com/urfave/cli/v3"
)

// cmdPrepareSandbox writes the files of the sandbox and creates its caches. It
// runs on the runner, outside the sandbox, before the agent starts.
func cmdPrepareSandbox(_ context.Context, cmd *cli.Command) error {
	if cmd.Args().Len() != 1 {
		return fmt.Errorf("usage: hammock ci-fix prepare DIR")
	}
	conf, err := loadConf()
	if err != nil {
		return err
	}
	return prepare.Run(prepare.Runner{
		Conf:  conf,
		Base:  cmd.Args().Get(0),
		LLM:   envOr("HAMMOCK_LLM_URL", "https://api.githubcopilot.com"),
		About: envOr("HAMMOCK_DESCRIPTION", "Sandbox of the AI agent that proposes a fix for a failing CI run"),
	})
}
