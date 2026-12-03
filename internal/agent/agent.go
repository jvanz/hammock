// Package agent runs the pi agent on the failing checkout and verifies its
// change: the change counts only when the failed make targets pass again.
//
// Everything the agent produces goes to the result directory of the run:
//
//	fix.patch      the change of the agent, only when the targets pass
//	summary.md     the text of the agent for the pull request
//	status         fixed | rejected | no-change | not-verified | targets-fail | error
//	candidate.patch, verify.log, agent.jsonl, agent.err, sessions/
package agent

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/moio/hammock/internal/config"
	"github.com/moio/hammock/internal/execx"
	"github.com/moio/hammock/internal/git"
	"github.com/moio/hammock/internal/patchcheck"
	"github.com/moio/hammock/internal/progress"
	"github.com/moio/hammock/internal/targets"
	"github.com/moio/hammock/internal/text"
)

// Defaults for the limits of a run; the caller applies them.
// The limits of a run. A step of the workflow holds a time limit of its own,
// these two keep a stuck build or a distracted agent from eating all of it.
const (
	DefaultAgentLimit  = 35 * time.Minute
	DefaultTargetLimit = 15 * time.Minute
)

// Sizes of the output that the agent run prints or reads.
const (
	verifyTailLines  = 30               // lines of a failed verify command in the log
	summaryHeadLines = 60               // lines of the summary of the agent in the log
	scanBufferBytes  = 64 * 1024        // first size of the buffer for a line of pi
	scanLimitBytes   = 32 * 1024 * 1024 // the longest line of pi
)

// Result statuses, written to the status file of the run.
const (
	StatusFixed       = "fixed"        // the targets pass again, fix.patch is the change
	StatusRejected    = "rejected"     // the change breaks the rules of the fix workflow
	StatusNoChange    = "no-change"    // the agent changed nothing
	StatusNotVerified = "not-verified" // no target runs the check that failed
	StatusTargetsFail = "targets-fail" // the change does not fix the failure
	StatusError       = "error"        // the run broke before any of the above
)

// Config is everything a run needs. The caller fills it in; the package never
// reads the environment.
type Config struct {
	LogsDir     string // read-only: the failure context of collect
	OutDir      string // writable: the results of the run
	PromptFile  string // the instructions of the agent
	Model       string // the pi model of the run
	PIDir       string // the configuration directory of pi
	AgentLimit  time.Duration
	TargetLimit time.Duration
	// Conf is the validated configuration of the run: the rules for the
	// changed files, and the names of the jobs that this run must not react to.
	Conf config.Config
}

// Validate reports the fields of the configuration that are empty, and a
// configuration of the run that is missing.
func (c Config) Validate() error {
	var missing []string
	for name, value := range map[string]string{
		"LogsDir": c.LogsDir, "OutDir": c.OutDir, "PromptFile": c.PromptFile,
		"Model": c.Model, "PIDir": c.PIDir,
	} {
		if value == "" {
			missing = append(missing, name)
		}
	}
	if c.Conf.Version != config.Version {
		missing = append(missing, "Conf")
	}
	if len(missing) > 0 {
		sort.Strings(missing)
		return fmt.Errorf("agent configuration is incomplete: %s is empty", strings.Join(missing, ", "))
	}
	return nil
}

