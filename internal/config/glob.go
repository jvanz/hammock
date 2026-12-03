package config

import (
	"fmt"
	"strings"

	"github.com/bmatcuk/doublestar/v4"
)

// validGlob checks a protected glob. `**` matches any number of directory
// levels, including none; `*` matches any run of characters within one level.
// A glob of broken syntax, as `[a-`, is an error now instead of a match that
// is never hit.
func validGlob(glob string) error {
	if strings.ContainsAny(glob, "\\\x00") {
		return fmt.Errorf("the glob %q must use / as the separator and hold no NUL", glob)
	}
	if glob == "" {
		return fmt.Errorf("the glob must not be empty")
	}
	if strings.Contains(glob, "//") {
		return fmt.Errorf("the glob %q must not have an empty level", glob)
	}
	if !doublestar.ValidatePattern(glob) {
		return fmt.Errorf("the glob %q has broken syntax", glob)
	}
	if base := glob[strings.LastIndex(glob, "/")+1:]; base == "" || base == "." || base == ".." {
		return fmt.Errorf("the glob %q must name a file", glob)
	}
	return nil
}

// Match reports whether the path, relative to the checkout, matches the glob.
// The rules of the glob are the ones of doublestar.
func Match(glob, p string) bool {
	ok, err := doublestar.Match(glob, p)
	return err == nil && ok
}
