// Package agent runs the pi agent on the failing checkout and records its
// change. The change counts only when it obeys the rules of the fix workflow;
// the checks that verify the fix run on the pull request that Hammock opens
// for it.
//
// Everything the agent produces goes to the result directory of the run:
//
//	fix.patch      the change of the agent
//	summary.md     the text of the agent for the pull request
//	status         fixed | rejected | no-change | error
//	candidate.patch, agent.jsonl, agent.err, sessions/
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
	"strings"
	"time"

	"github.com/moio/hammock/internal/config"
	"github.com/moio/hammock/internal/execx"
	"github.com/moio/hammock/internal/git"
	"github.com/moio/hammock/internal/patchcheck"
	"github.com/moio/hammock/internal/profile"
	"github.com/moio/hammock/internal/progress"
	"github.com/moio/hammock/internal/text"
)

// Defaults for the limits of a run; the caller applies them. A step of the
// workflow holds a time limit of its own, and this one keeps a distracted
// agent from eating all of it.
const (
	DefaultAgentLimit = 35 * time.Minute
)

// Sizes of the output that the agent run prints or reads.
const (
	summaryHeadLines = 60               // lines of the summary of the agent in the log
	scanBufferBytes  = 64 * 1024        // first size of the buffer for a line of pi
	scanLimitBytes   = 32 * 1024 * 1024 // the longest line of pi
)

// Result statuses, written to the status file of the run.
const (
	StatusFixed    = "fixed"     // the change obeys the rules, fix.patch is the change
	StatusRejected = "rejected"  // the change breaks the rules of the fix workflow
	StatusNoChange = "no-change" // the agent changed nothing
	StatusError    = "error"     // the run broke before any of the above
)

// piScript runs pi in the sandbox. The paths of the run come in through the
// environment of the sandbox, so that the script carries no quoting hazards;
// the profile lets the sandbox pass every variable in it on to pi. The shell
// wraps pi only to keep the text that pi prints about itself off the log of
// the step and in the error file where the result of the run keeps it.
const piScript = `exec pi --mode json --agent-dir "$HAMMOCK_PI_DIR" --no-approve \
  --no-extensions --no-mcp --no-skills --no-prompt-templates --no-themes \
  --offline --session-dir "$HAMMOCK_OUT/sessions" --provider llm \
  --model "$HAMMOCK_MODEL" --tools read,bash,edit,write,grep,find,ls \
  @"$HAMMOCK_PROMPT" \
  "The failure is described in $HAMMOCK_LOGS. Write your summary to $HAMMOCK_OUT/summary.md." \
  2>"$HAMMOCK_OUT/agent.err"`

// seconds is the whole number of seconds since t.
func seconds(t time.Time) int { return int(time.Since(t).Seconds()) }

// Config is everything a run needs. The caller fills it in; the package never
// reads the environment.
type Config struct {
	Profile    string    // the profile file of the nono sandbox for this run
	PIPrefix   string    // read-only: the npm prefix of pi on the runner
	OutDir     string    // writable: the results of the run
	PIDir      string    // the configuration directory of pi, also read by pi
	LogsDir    string    // read-only: the failure context of collect, also read by pi
	PromptFile string    // the instructions of the agent, read by pi
	Model      string    // the pi model of the run
	Log        io.Writer // the log of the step: progress lines and results
	AgentLimit time.Duration
	// Conf is the validated configuration of the run: the rules for the
	// changed files, and the names of the jobs that this run must not react to.
	Conf config.Config
}

// Validate reports the fields of the configuration that are empty, and a
// configuration of the run that is missing.
func (c Config) Validate() error {
	return config.Required("agent", map[string]bool{
		"Profile": c.Profile != "", "PIPrefix": c.PIPrefix != "", "OutDir": c.OutDir != "",
		"PIDir": c.PIDir != "", "LogsDir": c.LogsDir != "", "PromptFile": c.PromptFile != "",
		"Model": c.Model != "", "Log": c.Log != nil, "Conf": c.Conf.Version == config.Version,
	})
}

