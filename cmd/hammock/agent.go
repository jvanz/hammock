package main

import (
	"context"
	"fmt"
	"os"

	"github.com/moio/hammock/internal/agent"

	"github.com/urfave/cli/v3"
)

// cmdRunAgent runs the pi agent on the failing checkout and records its
// change: the change counts only when it obeys the rules of the fix workflow;
// the checks that verify the fix run on the opened pull request. The step runs
// on the runner, and the package starts the sandbox of the run with pi inside.
//
// The environment of the sandbox comes through this step: the paths of the run
// (the feeder of the failure, the result directory, the prompt, the
// configuration of pi) and the key of the model provider, which the proxy of
// the sandbox keeps from the agent. HAMMOCK_PROFILE is the profile of the
// sandbox, and HAMMOCK_PI_PREFIX is the npm prefix of pi on the runner.
func cmdRunAgent(ctx context.Context, _ *cli.Command) error {
	conf, err := loadConf()
	if err != nil {
		return err
	}
	agentLimit, err := durationEnv("HAMMOCK_AGENT_TIMEOUT", agent.DefaultAgentLimit)
	if err != nil {
		return err
	}
	cfg := agent.Config{
		Profile:    os.Getenv("HAMMOCK_PROFILE"),
		PIPrefix:   os.Getenv("HAMMOCK_PI_PREFIX"),
		OutDir:     os.Getenv("HAMMOCK_OUT"),
		PIDir:      os.Getenv("HAMMOCK_PI_DIR"),
		LogsDir:    os.Getenv("HAMMOCK_LOGS"),
		PromptFile: os.Getenv("HAMMOCK_PROMPT"),
		Model:      os.Getenv("HAMMOCK_MODEL"),
		Log:        os.Stdout,
		AgentLimit: agentLimit,
		Conf:       conf,
	}
	status, err := agent.Run(ctx, cfg)
	if err != nil {
		return err
	}
	fmt.Fprintf(os.Stdout, "[hammock] result: %s\n", status)
	return nil
}
