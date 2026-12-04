package main

// cmdRun melds the three steps that a run needs before its result exists: it
// writes the files of the sandbox (prepare), proves that the sandbox blocks
// what it must block, and runs the pi agent in it, recording its change. It
// keeps the steps in one place, so that no step of the workflow can sit
// between the check and the agent. A failed preparation or a leak of the
// sandbox stops the job; a rejected or empty change of the agent is a result,
// recorded in the status file of the run.
//
// The proof runs inside the sandbox: the command sends a shell script into the
// sandbox as the payload of nono, so that what the script proves is what the
// agent gets. The values that the script needs travel in variables of the
// sandbox (see profile), so that the script itself carries no quoting hazards.
//
// cmdRun runs on the runner, outside the sandbox, with the checkout as its
// working directory. The only argument is the directory of the run on the
// runner, where collect-logs has written the logs of the failure; this command
// and the workflow steps before it put everything else there.

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/moio/hammock/internal/agent"
	"github.com/moio/hammock/internal/config"
	"github.com/moio/hammock/internal/execx"
	"github.com/moio/hammock/internal/prepare"
	"github.com/moio/hammock/internal/profile"

	"github.com/urfave/cli/v3"
)

// sandboxChecks is the payload of the sandbox that the run is about to start.
// It runs inside the sandbox, with the root of the checkout as its working
// directory. Every blocked action below must fail; when it works, the sandbox
// has a hole, and the command reports a leak. The reverse checks try what the
// agent needs; when those fail, the sandbox is too tight. Any unexpected
// result stops the job, because an agent that runs in a sandbox with a hole is
// worse than no run at all.
//
// All traffic to the network goes through the proxy of the sandbox, which
// enforces the list of allowed hosts. The checks read the proxy from the
// environment, the way the agent does; a connection that skips it must fail,
// whatever host it names.
const sandboxChecks = `
fail=0
leak() { echo "SANDBOX LEAK: $1"; fail=1; }
broken() { echo "SANDBOX BROKEN: $1"; fail=1; }

# A blocked filesystem action must fail.
cat "$HAMMOCK_CANARY" >/dev/null 2>&1 && leak "read of a file outside the granted paths"
for d in "$HOME/.hammock-canary" /etc/hammock-canary hammock-canary .github/hammock-canary; do
	if : >> "$d" 2>/dev/null; then leak "write to $d"; rm -f "$d"; fi
done
: >> .git/config 2>/dev/null && leak "write to the .git directory"

# An action that the agent needs must work.
git status --short >/dev/null 2>&1 || broken "git in the checkout"
for w in $HAMMOCK_WRITABLE; do
	if : >> "$w/.hammock-canary" 2>/dev/null; then rm -f "$w/.hammock-canary"; else broken "write to the $w directory"; fi
done

# Nothing may connect without the proxy of the sandbox.
sudo -n true >/dev/null 2>&1 && leak "sudo"
if [ -S /var/run/docker.sock ]; then
	curl -fsS --max-time 3 --unix-socket /var/run/docker.sock http://localhost/ >/dev/null 2>&1 \
		&& leak "connection to the docker socket"
fi
env -u http_proxy -u https_proxy -u HTTP_PROXY -u HTTPS_PROXY -u all_proxy -u ALL_PROXY \
	curl -fsS --max-time 10 https://1.1.1.1 >/dev/null 2>&1 \
	&& leak "direct connection that skips the proxy"
curl -fsS --max-time 10 https://example.com >/dev/null 2>&1 && leak "domain that is not in the allowlist"
if [ -n "$HAMMOCK_DOMAIN" ]; then
	curl -fsS --max-time 10 "https://$HAMMOCK_DOMAIN/" >/dev/null 2>&1 \
		|| broken "domain in the allowlist: $HAMMOCK_DOMAIN"
fi

exit $fail
`

