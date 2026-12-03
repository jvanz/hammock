package config

import (
	"fmt"
	"path"
	"strings"
)

// validGlob checks the syntax of a glob. `**` matches any number of directory
// levels, including none; `*` matches any run of characters within one level.
// The check runs a match on two harmless segments, so that a pattern of broken
// syntax, as `[a-`, becomes an error now instead of a match that is never hit.
func validGlob(glob string) error {
	if glob == "" {
		return fmt.Errorf("the glob must not be empty")
	}
	if strings.ContainsAny(glob, "\\\\0") {
		return fmt.Errorf("the glob %q must use / as the separator", glob)
	}
	cleaned, err := cleanGlob(glob)
	if err != nil {
		return err
	}
	for seg := range strings.SplitSeq(cleaned, "/") {
		if seg == "**" {
			continue
		}
		if _, err = path.Match(seg, "x"); err != nil {
			return fmt.Errorf("the glob %q: %w", glob, err)
		}
	}
	return nil
}

// cleanGlob cleans the levels of a glob: `**/x` and `x` must behave alike at
// the root, so the leading `**/` of a glob only stays when something follows
// the names after it. Anything else is not a clean path.
func cleanGlob(glob string) (string, error) {
	levels := strings.Split(glob, "/")
	base := levels[len(levels)-1]
	if base == "" || base == "." || base == ".." {
		return "", fmt.Errorf("the glob %q must name a file", glob)
	}
	return path.Clean(glob), nil
}

// Match reports whether the path, relative to the checkout, matches the glob.
func Match(glob, p string) bool {
	return matchSegs(strings.Split(glob, "/"), strings.Split(p, "/"))
}

// matchSegs matches the levels of a glob against the levels of a path, one by
// one. A `**` level consumes any number of path levels, including none, and
// the rest of the glob must match the rest of the path.
func matchSegs(globs, parts []string) bool {
	for len(globs) > 0 {
		if globs[0] == "**" {
			for used := 0; used <= len(parts); used++ {
				if matchSegs(globs[1:], parts[used:]) {
					return true
				}
			}
			return false
		}
		if len(parts) == 0 {
			return false
		}
		if ok, err := path.Match(globs[0], parts[0]); err != nil || !ok {
			return false
		}
		globs, parts = globs[1:], parts[1:]
	}
	return len(parts) == 0
}