// Run starts the agent and writes the result files. It returns the status
// value. A rejected patch and a break of the run are both results, recorded in
// the status file. The error means that the run could not even start or record
// its status.
func Run(ctx context.Context, cfg Config) (string, error) {
	if err := cfg.Validate(); err != nil {
		return StatusError, err
	}
	if err := os.MkdirAll(filepath.Join(cfg.OutDir, "sessions"), 0o750); err != nil {
		return StatusError, err
	}

	base, err := git.Checkout{}.Head(ctx)
	if err != nil {
		return writeStatus(cfg, StatusError, err)
	}

	fmt.Fprintf(cfg.Log, "%sagent: model %s, time limit %s\n", text.ProcPrefix, cfg.Model, cfg.AgentLimit)
	started := time.Now()
	agentErr := runPi(ctx, cfg)
	fmt.Fprintf(cfg.Log, "%sagent finished after %d seconds\n", text.ProcPrefix, seconds(started))
	if agentErr != nil {
		return writeStatus(cfg, StatusError, agentErr)
	}

	// The recording of the change runs on the runner, outside the sandbox:
	// only pi and the build of the repository run in the sandbox, so nothing
	// else can write to the result paths. The git commands write their index
	// and objects to the result directory instead of .git, so that the patch
	// is the change of one run against the commit that failed CI.
	env, err := git.ScratchEnv(cfg.OutDir)
	if err != nil {
		return writeStatus(cfg, StatusError, err)
	}

	if _, err = git.Run(ctx, env, "add", "-A"); err != nil {
		return writeStatus(cfg, StatusError, err)
	}
	patch, err := git.Patch(ctx, env, base)
	if err != nil {
		return writeStatus(cfg, StatusError, err)
	}
	if err = os.WriteFile(filepath.Join(cfg.OutDir, "candidate.patch"), []byte(patch), 0o600); err != nil {
		return writeStatus(cfg, StatusError, err)
	}
	if patch == "" {
		return writeStatus(cfg, StatusNoChange, nil)
	}

	fmt.Fprintf(cfg.Log, "%sthe change of the agent:\n", text.ProcPrefix)
	stat, err := git.PatchStat(ctx, env, base)
	if err != nil {
		return writeStatus(cfg, StatusError, err)
	}
	fmt.Fprint(cfg.Log, text.Quote(stat))

	// The rules of the fix workflow, checked before any verification runs.
	paths, err := git.PatchPaths(ctx, env, base)
	if err != nil {
		return writeStatus(cfg, StatusError, err)
	}
	rejections := patchcheck.Check(cfg.Conf.Checkout, paths)
	if len(rejections) > 0 {
		fmt.Fprintf(cfg.Log, "%sthe agent changed files that it must not change:\n", text.ProcPrefix)
		for _, r := range rejections {
			fmt.Fprintf(cfg.Log, "%s  %v\n", text.ProcPrefix, r)
		}
		return writeStatus(cfg, StatusRejected, nil)
	}

	return writeStatus(cfg, StatusFixed, nil)
}

// runPi runs pi inside the nono sandbox and streams its events to the log. The
// sandbox only holds pi and what the build of the repository runs, so nothing
// else can write to the result paths or reach the key of the model provider.
// The call returns when pi is done; every event is already on its way to or in
// the log. The events reach the reader unmodified: nono passes them through,
// and the runner captures them without a terminal, which keeps nono from
// putting a terminal between the sandbox and the reader.
func runPi(ctx context.Context, cfg Config) error {
	cmdCtx, cancel := context.WithTimeout(ctx, cfg.AgentLimit)
	defer cancel()
	//nolint:gosec // the program is nono, and the arguments come from the validated run
	cmd := exec.CommandContext(cmdCtx, "nono", "run",
		"--profile", cfg.Profile, "--silent", "--no-diagnostics",
		"--proxy-port", profile.ProxyPort, "--allow-cwd",
		"--allow", cfg.OutDir, "--allow", cfg.PIDir,
		"--read", cfg.LogsDir, "--read", cfg.PIPrefix,
		"--", "sh", "-c", piScript)
	execx.Graceful(cmd)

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
	streamErr := stream(pipe, jsonl, cfg.Log)
	return errors.Join(cmd.Wait(), streamErr)
}

// stream copies the events of pi to the log: every event to the session file,
// and the short progress line of an event to the log of the step. When it
// fails, it still reads the rest of the pipe, so that pi never blocks on a
// full pipe.
func stream(pipe io.Reader, jsonl, log io.Writer) error {
	scanner := bufio.NewScanner(pipe)
	scanner.Buffer(make([]byte, 0, scanBufferBytes), scanLimitBytes)
	var err error
	for err == nil && scanner.Scan() {
		line := scanner.Bytes()
		_, err = fmt.Fprintf(jsonl, "%s\n", line)
		if p, ok := progress.Line(line); ok {
			fmt.Fprintln(log, p)
		}
	}
	err = errors.Join(err, scanner.Err())
	_, _ = io.Copy(io.Discard, pipe)
	return err
}

// writeStatus records the outcome of the run and returns the status value to
// the caller.
func writeStatus(cfg Config, status string, err error) (string, error) {
	if werr := os.WriteFile(filepath.Join(cfg.OutDir, "status"), []byte(status), 0o600); werr != nil {
		return StatusError, werr
	}
	if status == StatusError && err != nil && !errors.Is(err, context.Canceled) {
		fmt.Fprintf(cfg.Log, "%serror: %v\n", text.ProcPrefix, err)
	}
	if summary := readSummary(cfg); summary != "" {
		printSummary(cfg.Log, summary)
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
func printSummary(w io.Writer, summary string) {
	fmt.Fprintln(w, "::group::[hammock] summary of the agent")
	fmt.Fprint(w, text.Quote(text.HeadLines(summary, summaryHeadLines)+"\n"))
	fmt.Fprintln(w, "::endgroup::")
}