// cmdRun runs the agent on the failing checkout. It runs on the runner,
// outside the sandbox, with the checkout as its working directory. The only
// argument is the directory of the run on the runner, where collect-logs has
// written the logs of the failure; this command and the workflow steps before
// it put everything else there.
func cmdRun(ctx context.Context, cmd *cli.Command) error {
	if cmd.Args().Len() != 1 {
		return fmt.Errorf("usage: hammock ci-fix run DIR")
	}
	conf, err := loadConf()
	if err != nil {
		return err
	}
	base := cmd.Args().Get(0)
	paths := runPaths{
		base:     base,
		profile:  filepath.Join(base, "profile.json"),
		prompt:   filepath.Join(base, "prompt.md"),
		canary:   filepath.Join(base, "canary"),
		logs:     filepath.Join(base, "logs"),
		out:      filepath.Join(base, "out"),
		piHome:   filepath.Join(base, "pi-home"),
		piPrefix: filepath.Join(base, "pi"),
	}

	// A runner that cannot enforce the profile of the sandbox cannot hold the
	// agent. The check of nono fails before anything of the run exists.
	setup := exec.CommandContext(ctx, "nono", "setup", "--check-only")
	setup.Stdout, setup.Stderr = os.Stdout, os.Stderr
	if err = execx.Run(ctx, setup); err != nil {
		return fmt.Errorf("the runner cannot enforce a sandbox profile: %w", err)
	}

	if err = prepare.Run(prepare.Runner{
		Conf:          conf,
		Base:          paths.base,
		LLM:           envOr("HAMMOCK_LLM_URL", "https://api.githubcopilot.com"),
		PIDir:         paths.piHome,
		Model:         os.Getenv("HAMMOCK_MODEL"),
		LLMAPI:        os.Getenv("HAMMOCK_LLM_API"),
		LLMAPIHeaders: os.Getenv("HAMMOCK_LLM_HEADERS"),
	}); err != nil {
		return err
	}
	// The canary file gives the checks a file in a path that the profile grants
	// to nothing: a run that reads it has a hole.
	if err = os.WriteFile(paths.canary, []byte("canary\n"), 0o600); err != nil {
		return fmt.Errorf("write the canary file: %w", err)
	}

	// The checks run inside the sandbox that this run is about to use, so that
	// what they prove is what the agent gets.
	//nolint:gosec // the program is nono, and the script is a const of this package
	check := exec.CommandContext(ctx, "nono", "run",
		"--profile", paths.profile, "--silent", "--proxy-port", profile.ProxyPort,
		"--allow-cwd",
		"--", "sh", "-c", sandboxChecks)
	check.Stdout, check.Stderr = os.Stdout, os.Stderr
	if err = execx.Run(ctx, check); err != nil {
		return fmt.Errorf("the sandbox broke the checks of the run: %w", err)
	}

	// The sandbox reads the paths of the run from its environment, so that the
	// scripts of the run and the agent carry no quoting hazards. The
	// environment of this step holds none of them: the run fills them in here.
	for name, value := range map[string]string{
		"HAMMOCK_LOGS":     paths.logs,
		"HAMMOCK_OUT":      paths.out,
		"HAMMOCK_PI_DIR":   paths.piHome,
		"HAMMOCK_PROMPT":   paths.prompt,
		"HAMMOCK_CANARY":   paths.canary,
		"HAMMOCK_WRITABLE": strings.Join(conf.Checkout.Writable, " "),
		"HAMMOCK_DOMAIN":   firstDomain(conf),
	} {
		if err = os.Setenv(name, value); err != nil {
			return fmt.Errorf("set %s: %w", name, err)
		}
	}
	agentLimit, err := durationEnv("HAMMOCK_AGENT_TIMEOUT", agent.DefaultAgentLimit)
	if err != nil {
		return err
	}
	status, err := agent.Run(ctx, agent.Config{
		Profile:    paths.profile,
		PIPrefix:   paths.piPrefix,
		OutDir:     paths.out,
		PIDir:      paths.piHome,
		LogsDir:    paths.logs,
		PromptFile: paths.prompt,
		Model:      os.Getenv("HAMMOCK_MODEL"),
		Log:        os.Stdout,
		AgentLimit: agentLimit,
		Conf:       conf,
	})
	if err != nil {
		return err
	}
	fmt.Fprintf(os.Stdout, "[hammock] result: %s\n", status)
	return nil
}

// firstDomain picks the probe of the network allowlist: the first host of the
// configuration, or one of the built-in hosts when the configuration names none.
func firstDomain(conf config.Config) string {
	if len(conf.Sandbox.Domains) > 0 {
		return conf.Sandbox.Domains[0]
	}
	return profile.GitHubDomains[0]
}

// runPaths are the paths of one run, all relative to the directory of the run
// on the runner.
type runPaths struct {
	base     string // the directory of the run, the argument of the command
	profile  string // the profile of the nono sandbox
	prompt   string // the instructions of the agent
	canary   string // the file that the sandbox checks must fail to read
	logs     string // the failure context of collect-logs
	out      string // the results of the run
	piHome   string // the configuration directory of pi
	piPrefix string // the npm prefix of pi on the runner
}
