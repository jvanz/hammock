// Package patchcheck checks the files that the agent changed against the
// writable paths of the configuration, and against the files that the
// configuration keeps out of its hands.
//
// The agent is asked to stay within bounds, but asking is not checking: this
// package is the check. It runs before any verification, so a change that
// breaks the rules is rejected before the tool spends time on the commands
// that verify the fix.
package patchcheck

import (
	"fmt"
	"path"
	"strings"

	"github.com/moio/hammock/internal/config"
	"github.com/moio/hammock/internal/text"
)

// violation describes one file that the agent must not change.
type violation struct {
	paths  string
	reason string
}

// Error makes violation satisfy error.
func (v violation) Error() string {
	return fmt.Sprintf("%s: %s", text.CleanControl(v.paths), text.CleanControl(v.reason))
}

// Check inspects the paths that the staged changes touch. It returns one
// error per file outside the rules, or nil when the agent stayed inside them.
func Check(c config.Checkout, paths []string) []error {
	var rejections []error
	for _, p := range paths {
		rejections = append(rejections, checkOne(c, p)...)
	}
	return rejections
}

// checkOne checks one file of the change against the boundary of the checkout.
func checkOne(c config.Checkout, p string) []error {
	p = path.Clean(p)
	var inWritable bool
	for _, w := range c.Writable {
		if p == w || strings.HasPrefix(p, w+"/") {
			inWritable = true
			break
		}
	}
	if !inWritable {
		return []error{violation{p, "the fix may only touch " + strings.Join(c.Writable, ", ")}}
	}
	var out []error
	for _, prot := range c.Protected {
		if config.Match(prot.Glob, p) {
			out = append(out, violation{p, prot.Reason})
			break
		}
	}
	return out
}
