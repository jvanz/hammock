package main

import (
	"context"
	"fmt"
	"os"

	"github.com/moio/hammock/internal/agent"

	"github.com/urfave/cli/v3"
)

// cmdRunAgent runs the pi agent on the failing checkout and verifies its
// change: the change counts only when the commands that failed in CI pass
// again.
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
	cfg := agent.Config{
		LogsDir:     env("HAMMOCK_LOGS"),
		OutDir:      env("HAMMOCK_OUT"),
		PromptFile:  env("HAMMOCK_PROMPT"),
		Model:       envOr("HAMMOCK_MODEL", ""),
		PIDir:       env("HAMMOCK_PI_DIR"),
		AgentLimit:  durationEnv("HAMMOCK_AGENT_TIMEOUT", agentLimit),
		TargetLimit: durationEnv("HAMMOCK_TARGET_TIMEOUT", targetLimit),
		Conf:        conf,
	}
	status, err := agent.Run(ctx, cfg)
	if err != nil {
		return err
	}
	fmt.Fprintf(os.Stdout, "[hammock] result: %s\n", status)
	return nil
}
