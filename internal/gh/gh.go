// Package gh talks to GitHub through the gh command line tool.
//
// The tool keeps gh for the API calls: it knows the authentication of the
// runner, the pagination and the enterprise endpoints, and hammock needs none of
// that on its own. The responses that matter are read in Go, not inside a jq
// filter, so that they are checked and tested here.
package gh

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
)

// Client runs gh. The zero value uses the gh on the PATH.
type Client struct{}

// Job is one job of a workflow run, as far as the failed-jobs file needs it.
type Job struct {
	ID          int64    `json:"id"`
	Name        string   `json:"name"`
	URL         string   `json:"url"`
	FailedSteps []string `json:"failed_steps"`
}

// step is one step of a job in the API of GitHub.
type step struct {
	Name       string  `json:"name"`
	Conclusion *string `json:"conclusion"`
}

// apiJob is a job as the API of GitHub answers it.
type apiJob struct {
	ID         int64   `json:"id"`
	Name       string  `json:"name"`
	HTMLURL    string  `json:"html_url"`
	Conclusion *string `json:"conclusion"`
	Steps      []step  `json:"steps"`
}

// FailedJobs lists the failed jobs of a workflow run that this workflow did not
// run itself: otherwise the failure of a job of the agent would start a new run
// on every failure, forever. The ignore regular expressions name the jobs of
// hammock itself; the configuration of the run calls them out.
func (c Client) FailedJobs(ctx context.Context, repo, runID string, ignore []string) ([]Job, error) {
	patterns, err := compileIgnore(ignore)
	if err != nil {
		return nil, err
	}
	raw, err := c.api(ctx, "--paginate",
		fmt.Sprintf("repos/%s/actions/runs/%s/jobs?per_page=100", repo, runID),
		"--jq", ".jobs[]")
	if err != nil {
		return nil, fmt.Errorf("list the jobs of the run: %w", err)
	}
	var jobs []Job
	dec := json.NewDecoder(bytes.NewReader(raw))
	for dec.More() {
		var j apiJob
		if err = dec.Decode(&j); err != nil {
			return nil, fmt.Errorf("read a job of the run: %w", err)
		}
		if j.Conclusion == nil || *j.Conclusion != "failure" || ignored(patterns, j.Name) {
			continue
		}
		job := Job{ID: j.ID, Name: j.Name, URL: j.HTMLURL, FailedSteps: []string{}}
		for _, s := range j.Steps {
			if s.Conclusion != nil && *s.Conclusion == "failure" {
				job.FailedSteps = append(job.FailedSteps, s.Name)
			}
		}
		jobs = append(jobs, job)
	}
	return jobs, nil
}

// notAvailable is what a log file says when the log is gone. GitHub removes the
// logs of a run after a while: one missing log must not cost the whole run its
// context.
const notAvailable = "[the log of this job is not available]\n"

var (
	ansiEscapeRe = regexp.MustCompile(`\x1b\[[0-9;]*[A-Za-z]`)
	logStampRe   = regexp.MustCompile(`^2\d{3}-[01]\d-[0-3]\dT[0-9:.]+Z `)
)

// compileIgnore compiles the expressions that name the jobs to skip.
func compileIgnore(ignore []string) ([]*regexp.Regexp, error) {
	var patterns []*regexp.Regexp
	for _, re := range ignore {
		p, err := regexp.Compile(re)
		if err != nil {
			return nil, fmt.Errorf("ignoreJobs %q: %w", re, err)
		}
		patterns = append(patterns, p)
	}
	return patterns, nil
}

// ignored reports whether a name of a job is one of the ignored jobs. The name
// comes from GitHub, so it is checked with the regular expressions exactly as
// the configuration wrote them.
func ignored(patterns []*regexp.Regexp, jobName string) bool {
	for _, p := range patterns {
		if p.MatchString(jobName) {
			return true
		}
	}
	return false
}

// LogLine removes the ANSI colors and the leading timestamp of a line of a log
// of a job of GitHub Actions, so that the text is easy to search.
func LogLine(l string) string {
	l = ansiEscapeRe.ReplaceAllString(l, "")
	return logStampRe.ReplaceAllString(l, "")
}

