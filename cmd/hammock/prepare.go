package main

import (
	"context"
	"fmt"
	"os"

	"github.com/moio/hammock/internal/prepare"

	"github.com/urfave/cli/v3"
)

// cmdPrepareSandbox writes the files of the sandbox and creates its caches. It
// runs on the runner, outside the sandbox, before the agent starts. The
// variables of the step name the paths of the run: the directory of the run on
// the runner (the Base), the configuration directory of pi, and the model and
// the provider of the agent.
func cmdPrepareSandbox(_ context.Context, cmd *cli.Command) error {
	if cmd.Args().Len() != 1 {
		return fmt.Errorf("usage: hammock ci-fix prepare DIR")
	}
	conf, err := loadConf()
	if err != nil {
		return err
	}
	return prepare.Run(prepare.Runner{
		Conf:          conf,
		Base:          cmd.Args().Get(0),
		LLM:           envOr("HAMMOCK_LLM_URL", "https://api.githubcopilot.com"),
		PIDir:         os.Getenv("HAMMOCK_PI_DIR"),
		Model:         os.Getenv("HAMMOCK_MODEL"),
		LLMAPI:        os.Getenv("HAMMOCK_LLM_API"),
		LLMAPIHeaders: os.Getenv("HAMMOCK_LLM_HEADERS"),
	})
}