// Run starts the agent, verifies its change and writes the result files. It
// returns the status value, and the error only for the breaks of the run
// itself: a rejected patch or a failing target is a result, not an error.
func Run(ctx context.Context, cfg Config) (string, error) {
	if err := cfg.Validate(); err != nil {
		return StatusError, err
	}
	if err := os.MkdirAll(filepath.Join(cfg.OutDir, "sessions"), 0o750); err != nil {
		return StatusError, err
	}

	base, err := git.Run(nil, "rev-parse", "HEAD")
	if err != nil {
		return writeStatus(cfg, StatusError, err)
	}
	base = strings.TrimSpace(base)

	fmt.Fprintf(os.Stdout, "%sagent: model %s, time limit %s\n", text.ProcPrefix, cfg.Model, cfg.AgentLimit)
	started := time.Now()
	agentErr := runPi(ctx, cfg)
	fmt.Fprintf(os.Stdout, "%sagent finished after %d seconds\n", text.ProcPrefix, int(time.Since(started).Seconds()))
	if agentErr != nil {
		return writeStatus(cfg, StatusError, agentErr)
	}

	// The .git directory is read-only in the sandbox, so the git commands that
	// record the work of the agent write to the result directory instead.
	env, err := git.ScratchEnv(cfg.OutDir)
	if err != nil {
		return writeStatus(cfg, StatusError, err)
	}

	if _, err = git.Run(env, "add", "-A"); err != nil {
		return writeStatus(cfg, StatusError, err)
	}
	patch, err := git.Patch(env, base)
	if err != nil {
		return writeStatus(cfg, StatusError, err)
	}
	if err = os.WriteFile(filepath.Join(cfg.OutDir, "candidate.patch"), []byte(patch), 0o600); err != nil {
		return StatusError, err
	}
	if patch == "" {
		return writeStatus(cfg, StatusNoChange, nil)
	}

	fmt.Fprintf(os.Stdout, "%sthe change of the agent:\n", text.ProcPrefix)
	stat, err := git.PatchStat(env, base)
	if err != nil {
		return writeStatus(cfg, StatusError, err)
	}
	textPrint(stat)

	// The rules of the fix workflow, checked before any verification runs.
	paths, err := git.PatchPaths(env, base)
	if err != nil {
		return writeStatus(cfg, StatusError, err)
	}
	rejections := patchcheck.Check(cfg.Conf.Checkout, paths)
	if len(rejections) > 0 {
		fmt.Fprintf(os.Stdout, "%sthe agent changed files that it must not change:\n", text.ProcPrefix)
		for _, r := range rejections {
			fmt.Fprintf(os.Stdout, "%s  %v\n", text.ProcPrefix, r)
		}
		return writeStatus(cfg, StatusRejected, nil)
	}

	return verifyTargets(ctx, cfg, patch)
}

// verifyTargets runs the commands that verify the fix for what failed in CI,
// on the changed tree. The patch is what the agent wrote; the files that the
// commands write are not part of it.
func verifyTargets(ctx context.Context, cfg Config, patch string) (string, error) {
	targetList, err := targets.ReadFile(filepath.Join(cfg.LogsDir, "targets.json"))
	if err != nil {
		return writeStatus(cfg, StatusError, err)
	}
	verify, err := os.Create(filepath.Join(cfg.OutDir, "verify.log"))
	if err != nil {
		return StatusError, err
	}
	defer verify.Close()

	ok := true
	verified := 0
	for _, t := range targetList {
		if err = t.Safe(); err != nil {
			fmt.Fprintf(verify, "== skip: %s: %v\n", t.String(), err)
			fmt.Fprintf(os.Stdout, "%sverify: skipped %s: %v\n", text.ProcPrefix, t.String(), err)
			ok = false
			continue
		}
		verified++
		fmt.Fprintf(verify, "== %s\n", t.String())
		fmt.Fprintf(os.Stdout, "%sverify: %s\n", text.ProcPrefix, t.String())
		started := time.Now()
		out, targetErr := runTarget(ctx, cfg, t)
		if targetErr != nil {
			fmt.Fprintf(verify, "== FAIL: %s\n", t.String())
			fmt.Fprintf(
				os.Stdout,
				"%sverify: FAIL %s (%d seconds). The end of its output, without the download lines:\n",
				text.ProcPrefix,
				t.String(),
				int(time.Since(started).Seconds()),
			)
			fmt.Fprint(os.Stdout, text.Quote(text.TailLines(strings.TrimSuffix(string(out), "\n"), verifyTailLines)))
			ok = false
		} else {
			fmt.Fprintf(verify, "== PASS: %s\n", t.String())
			fmt.Fprintf(os.Stdout, "%sverify: PASS %s (%d seconds)\n",
				text.ProcPrefix, t.String(), int(time.Since(started).Seconds()))
		}
		fmt.Fprintf(verify, "%s\n", strings.TrimSuffix(string(out), "\n"))
	}

	switch {
	case verified == 0:
		return writeStatus(cfg, StatusNotVerified, nil)
	case ok:
		if err = os.WriteFile(filepath.Join(cfg.OutDir, "fix.patch"), []byte(patch), 0o600); err != nil {
			return StatusError, err
		}
		return writeStatus(cfg, StatusFixed, nil)
	default:
		return writeStatus(cfg, StatusTargetsFail, nil)
	}
}

