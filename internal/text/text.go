// Package text sanitizes untrusted text before hammock puts it in a file of the
// workflow or in the log of a step.
//
// The agent, the build tools and the logs of GitHub run code we do not control:
// a control character can reformat the log of a step, a line that starts with
// "::" is a command for the runner, and a long line fills the log. Everything
// that comes from one of these sources goes through this package first.
package text

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Clip shortens s to n runes and adds "..." when it cuts it. Runes, not bytes:
// a multi-byte character stays whole.
func Clip(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	return string([]rune(s)[:n]) + "..."
}

// CleanControl replaces every control character with a space.
func CleanControl(s string) string {
	if !strings.ContainsFunc(s, unicode.IsControl) {
		return s
	}
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, s)
}

// Quote renders text that we do not control for the log of the step. Every line
// gets a "| " prefix, so nothing in the text can be read as part of the log of
// hammock itself, and "::warning::" stays text. Carriage returns are dropped and
// non-printable bytes become "?".
func Quote(s string) string {
	if s == "" {
		return ""
	}
	s = strings.ReplaceAll(s, "\r", "")
	var out strings.Builder
	for line := range strings.SplitSeq(s, "\n") {
		out.WriteString("| ")
		out.WriteString(escape(line))
		out.WriteByte('\n')
	}
	return out.String()
}

// escape makes one line printable.
func escape(line string) string {
	var b strings.Builder
	b.Grow(len(line))
	for i := range len(line) {
		c := line[i]
		switch {
		case c == '\t' || (c >= 0x20 && c < 0x7f):
			b.WriteByte(c)
		case c < utf8.RuneSelf:
			b.WriteByte('?')
		default:
			// Multi-byte UTF-8: keep it, the log of the runner shows it fine.
			b.WriteByte(c)
		}
	}
	return b.String()
}

// DefuseMentions puts a zero-width space after every "@", so that text from the
// agent cannot notify people or teams when it lands in a pull request.
func DefuseMentions(s string) string {
	return strings.ReplaceAll(s, "@", "@\u200b")
}

// HeadLines returns at most n lines from the start of s.
func HeadLines(s string, n int) []string {
	lines := strings.Split(strings.TrimSuffix(s, "\n"), "\n")
	if len(lines) > n {
		lines = lines[:n]
	}
	return lines
}

const goDownloadPrefix = "go: downloading "

// TailLines returns at most n lines from the end of s, and drops the download
// lines of Go: they are noise that says nothing about a failure.
func TailLines(s string, n int) string {
	var lines []string
	for l := range strings.SplitSeq(strings.TrimSuffix(s, "\n"), "\n") {
		if len(l) > 0 && strings.HasPrefix(l, goDownloadPrefix) {
			continue
		}
		lines = append(lines, l)
	}
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return strings.Join(lines, "\n")
}

// FileName turns the name of a job into a safe file name: everything outside
// [A-Za-z0-9._-] becomes "_".
func FileName(name string) string {
	return strings.Map(func(r rune) rune {
		if (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') ||
			strings.ContainsRune("._-", r) {
			return r
		}
		return '_'
	}, name)
}

// identifierRe accepts the values that name an artifact or a branch segment of
// the workflow: the scope of the run, for example. A value with another shape
// is refused, not mapped to one: the caller, not this package, decides what a
// name means.
var identifierRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,63}$`)

// Identifier checks a name that the workflow hands to hammock and that becomes
// part of a path on GitHub, such as an artifact name or a segment of a branch.
func Identifier(s string) error {
	if !identifierRe.MatchString(s) {
		return fmt.Errorf(
			"%q is not a name of up to 64 letters, digits, dots, dashes or underscores that starts with one",
			s,
		)
	}
	return nil
}

// ProcPrefix marks a line as a line of the tool itself. Lines of the agent and
// of the build tools get the "| " prefix of Quote instead.
const ProcPrefix = "[hammock] "
