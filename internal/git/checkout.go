package git

import (
	"context"
	"strings"
)

// Author is the identity of a commit that the tool makes.
type Author struct {
	Name  string
	Email string
}

// Checkout is the git checkout in the working directory. Its methods are the
// operations that publishing a fix needs, and they all run git with the safe
// configuration of this package. Signoff adds a "Signed-off-by" line to every
// commit, as repositories that enforce the DCO need.
type Checkout struct {
	Signoff bool
}

// Fetch downloads a branch of origin and returns the commit it points to.
func (Checkout) Fetch(ctx context.Context, branch string) (string, error) {
	if _, err := RunContext(ctx, nil, "fetch", "--quiet", "origin", branch); err != nil {
		return "", err
	}
	return revParse(ctx, "FETCH_HEAD")
}

// Head returns the commit that the checkout is at.
func (Checkout) Head(ctx context.Context) (string, error) {
	return revParse(ctx, "HEAD")
}

// Apply applies a patch file to the working tree and to the index.
func (Checkout) Apply(ctx context.Context, patchFile string) error {
	_, err := RunContext(ctx, nil, "apply", "--index", patchFile)
	return err
}

// Commit commits the index. When the checkout is set to sign off, the commit
// carries a "Signed-off-by" line, as the DCO check of the repository requires.
func (c Checkout) Commit(ctx context.Context, author Author, message string) error {
	args := []string{
		"-c", "user.name=" + author.Name, "-c", "user.email=" + author.Email,
		"commit", "--quiet", "-m", message,
	}
	if c.Signoff {
		args = append(args, "--signoff")
	}
	_, err := RunContext(ctx, nil, args...)
	return err
}

// ForcePush makes branch on origin point to HEAD. The branches of the tool
// belong to the tool, and a new attempt replaces the old one.
func (Checkout) ForcePush(ctx context.Context, branch string) error {
	_, err := RunContext(ctx, nil, "push", "--quiet", "--force", "origin", "HEAD:refs/heads/"+branch)
	return err
}

func revParse(ctx context.Context, rev string) (string, error) {
	out, err := RunContext(ctx, nil, "rev-parse", rev)
	return strings.TrimSpace(out), err
}
