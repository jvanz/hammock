// Package config holds the configuration of hammock: the settings that a
// repository tunes to its own layout, in the JSON file that the workflow names
// in HAMMOCK_CONFIG (".github/hammock/ci-fix.json" by default).
//
// The file defines the trust boundary of a run: the paths that the agent may
// write, the check for every failed job and the access of the sandbox. The
// loader of this package keeps it honest: it refuses fields that it does not
// know, so that a typo cannot remove a protection without a word, and the
// tests of the other packages drive what they build from the values here.
package config

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
)

// Version is the only version of the format that this code reads.
const Version = 1

// Config is the decoded and validated ci-fix.json file.
type Config struct {
	// Schema is the optional URL of a JSON schema. It is accepted and
	// ignored.
	Schema string `json:"$schema,omitempty"`
	// Version must be 1.
	Version int `json:"version"`
	// Checkout says where the agent may write inside the checkout.
	Checkout Checkout `json:"checkout"`
	// Verify maps the failed jobs of CI to the commands that check a fix.
	Verify []VerifyRule `json:"verify"`
	// IgnoreJobs names the jobs of the run that hammock must not react to:
	// the jobs of hammock itself. An absent value gives IgnoreJobsDefault.
	IgnoreJobs []string `json:"ignoreJobs"`
	// Sandbox extends the built-in sandbox base with the access that the
	// target checks and the build tools of the repository need.
	Sandbox Sandbox `json:"sandbox"`
	// Prompt names the repository text that the agent reads.
	Prompt Prompt `json:"prompt"`
	// Limits are the time limits of a run. Absent fields keep the defaults
	// of the run.
	Limits Limits `json:"limits"`
	// PullRequest holds the settings of the pull request that hammock opens.
	PullRequest PullRequest `json:"pullRequest"`
}

// IgnoreJobsDefault is what this package applies when the file sets no value:
// the jobs of the workflow of hammock carry this prefix.
const IgnoreJobsDefault = "^Hammock CI fix"

// Checkout is the writable part of the checkout, and the files inside it that
// a person of the repository decides about.
type Checkout struct {
	// Writable lists the paths that the agent may change, relative to the
	// checkout. Everything else, including .git and .github, is read-only.
	Writable []string `json:"writable"`
	// Protected names the files inside the writable paths that the agent
	// must not change. The reason ends up in the log for a rejected change.
	Protected []Protected `json:"protected"`
}

// Protected is one glob of files that a person maintains.
type Protected struct {
	Glob   string `json:"glob"`
	Reason string `json:"reason"`
}

// VerifyRule maps a name of a job to the command that checks the fix for what
// that job runs. The rules are tried in order, and the first match wins.
type VerifyRule struct {
	// Job is a regular expression on the name of the job. It may carry named
	// captures, which Run can place in its arguments.
	Job string `json:"job"`
	// Run is the command as an argv vector. Values of the named captures
	// replace {name} in the arguments. It never runs through a shell.
	Run []string `json:"run"`
}

// Sandbox is the access of the sandbox beyond the built-in base. The tool
// always keeps the hard parts: the credential of the model stays with the
// proxy of the sandbox, and the agent never runs with a right that it does not
// need. The values here only add what the build of the repository needs.
type Sandbox struct {
	// Groups are the groups of the nono sandbox for the toolchains, on top of
	// the groups that every run needs.
	Groups []string `json:"groups"`
	// Read lists the absolute paths, or $HOME/..., that the sandbox reads.
	Read []string `json:"read"`
	// Caches lists $HOME/... paths that the tool creates before the sandbox
	// starts, so that it can grant writes to them. The caches of the build
	// tools of the repository live here.
	Caches []string `json:"caches"`
	// Created lists $HOME/... or absolute paths that the tool creates before
	// the sandbox starts, but that it does not grant: the sandbox of nono
	// reaches them through its default profile, but it cannot create the
	// directories itself.
	Created []string `json:"created"`
	// Env lists the names of the environment variables of the build, on top
	// of the ones that every run needs.
	Env []string `json:"env"`
	// Domains are the network hosts on top of the GitHub ones. The first one
	// is also the probe of the sandbox check, so the order is meaningful.
	Domains []string `json:"domains"`
}

// Prompt points to the text of the repository that the hall of the prompt gets.
type Prompt struct {
	// Addendum is the path, in the checkout, of the repository part of the
	// prompt of the agent.
	Addendum string `json:"addendum"`
}

// Limits are the time limits of a run, as durations such as "35m".
type Limits struct {
	// Agent limits the time of the agent itself.
	Agent string `json:"agent"`
	// Target limits the time of one check of a fix.
	Target string `json:"target"`
}

// PullRequest holds the settings of the pull request that hammock opens.
type PullRequest struct {
	// Label is one label of the pull request.
	Label string `json:"label"`
	// TitlePrefix starts the title, for example "chore(deps):".
	TitlePrefix string `json:"titlePrefix"`
	// Signoff adds "Signed-off-by" to the commit, as repositories that
	// enforce the DCO need.
	Signoff bool `json:"signoff"`
	// Author is the identity of the commit author.
	Author Author `json:"author"`
}

// Author is the identity of the commit of a fix.
type Author struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

// Load reads and validates the file of path.
func Load(path string) (Config, error) {
	f, err := os.Open(path)
	if err != nil {
		return Config{}, fmt.Errorf("open the configuration: %w", err)
	}
	defer f.Close()
	return Read(f)
}

// Read reads and validates the configuration from r.
func Read(r io.Reader) (Config, error) {
	var c Config
	dec := json.NewDecoder(r)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&c); err != nil {
		return Config{}, fmt.Errorf("read the configuration: %w", err)
	}
	// A decoder with a strict set of fields must also see the end of the document.
	if dec.More() {
		return Config{}, fmt.Errorf("read the configuration: unexpected content after the JSON object")
	}
	if err := c.Validate(); err != nil {
		return Config{}, err
	}
	return c, nil
}
