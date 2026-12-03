// Package targets writes and reads the file that names the commands that
// verify a fix, and checks a command before the tool runs it.
//
// collect resolves the rules of the configuration against the names of the
// failed jobs and writes one JSON object per line. agent reads the file back
// and runs every command again, on the changed tree.
package targets

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// Target is one command that checks what a failed job of CI checked.
type Target struct {
	// Argv is the command as an argv vector. It never runs through a shell.
	Argv []string `json:"argv"`
}

// argRe accepts only the characters that no shell reads as syntax, so that a
// value from a name of a job cannot start a second command or a variable. Whitespace
// and dollar signs are out, on purpose: commands with such values do not run.
var argRe = regexp.MustCompile(`^[A-Za-z0-9.:_%/,=@+?\[\]-]+$`)

// String renders the command the way the log names it.
func (t Target) String() string { return strings.Join(t.Argv, " ") }

// Validate rejects a command that the tool must not run. The values come with
// the names of the jobs of GitHub, so they are checked here, whatever the
// configuration of the run said.
func (t Target) Validate() error {
	if len(t.Argv) == 0 {
		return fmt.Errorf("the command is empty")
	}
	for i, arg := range t.Argv {
		if strings.ContainsRune(arg, '\x00') {
			return fmt.Errorf("the argument %d must not hold NUL", i)
		}
		if !argRe.MatchString(arg) {
			return fmt.Errorf("the argument %d (%q) is not text of a command line", i, arg)
		}
		if strings.HasPrefix(arg, "/") {
			return fmt.Errorf("the argument %d (%q) must be a path of the checkout, not an absolute one", i, arg)
		}
	}
	for _, arg := range t.Argv {
		if arg == ".." || strings.HasPrefix(arg, "../") || strings.Contains(arg, "/../") {
			return fmt.Errorf("the argument %q leaves the checkout", arg)
		}
	}
	return nil
}

// Safe is Validate plus the checks that need the checkout: every directory
// that the command names after -C must exist as a directory of the checkout.
// The commands run from the root of the checkout.
func (t Target) Safe() error {
	if err := t.Validate(); err != nil {
		return err
	}
	for i := range len(t.Argv) - 1 {
		if t.Argv[i] == "-C" {
			dir := t.Argv[i+1]
			if !validCheckoutPath(dir) {
				return fmt.Errorf("-C %q does not name a directory of the checkout", dir)
			}
			if info, err := os.Stat(dir); err != nil || !info.IsDir() {
				return fmt.Errorf("-C %q is not a directory of the checkout", dir)
			}
		}
	}
	return nil
}

// validCheckoutPath accepts the relative paths of the checkout, and refuses the
// paths that leave it. Validate has already caught the values of a command line.
func validCheckoutPath(p string) bool {
	if p == "" || strings.HasPrefix(p, "/") {
		return false
	}
	for seg := range strings.SplitSeq(p, "/") {
		if seg == "." || seg == ".." || seg == "" {
			return false
		}
	}
	return filepath.Clean(p) == p
}

// WriteFile writes the unique targets, sorted, one object per line, so that a
// rerun is easy to compare with the run before. A command that is not valid
// has no place in the file, and is dropped.
func WriteFile(path string, targets []Target) error {
	seen := map[string]bool{}
	var kept []Target
	for _, t := range targets {
		if t.Validate() != nil { // a command that collect must not run has no place in the file
			continue
		}
		key := strings.Join(t.Argv, "\x1f")
		if seen[key] {
			continue
		}
		seen[key] = true
		kept = append(kept, t)
	}
	sort.Slice(kept, func(i, j int) bool { return kept[i].String() < kept[j].String() })
	var b strings.Builder
	for _, t := range kept {
		line, err := json.Marshal(t)
		if err != nil {
			return err
		}
		b.Write(line)
		b.WriteByte('\n')
	}
	return os.WriteFile(path, []byte(b.String()), 0o600)
}

// ReadFile parses the targets file. A line that is not a command is an error,
// not a skipped line: the agent must not guess what a malformed line meant.
func ReadFile(path string) ([]Target, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read targets: %w", err)
	}
	var targets []Target
	for i, line := range strings.Split(strings.TrimSuffix(string(b), "\n"), "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		var t Target
		if err = json.Unmarshal([]byte(line), &t); err != nil {
			return nil, fmt.Errorf("read targets: line %d: %w", i+1, err)
		}
		if len(t.Argv) == 0 {
			return nil, fmt.Errorf("read targets: line %d is not a command", i+1)
		}
		targets = append(targets, t)
	}
	return targets, nil
}
