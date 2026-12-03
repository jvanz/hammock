// Command hammock is the command line tool of Hammock. Its ci-fix command
// implements the steps of the "Hammock CI fix" workflow that run on the
// checkout of the pull request:
//
//	hammock ci-fix collect-logs  save what the agent needs to know about the failed run
//	hammock ci-fix prepare DIR   write the files of the sandbox and create its caches
//	hammock ci-fix run-agent     run the pi agent in the sandbox and verify its change
//	hammock ci-fix sandbox-check CANARY  check that the sandbox blocks what it must block
//	hammock ci-fix open-pr       apply the fix and open a draft pull request for it
//
// Every step reads the configuration of the run (the file that HAMMOCK_CONFIG
// names, ".github/hammock/ci-fix.json" by default). The file of each subcommand holds
// the function that implements it; this file holds the wiring of the command
// line. This is the only package that reads the environment, which keeps the
// packages of internal free of global state.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/moio/hammock/internal/config"

	"github.com/urfave/cli/v3"
)

// defaultConfig is the path of the configuration of the run, relative to the
// checkout that every step runs on.
const defaultConfig = ".github/hammock/ci-fix.json"

// newCommand builds the command line of hammock.
func newCommand() *cli.Command {
	return &cli.Command{
		Name:  "hammock",
		Usage: "take repetitive maintenance work off the maintainer's plate",
		Commands: []*cli.Command{{
			Name:  "ci-fix",
			Usage: "propose a fix for the failed CI run of a pull request",
			Commands: []*cli.Command{
				{
					Name:   "collect-logs",
					Usage:  "save what the agent needs to know about the failed run",
					Action: cmdCollectLogs,
				},
				{
					Name:      "prepare",
					Usage:     "write the files of the sandbox and create its caches",
					ArgsUsage: "DIR",
					Action:    cmdPrepareSandbox,
				},
				{
					Name:   "run-agent",
					Usage:  "run the pi agent in the sandbox and verify its change",
					Action: cmdRunAgent,
				},
				{
					Name:      "sandbox-check",
					Usage:     "check that the sandbox blocks what it must block",
					ArgsUsage: "CANARY_FILE",
					Action:    cmdCheckSandbox,
				},
				{
					Name:   "open-pr",
					Usage:  "apply the fix and open a draft pull request for it",
					Action: cmdOpenPR,
				},
			},
		}},
	}
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "hammock: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	return newCommand().Run(ctx, os.Args)
}

// loadConf reads the configuration of the run.
func loadConf() (config.Config, error) {
	return config.Load(envOr("HAMMOCK_CONFIG", defaultConfig))
}

// env returns the value of an environment variable.
func env(name string) string { return os.Getenv(name) }

// envOr reads the environment, or the default when the name is not set.
func envOr(name, def string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return def
}

// durationEnv reads a Go duration from the environment. An unset variable gives
// the default; a value that is not a duration is an error worth showing, so it
// is reported and the default applies.
func durationEnv(name string, def time.Duration) time.Duration {
	v := env(name)
	if v == "" {
		return def
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		fmt.Fprintf(os.Stderr, "hammock: %s=%q is not a duration, using %s\n", name, v, def)
		return def
	}
	return d
}
