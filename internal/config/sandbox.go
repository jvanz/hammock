package config

import (
	"fmt"
	"regexp"
	"strings"
	"time"
)

// envNameRe accepts the names of environment variables.
var envNameRe = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// hostRe accepts a single host name of the network allowlist.
var hostRe = regexp.MustCompile(`^[a-z0-9][a-z0-9.-]*[a-z0-9]$`)

func (s Sandbox) validate() error {
	if err := validNames("sandbox.groups", "a group", s.Groups); err != nil {
		return err
	}
	if len(s.Caches) == 0 {
		return fmt.Errorf("sandbox.caches must list at least one path")
	}
	for _, l := range []struct {
		field string
		paths []string
	}{{"read", s.Read}, {"caches", s.Caches}, {"created", s.Created}} {
		for _, p := range l.paths {
			if err := validHostPath(p); err != nil {
				return fmt.Errorf("sandbox.%s: %w", l.field, err)
			}
		}
	}
	if err := validNames("sandbox.env", "an environment variable", s.Env); err != nil {
		return err
	}
	seen := map[string]bool{}
	for _, d := range s.Domains {
		if !hostRe.MatchString(d) {
			return fmt.Errorf("sandbox.domains %q is not a host name", d)
		}
		if seen[d] {
			return fmt.Errorf("sandbox.domains names %q twice", d)
		}
		seen[d] = true
	}
	return nil
}

// validNames accepts a list of names, each one fit for the environment.
func validNames(field, what string, names []string) error {
	for _, n := range names {
		if !envNameRe.MatchString(n) {
			return fmt.Errorf("%s %q is not a name of %s", field, n, what)
		}
	}
	return nil
}

// validHostPath accepts an absolute path of the runner, or a path under the
// home directory: the sandbox never walks the checkout through these lists.
func validHostPath(p string) error {
	if !strings.HasPrefix(p, "$HOME/") && !strings.HasPrefix(p, "/") {
		return fmt.Errorf("%q must start with / or $HOME/", p)
	}
	rest := strings.TrimPrefix(p, "$HOME")
	if strings.Contains(rest, "..") {
		return fmt.Errorf("%q must not name a parent directory", p)
	}
	return nil
}

// AgentLimit limits the time of the agent itself, or def when the file sets none.
func (l Limits) AgentLimit(def time.Duration) (time.Duration, error) {
	return Duration(l.Agent, def)
}

// TargetLimit limits the time of one check of a fix, or def when the file sets none.
func (l Limits) TargetLimit(def time.Duration) (time.Duration, error) {
	return Duration(l.Target, def)
}

// Duration parses a positive Go duration such as "35m", or returns def when s is
// empty.
func Duration(s string, def time.Duration) (time.Duration, error) {
	if s == "" {
		return def, nil
	}
	d, err := time.ParseDuration(s)
	if err != nil || d <= 0 {
		return 0, fmt.Errorf("%q is not a positive duration", s)
	}
	return d, nil
}

func (p PullRequest) validate() error {
	if p.Label == "" {
		return fmt.Errorf("pullRequest.label must not be empty")
	}
	if p.TitlePrefix == "" {
		return fmt.Errorf("pullRequest.titlePrefix must not be empty")
	}
	if p.Author.Name == "" || p.Author.Email == "" {
		return fmt.Errorf("pullRequest.author must have a name and an email")
	}
	return nil
}
