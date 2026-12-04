// Command sherpa is the harness of Hammock: the command that runs the agent
// for it. Its ci-fix command implements the steps of the "Sherpa CI fix"
// workflow that run on the checkout of the pull request:
//
//	sherpa ci-fix collect-logs  save what the agent needs to know about the failed run
//	sherpa ci-fix run DIR       write the files of the sandbox, check it, and run the agent in it
//	sherpa ci-fix open-pr       apply the fix and open a draft pull request for it
//
// The sandbox of the run holds the agent and nothing else. The run command
// proves that the sandbox holds it: its payload is a shell script that runs
// inside the sandbox, where the agent would run.
//
// Every step reads the configuration of the run (the file that SHERPA_CONFIG
// names, ".github/sherpa/ci-fix.json" by default). The file of each subcommand holds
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
const defaultConfig = ".github/sherpa/ci-fix.json"

// version is the release of sherpa; GoReleaser sets it at link time.
var version = "dev"

// newCommand builds the command line of sherpa.
func newCommand() *cli.Command {
	return &cli.Command{
		Name:    "sherpa",
		Version: version,
		Usage:   "take repetitive maintenance work off the maintainer's plate",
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
					Name:      "run",
					Usage:     "write the files of the sandbox, check it, and run the agent in it",
					ArgsUsage: "DIR",
					Action:    cmdRun,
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
		fmt.Fprintf(os.Stderr, "sherpa: %v\n", err)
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
	return config.Load(envOr("SHERPA_CONFIG", defaultConfig))
}

// envOr reads the environment, or the default when the name is not set.
func envOr(name, def string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return def
}

// durationEnv reads a positive Go duration from the environment. An unset
// variable gives the default; a value that is not a duration is an error, the
// same as in the configuration file.
func durationEnv(name string, def time.Duration) (time.Duration, error) {
	d, err := config.Duration(os.Getenv(name), def)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", name, err)
	}
	return d, nil
}
