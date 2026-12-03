package main

import (
	"context"
	"fmt"
	"os"

	"github.com/moio/hammock/internal/config"
	"github.com/moio/hammock/internal/profile"
	"github.com/moio/hammock/internal/sandboxcheck"

	"github.com/urfave/cli/v3"
)

// cmdCheckSandbox proves that the sandbox of the run blocks what it must
// block, before the agent starts. A failed check stops the job, because an
// agent that runs in a sandbox with a hole is worse than no run at all.
func cmdCheckSandbox(ctx context.Context, cmd *cli.Command) error {
	if cmd.Args().Len() != 1 {
		return fmt.Errorf("usage: hammock ci-fix sandbox-check CANARY_FILE")
	}
	conf, err := loadConf()
	if err != nil {
		return err
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	cfg := sandboxcheck.Config{
		Canary:        cmd.Args().Get(0),
		Home:          home,
		Checkout:      ".",
		Writable:      conf.Checkout.Writable,
		AllowedDomain: firstDomain(conf),
	}
	return sandboxcheck.Run(ctx, os.Stdout, sandboxcheck.Checks(cfg))
}

// firstDomain picks the probe of the network allowlist: the first host of the
// configuration, or one of the built-in hosts when the configuration names none.
func firstDomain(conf config.Config) string {
	if len(conf.Sandbox.Domains) > 0 {
		return conf.Sandbox.Domains[0]
	}
	return profile.GitHubDomains[0]
}