// JobLog saves the log of one failed job to w, through LogLine. An unavailable
// log writes notAvailable instead of failing.
func (c Client) JobLog(ctx context.Context, w io.Writer, repo string, jobID int64) error {
	raw, err := c.api(ctx, "--allow-escape-sequences",
		fmt.Sprintf("repos/%s/actions/jobs/%d/logs", repo, jobID))
	if err != nil {
		_, werr := io.WriteString(w, notAvailable)
		return werr
	}
	for line := range strings.SplitSeq(strings.TrimSuffix(string(raw), "\n"), "\n") {
		if _, err = io.WriteString(w, LogLine(line)+"\n"); err != nil {
			return err
		}
	}
	return nil
}

// PRDiff writes what a pull request changed to w, at most limit bytes. A pull
// request can be closed between the collection and this call, so the caller
// treats a failure as a missing diff, not as an error of the collection.
//
// A diff that reaches the limit is cut: the context of the command is the one
// of the caller, and the caller cancels it, or Wait returns when gh is done.
func (c Client) PRDiff(ctx context.Context, w io.Writer, repo, pr string, limit int64) error {
	cmd := exec.CommandContext(ctx, "gh", "pr", "diff", pr, "--repo", repo)
	pipe, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err = cmd.Start(); err != nil {
		return err
	}
	_, copyErr := io.CopyN(w, pipe, limit)
	_, _ = io.Copy(io.Discard, pipe) // let gh finish writing, so that Wait is not early
	if cmdErr := cmd.Wait(); cmdErr != nil && copyErr != nil {
		return fmt.Errorf("gh pr diff %s: %w", pr, cmdErr)
	} else if cmdErr != nil {
		return fmt.Errorf("gh pr diff %s: %w", pr, cmdErr)
	}
	return nil
}

// NewPullRequest describes a draft pull request to open.
type NewPullRequest struct {
	Title string
	Body  string
	Head  string
	Base  string
	Label string
}

// FindPullRequest returns the number of the open pull request from head into
// base, and false when there is none.
func (c Client) FindPullRequest(ctx context.Context, repo, head, base string) (int, bool, error) {
	out, err := c.run(ctx, nil, "pr", "list", "--repo", repo, "--head", head, "--base", base,
		"--state", "open", "--json", "number")
	if err != nil {
		return 0, false, err
	}
	var prs []struct {
		Number int `json:"number"`
	}
	if err = json.Unmarshal(out, &prs); err != nil {
		return 0, false, fmt.Errorf("read the list of pull requests: %w", err)
	}
	if len(prs) == 0 {
		return 0, false, nil
	}
	return prs[0].Number, true, nil
}

// CreatePullRequest opens a draft pull request and returns its URL.
func (c Client) CreatePullRequest(ctx context.Context, repo string, pr NewPullRequest) (string, error) {
	out, err := c.run(ctx, strings.NewReader(pr.Body), "pr", "create", "--repo", repo, "--draft",
		"--base", pr.Base, "--head", pr.Head, "--title", pr.Title, "--body-file", "-", "--label", pr.Label)
	return strings.TrimSpace(string(out)), err
}

// UpdatePullRequest replaces the title and the body of a pull request.
func (c Client) UpdatePullRequest(ctx context.Context, repo string, number int, title, body string) error {
	_, err := c.run(ctx, strings.NewReader(body), "pr", "edit", strconv.Itoa(number), "--repo", repo,
		"--title", title, "--body-file", "-")
	return err
}

// api runs one gh api call and returns its standard output.
func (c Client) api(ctx context.Context, args ...string) ([]byte, error) {
	return c.run(ctx, nil, append([]string{"api"}, args...)...)
}

// run runs gh and returns its standard output. The standard error becomes part
// of the error, because that is where gh says what went wrong.
func (c Client) run(ctx context.Context, stdin io.Reader, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, "gh", args...)
	cmd.Stdin = stdin
	var out, errOut bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errOut
	if err := cmd.Run(); err != nil {
		if msg := strings.TrimSpace(errOut.String()); msg != "" {
			return nil, fmt.Errorf("gh %s: %w: %s", args[0], err, msg)
		}
		return nil, fmt.Errorf("gh %s: %w", args[0], err)
	}
	return out.Bytes(), nil
}
