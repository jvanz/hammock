// Package git runs the git commands of the tool on the checkout of the pull
// request.
//
// The checkout is untrusted: the agent can edit it, and a hook, a pager or a
// diff driver of the checkout is program code. The commands of this package run
// git with a configuration that cannot run code, and they keep the writes out
// of .git, which the sandbox holds read-only.
package git

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

// safeConfig keeps git from running program code of the checkout.
//
//nolint:gochecknoglobals // read-only table
var safeConfig = []string{
	"-c", "core.fsmonitor=false",
	"-c", "core.hooksPath=/dev/null",
	"-c", "diff.external=",
	"-c", "core.pager=cat",
}

// Run runs git with the safe configuration and returns its standard output. env
// replaces the environment of the process when it is not nil. git stops when
// ctx is done.
func Run(ctx context.Context, env []string, args ...string) (string, error) {
	//nolint:gosec // the program is git, and the callers pass the arguments
	cmd := exec.CommandContext(ctx, "git", slices.Concat(safeConfig, args)...)
	if env != nil {
		cmd.Env = env
	}
	var out, errOut bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errOut
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(errOut.String())
		if msg != "" {
			return "", fmt.Errorf("git %s: %w: %s", args, err, msg)
		}
		return "", fmt.Errorf("git %s: %w", args, err)
	}
	return out.String(), nil
}

// ScratchEnv returns the environment for the git commands that record the work
// of the agent. The .git directory of the checkout is read-only in the sandbox,
// so git writes its index and its objects to outDir, and reads the objects of
// the checkout through the alternates.
func ScratchEnv(outDir string) ([]string, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return nil, err
	}
	objectsDir := filepath.Join(outDir, "git-objects")
	if err = os.MkdirAll(objectsDir, 0o750); err != nil {
		return nil, err
	}
	index, err := os.ReadFile(".git/index")
	if err != nil {
		return nil, fmt.Errorf("read the git index of the checkout: %w", err)
	}
	indexPath := filepath.Join(outDir, "git-index")
	//nolint:gosec // outDir is the result directory of the run
	if err = os.WriteFile(indexPath, index, 0o600); err != nil {
		return nil, err
	}
	env := append(os.Environ(),
		"GIT_INDEX_FILE="+indexPath,
		"GIT_OBJECT_DIRECTORY="+objectsDir,
		"GIT_ALTERNATE_OBJECT_DIRECTORIES="+filepath.Join(cwd, ".git", "objects"),
	)
	return env, nil
}

// Patch returns the diff of the staged changes against base, in the format of
// git apply.
func Patch(ctx context.Context, env []string, base string) (string, error) {
	return diff(ctx, env, base)
}

// PatchStat is the --stat form of Patch.
func PatchStat(ctx context.Context, env []string, base string) (string, error) {
	return diff(ctx, env, base, "--stat")
}

// diff runs git diff on the staged changes, with the options that keep it from
// running program code of the checkout.
func diff(ctx context.Context, env []string, base string, opts ...string) (string, error) {
	args := append([]string{"diff", "--cached", "--no-ext-diff", "--no-textconv", "--no-color"}, opts...)
	return Run(ctx, env, append(args, base)...)
}

// PatchPaths lists the files that the staged changes touch, separated by NUL.
func PatchPaths(ctx context.Context, env []string, base string) ([]string, error) {
	raw, err := Run(ctx, env, "diff", "--cached", "--name-only", "-z", base)
	if err != nil {
		return nil, err
	}
	var paths []string
	for p := range strings.SplitSeq(strings.TrimSuffix(raw, "\x00"), "\x00") {
		if p != "" {
			paths = append(paths, p)
		}
	}
	return paths, nil
}
