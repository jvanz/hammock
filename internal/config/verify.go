package config

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// Rule is a VerifyRule with its regular expression compiled once.
type Rule struct {
	source   VerifyRule
	re       *regexp.Regexp
	captures []string
}

var placeholderRe = regexp.MustCompile(`\{([A-Za-z][A-Za-z0-9_]*)\}`)

// validate is the part of the checks of Validate that belongs to one rule.
func (r VerifyRule) validate() error {
	if strings.ContainsRune(r.Job, '\x00') {
		return fmt.Errorf("the job expression must not hold NUL")
	}
	re, err := regexp.Compile(r.Job)
	if err != nil {
		return fmt.Errorf("the job expression %q: %w", r.Job, err)
	}
	if len(r.Run) == 0 {
		return fmt.Errorf("the command of %q must have at least one argument", r.Job)
	}
	captures := map[string]bool{}
	for _, name := range re.SubexpNames() {
		if name != "" {
			captures[name] = true
		}
	}
	for _, arg := range r.Run {
		if strings.ContainsRune(arg, '\x00') {
			return fmt.Errorf("an argument of %q must not hold NUL", r.Job)
		}
		if arg == "" {
			return fmt.Errorf("an argument of %q must not be empty", r.Job)
		}
		for _, m := range placeholderRe.FindAllStringSubmatch(arg, -1) {
			if !captures[m[1]] {
				return fmt.Errorf("%q of %q names a capture that the job expression does not define", arg, r.Job)
			}
		}
	}
	return nil
}

// Rules compiles the rules of the configuration. The caller calls it once and
// reuses the result for every failed job of the run.
func (c Config) Rules() ([]Rule, error) {
	rules := make([]Rule, 0, len(c.Verify))
	for _, r := range c.Verify {
		compiled, err := compile(r)
		if err != nil {
			return nil, err
		}
		rules = append(rules, compiled)
	}
	return rules, nil
}

// compile checks one rule and compiles its job expression.
func compile(r VerifyRule) (Rule, error) {
	if strings.ContainsRune(r.Job, '\x00') {
		return Rule{}, fmt.Errorf("%q must not hold NUL", r.Job)
	}
	run := strings.Join(r.Run, "\x1f")
	if len(r.Run) == 0 || strings.ContainsRune(run, '\x00') {
		return Rule{}, fmt.Errorf("the command of %q must have at least one argument, without NUL", r.Job)
	}
	re, err := regexp.Compile(r.Job)
	if err != nil {
		return Rule{}, fmt.Errorf("the job expression %q: %w", r.Job, err)
	}
	compiled := Rule{source: r, re: re, captures: re.SubexpNames()}
	for _, arg := range r.Run {
		for _, m := range placeholderRe.FindAllStringSubmatch(arg, -1) {
			if !slices.Contains(compiled.captures, m[1]) {
				return Rule{}, fmt.Errorf("%q names a capture of %q that does not exist", arg, r.Job)
			}
		}
	}
	return compiled, nil
}

// TargetFor returns the command that verifies a fix for a job: the first rule
// that matches the name of the job, with the values of its named captures in
// the arguments of the command. It reports false when no rule matches.
//
// A matched job with a capture value that valueSafe refuses is reported as an
// error instead of a command: the rule matched, so the job did run a check,
// and a silent skip would say that nothing verified the fix when in fact a
// check was not safe to rerun.
func (c Config) TargetFor(job string) ([]string, bool, error) {
	rules, err := c.Rules()
	if err != nil {
		return nil, false, err
	}
	for _, r := range rules {
		argv, ok, matchErr := r.Match(job)
		if matchErr != nil || ok {
			return argv, ok, matchErr
		}
	}
	return nil, false, nil
}

// indexesPerGroup is the number of indexes that a match holds for each group:
// the start and the end.
const indexesPerGroup = 2

// argv fills the capture values into the command. Every value is refused, not
// sanitized: a name of a job comes from GitHub, and nothing outside the checks
// of this package may decide where a value lands on a command line.
func (r Rule) argv(m []string) ([]string, error) {
	values := make(map[string]string, len(m)/indexesPerGroup)
	for i, name := range r.captures {
		if name == "" {
			continue
		}
		if !valueSafe(m[i]) {
			return nil, fmt.Errorf("%q is not safe as a value of %s", m[i], name)
		}
		values[name] = m[i]
	}
	argv := make([]string, len(r.source.Run))
	for i, arg := range r.source.Run {
		argv[i] = placeholderRe.ReplaceAllStringFunc(arg, func(p string) string {
			return values[p[1:len(p)-1]]
		})
	}
	return argv, nil
}

// Match resolves a rule against a name of a job. It reports false when the
// name does not match. A name that matches with a capture value outside the
// rules of valueSafe is an error, not a skip: the job did run a check, and the
// run must not pretend that nothing verified the fix.
func (r Rule) Match(jobName string) ([]string, bool, error) {
	m := r.re.FindStringSubmatch(jobName)
	if m == nil {
		return nil, false, nil
	}
	argv, err := r.argv(m)
	if err != nil {
		return nil, true, err
	}
	return argv, true, nil
}
