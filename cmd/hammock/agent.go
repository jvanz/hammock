package main

import (
	"context"
	"fmt"
	"os"

	"github.com/moio/hammock/internal/agent"

	"github.com/urfave/cli/v3"
)

// cmdRunAgent runs the pi agent on the failing checkout and verifies its
// change: the change counts only when `make test` and `make lint` pass again.
func cmdRunAgent(ctx context.Context, _ *cli.Command) error {
	conf, err := loadConf()
	if err != nil {
		return err
	}
	agentLimit, err := conf.Limits.AgentLimit(agent.DefaultAgentLimit)
	if err != nil {
		return err
	}
	targetLimit, err := conf.Limits.TargetLimit(agent.DefaultTargetLimit)
	if err != nil {
		return err
	}
	agentLimit, err = durationEnv("HAMMOCK_AGENT_TIMEOUT", agentLimit)
	if err != nil {
		return err
	}
	targetLimit, err = durationEnv("HAMMOCK_TARGET_TIMEOUT", targetLimit)
	if err != nil {
		return err
	}
	cfg := agent.Config{
		LogsDir:     os.Getenv("HAMMOCK_LOGS"),
		OutDir:      os.Getenv("HAMMOCK_OUT"),
		PromptFile:  os.Getenv("HAMMOCK_PROMPT"),
		Model:       os.Getenv("HAMMOCK_MODEL"),
		PIDir:       os.Getenv("HAMMOCK_PI_DIR"),
		Log:         os.Stdout,
		AgentLimit:  agentLimit,
		TargetLimit: targetLimit,
		Conf:        conf,
	}
	status, err := agent.Run(ctx, cfg)
	if err != nil {
		return err
	}
	fmt.Fprintf(os.Stdout, "[hammock] result: %s\n", status)
	return nil
}
