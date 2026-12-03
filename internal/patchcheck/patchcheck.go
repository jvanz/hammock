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
	"slices"
	"strings"

	"github.com/moio/hammock/internal/config"
	"github.com/moio/hammock/internal/text"
)

// violation describes one file that the agent must not change.
type violation struct {
	path   string
	reason string
}

// Error makes violation satisfy error.
func (v violation) Error() string {
	return fmt.Sprintf("%s: %s", text.CleanControl(v.path), text.CleanControl(v.reason))
}

// Check inspects the paths that the staged changes touch. It returns one
// error per file outside the rules, or nil when the agent stayed inside them.
func Check(c config.Checkout, paths []string) []error {
	var rejections []error
	for _, p := range paths {
		if err := checkOne(c, p); err != nil {
			rejections = append(rejections, err)
		}
	}
	return rejections
}

// checkOne checks one file of the change against the boundary of the checkout.
// It returns nil when the file is inside the rules.
func checkOne(c config.Checkout, p string) error {
	p = path.Clean(p)
	inWritable := slices.ContainsFunc(c.Writable, func(w string) bool {
		return p == w || strings.HasPrefix(p, w+"/")
	})
	if !inWritable {
		return violation{p, "the fix may only touch " + strings.Join(c.Writable, ", ")}
	}
	for _, prot := range c.Protected {
		if config.Match(prot.Glob, p) {
			return violation{p, prot.Reason}
		}
	}
	return nil
}
