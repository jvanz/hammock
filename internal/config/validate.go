package config

import (
	"fmt"
	"path"
	"regexp"
	"strings"
	"time"
)

// Validate checks every value of the configuration. The checks keep the file
// honest: a value that this package accepts cannot escape the checkout, run a
// shell of its own, or silently drop a protection.
func (c Config) Validate() error {
	if c.Version != Version {
		return fmt.Errorf("version must be %d, not %d", Version, c.Version)
	}
	if err := c.Checkout.validate(); err != nil {
		return err
	}
	if len(c.Verify) == 0 {
		return fmt.Errorf("verify must hold at least one rule")
	}
	for _, r := range c.Verify {
		if err := r.validate(); err != nil {
			return fmt.Errorf("verify: %w", err)
		}
	}
	for _, re := range c.IgnoreJobs {
		if _, err := regexp.Compile(re); err != nil {
			return fmt.Errorf("ignoreJobs %q: %w", re, err)
		}
	}
	if err := c.Sandbox.validate(); err != nil {
		return err
	}
	if c.Prompt.Addendum != "" {
		if err := validRelPath(c.Prompt.Addendum); err != nil {
			return fmt.Errorf("prompt.addendum: %w", err)
		}
	}
	if _, err := c.Limits.AgentLimit(time.Minute); err != nil {
		return fmt.Errorf("limits.agent: %w", err)
	}
	if _, err := c.Limits.TargetLimit(time.Minute); err != nil {
		return fmt.Errorf("limits.target: %w", err)
	}
	if err := c.PullRequest.validate(); err != nil {
		return err
	}
	return nil
}

func (c Checkout) validate() error {
	if len(c.Writable) == 0 {
		return fmt.Errorf("checkout.writable must name at least one path")
	}
	for _, w := range c.Writable {
		if err := validWritable(w); err != nil {
			return fmt.Errorf("checkout.writable: %w", err)
		}
	}
	globs := map[string]bool{}
	for _, p := range c.Protected {
		if !globs[p.Glob] {
			if err := validGlob(p.Glob); err != nil {
				return fmt.Errorf("checkout.protected: %w", err)
			}
			globs[p.Glob] = true
		}
		if p.Reason == "" {
			return fmt.Errorf("checkout.protected %q: reason must not be empty", p.Glob)
		}
	}
	return nil
}

func validWritable(w string) error {
	if err := validRelPath(w); err != nil {
		return err
	}
	if w == ".git" || strings.HasPrefix(w, ".git/") || w == ".github" || strings.HasPrefix(w, ".github/") {
		return fmt.Errorf("%q is not writable: it holds the code of the tool", w)
	}
	return nil
}

func validRelPath(p string) error {
	if p == "" {
		return fmt.Errorf("the path must not be empty")
	}
	if strings.ContainsRune(p, '\\') {
		return fmt.Errorf("%q must use / as the separator", p)
	}
	if path.Clean(p) != p {
		return fmt.Errorf("%q is not a clean path", p)
	}
	if path.IsAbs(p) {
		return fmt.Errorf("%q must be a path in the checkout, not an absolute one", p)
	}
	if p == "." || path.Base(p) == ".." || strings.ContainsRune(p, 0) {
		return fmt.Errorf("%q is not a path inside the checkout", p)
	}
	return nil
}

// Anchor accepts the names of directories, files and branches: the characters
// that need no quoting anywhere on a command line.
const Anchor = "^[A-Za-z0-9._/-]+$"

var anchorRe = regexp.MustCompile(Anchor)

// valueSafe checks a value that comes out of a log, or of a name of a job,
// before it replaces a placeholder of a command: it must not escape the
// checkout with "..", and it must not carry characters that a command line
// reads as syntax.
func valueSafe(s string) bool {
	return anchorRe.MatchString(s) && !strings.HasPrefix(s, "/") &&
		!strings.Contains(s, "..") && s != "."
}
