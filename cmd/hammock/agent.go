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
// the checks that verify the fix run on the opened pull request.
func cmdRunAgent(ctx context.Context, _ *cli.Command) error {
	conf, err := loadConf()
	if err != nil {
		return err
	}
	agentLimit, err := conf.Limits.AgentLimit(agent.DefaultAgentLimit)
	if err != nil {
		return err
	}
	agentLimit, err = durationEnv("HAMMOCK_AGENT_TIMEOUT", agentLimit)
	if err != nil {
		return err
	}
	cfg := agent.Config{
		LogsDir:    os.Getenv("HAMMOCK_LOGS"),
		OutDir:     os.Getenv("HAMMOCK_OUT"),
		PromptFile: os.Getenv("HAMMOCK_PROMPT"),
		Model:      os.Getenv("HAMMOCK_MODEL"),
		PIDir:      os.Getenv("HAMMOCK_PI_DIR"),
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
