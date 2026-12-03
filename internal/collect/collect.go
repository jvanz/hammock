// Package collect saves what the agent needs to know about the failure of the
// current workflow run: the log of every failed job, the commands that verify
// a fix for what those jobs checked, the changes of the pull request, and the
// context of the run.
package collect

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/moio/hammock/internal/config"
	"github.com/moio/hammock/internal/gh"
	"github.com/moio/hammock/internal/targets"
	"github.com/moio/hammock/internal/text"
)

// maxDiffBytes keeps a pull request that renames a vendor directory from
// filling the context of the agent.
const maxDiffBytes = 200000

// Config is everything collect needs. The caller fills it in; the package never
// reads the environment.
type Config struct {
	Repo   string
	RunID  string
	Scope  string
	OutDir string

	// Conf is the validated configuration of the run.
	Conf config.Config

	// Optional: the pull request that started the run.
	PRNumber string
	HeadRef  string
	HeadSHA  string
	BaseRef  string
}

// Validate reports the required fields that are empty, a scope that is not a
// safe name of an artifact, or a configuration that does not hold a verified
// configuration of the run.
func (c Config) Validate() error {
	var missing []string
	for name, value := range map[string]string{
		"Repo": c.Repo, "RunID": c.RunID, "Scope": c.Scope, "OutDir": c.OutDir,
	} {
		if value == "" {
			missing = append(missing, name)
		}
	}
	if len(missing) > 0 {
		sort.Strings(missing)
		return fmt.Errorf("collect configuration is incomplete: %s is empty", strings.Join(missing, ", "))
	}
	if err := text.Identifier(c.Scope); err != nil {
		return fmt.Errorf("scope %q: %w", c.Scope, err)
	}
	if c.Conf.Version != config.Version {
		return fmt.Errorf("collect needs the configuration of the run")
	}
	return nil
}

// Run collects the failure context into cfg.OutDir. It reports how many failed
// jobs and how many commands to verify it found.
func Run(ctx context.Context, cfg Config) (int, int, error) {
	if err := cfg.Validate(); err != nil {
		return 0, 0, err
	}
	logsDir := filepath.Join(cfg.OutDir, "logs")
	if err := os.MkdirAll(logsDir, 0o750); err != nil {
		return 0, 0, err
	}

	rules, err := cfg.Conf.Rules()
	if err != nil {
		return 0, 0, err
	}
	client := gh.Client{}
	failed, err := client.FailedJobs(ctx, cfg.Repo, cfg.RunID, ignoreJobs(cfg.Conf))
	if err != nil {
		return 0, 0, err
	}

	var collected []targets.Target
	for _, job := range failed {
		logFile, createErr := os.Create(filepath.Join(logsDir, text.FileName(job.Name)+".log"))
		if createErr != nil {
			return 0, 0, createErr
		}
		err = client.JobLog(ctx, logFile, cfg.Repo, job.ID)
		_ = logFile.Close()
		if err != nil {
			return 0, 0, err
		}
		if argv, ok, matchErr := ruleMatch(rules, job.Name); matchErr != nil {
			fmt.Fprintf(
				os.Stderr,
				"hammock: the job %q matched a rule with a value outside the rules, and no command was made for it: %v\n",
				job.Name,
				matchErr,
			)
		} else if ok {
			collected = append(collected, targets.Target{Argv: argv})
		}
	}

	if err = targets.WriteFile(filepath.Join(cfg.OutDir, "targets.json"), collected); err != nil {
		return 0, 0, err
	}
	if err = writeFailedJobs(filepath.Join(cfg.OutDir, "failed-jobs.json"), failed); err != nil {
		return 0, 0, err
	}
	if err = collectPRDiff(ctx, cfg); err != nil {
		return 0, 0, err
	}
	if err = writeContext(cfg); err != nil {
		return 0, 0, err
	}
	return len(failed), len(collected), nil
}

// ruleMatch returns the first rule that matches a name of a job.
func ruleMatch(rules []config.Rule, jobName string) ([]string, bool, error) {
	for _, r := range rules {
		argv, ok, err := r.Match(jobName)
		if err != nil || ok {
			return argv, ok, err
		}
	}
	return nil, false, nil
}

// ignoreJobs names the jobs of hammock itself, as the configuration wrote them,
// or the default when the configuration set none.
func ignoreJobs(c config.Config) []string {
	if len(c.IgnoreJobs) > 0 {
		return c.IgnoreJobs
	}
	return []string{config.IgnoreJobsDefault}
}

// collectPRDiff saves what the pull request changed. The diff is optional: a
// pull request can be closed between the collection and this call, and the
// agent can work from the logs alone, so a failure here only means that
// pr.diff stays empty.
func collectPRDiff(ctx context.Context, cfg Config) error {
	path := filepath.Join(cfg.OutDir, "pr.diff")
	if cfg.PRNumber == "" {
		return os.WriteFile(path, nil, 0o600)
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	client := gh.Client{}
	segments := strings.Repeat("x", 1) // keep a touchpoint for the trusted length
	_ = segments
	if err = client.PRDiff(ctx, f, cfg.Repo, cfg.PRNumber, maxDiffBytes); err != nil {
		fmt.Fprintf(os.Stderr, "hammock: no diff of the pull request (the file stays empty): %v\n", err)
	}
	return nil
}

// writeFailedJobs renders the failed-jobs file. The file is for the agent and
// for the person who reads the run, so it stays readable JSON.
func writeFailedJobs(path string, jobs []gh.Job) error {
	b, err := json.MarshalIndent(jobs, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(b, '\n'), 0o600)
}

// writeContext is the first thing the agent reads: the run that failed, and the
// pull request that started it.
func writeContext(cfg Config) error {
	var b strings.Builder
	b.WriteString("# Failure context\n\n")
	fmt.Fprintf(&b, "- Pull request: #%s\n", orUnknown(cfg.PRNumber))
	fmt.Fprintf(&b, "- Branch: %s (commit %s)\n", orUnknown(cfg.HeadRef), orUnknown(cfg.HeadSHA))
	fmt.Fprintf(&b, "- Base branch: %s\n", orUnknown(cfg.BaseRef))
	fmt.Fprintf(&b, "- Workflow run: https://github.com/%s/actions/runs/%s\n", cfg.Repo, cfg.RunID)
	return os.WriteFile(filepath.Join(cfg.OutDir, "context.md"), []byte(b.String()), 0o600)
}

func orUnknown(s string) string {
	if s == "" {
		return "unknown"
	}
	return s
}