// runTarget runs one command that verifies the fix, from the root of the
// checkout, and returns its output.
func runTarget(ctx context.Context, cfg Config, t targets.Target) ([]byte, error) {
	cmdCtx, cancel := context.WithTimeout(ctx, cfg.TargetLimit)
	defer cancel()
	//nolint:gosec // the target passed Safe, and it comes from the validated configuration
	cmd := exec.CommandContext(cmdCtx, t.Argv[0], t.Argv[1:]...)
	out, err := execx.File(cmdCtx, cmd, cfg.OutDir)
	if err != nil && cmdCtx.Err() == nil {
		return out, err
	}
	return out, err
}

// runPi starts pi in the JSON mode and streams its events to the log. The call
// returns when pi is done; every event is already on its way to or in the log.
func runPi(ctx context.Context, cfg Config) error {
	// pi must not load anything of the checkout of the pull request, so that
	// nothing the agent works on can change the behavior of the agent.
	piFlags := []string{
		"--mode", "json",
		"--agent-dir", cfg.PIDir,
		"--no-approve", "--no-extensions", "--no-mcp", "--no-skills",
		"--no-prompt-templates", "--no-themes",
		"--offline",
		"--session-dir", filepath.Join(cfg.OutDir, "sessions"),
		"--provider", "llm", "--model", cfg.Model,
		"--tools", "read,bash,edit,write,grep,find,ls",
		"@" + cfg.PromptFile,
		fmt.Sprintf("The failure is described in %s. Write your summary to %s/summary.md.",
			cfg.LogsDir, cfg.OutDir),
	}
	cmdCtx, cancel := context.WithTimeout(ctx, cfg.AgentLimit)
	defer cancel()
	cmd := exec.CommandContext(cmdCtx, "pi", piFlags...)

	errFile, err := os.Create(filepath.Join(cfg.OutDir, "agent.err"))
	if err != nil {
		return err
	}
	defer errFile.Close()
	cmd.Stderr = errFile

	jsonl, err := os.Create(filepath.Join(cfg.OutDir, "agent.jsonl"))
	if err != nil {
		return err
	}
	defer jsonl.Close()

	pipe, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err = cmd.Start(); err != nil {
		return err
	}
	stream(pipe, jsonl)
	return cmd.Wait()
}

// stream copies the events of pi to the log: every event to the session file,
// and the short progress line of an event to the log of the step.
func stream(pipe io.Reader, jsonl io.Writer) {
	scanner := bufio.NewScanner(pipe)
	scanner.Buffer(make([]byte, 0, scanBufferBytes), scanLimitBytes)
	for scanner.Scan() {
		line := scanner.Bytes()
		if _, err := jsonl.Write(append(line, '\n')); err != nil {
			return
		}
		if p, ok := progress.Line(line); ok {
			fmt.Fprintln(os.Stdout, p)
		}
	}
}

// textPrint writes text of the agent or of a build to the log, quoted.
func textPrint(s string) { fmt.Fprint(os.Stdout, text.Quote(s)) }

// writeStatus records the outcome of the run and returns the status value to
// the caller.
func writeStatus(cfg Config, status string, err error) (string, error) {
	if werr := os.WriteFile(filepath.Join(cfg.OutDir, "status"), []byte(status), 0o600); werr != nil {
		return StatusError, werr
	}
	if status == StatusError && err != nil && !errors.Is(err, context.Canceled) {
		fmt.Fprintf(os.Stdout, "%serror: %v\n", text.ProcPrefix, err)
	}
	if summary := readSummary(cfg); summary != "" {
		printSummary(summary)
	}
	return status, nil
}

// readSummary is the text that the agent wrote for the pull request, or ""
// when it wrote none.
func readSummary(cfg Config) string {
	b, err := os.ReadFile(filepath.Join(cfg.OutDir, "summary.md"))
	if err != nil || len(strings.TrimSpace(string(b))) == 0 {
		return ""
	}
	return string(b)
}

// printSummary shows the first lines of the summary in a group of the runner,
// so that the log of the step stays short.
func printSummary(summary string) {
	fmt.Fprintln(os.Stdout, "::group::[hammock] summary of the agent")
	fmt.Fprint(os.Stdout, text.Quote(strings.Join(text.HeadLines(summary, summaryHeadLines), "\n")+"\n"))
	fmt.Fprintln(os.Stdout, "::endgroup::")
}
