// Package execx runs the external commands of the tool with a time limit.
//
// The commands can run longer than they should: a stuck build, an agent that
// lost its way. Every run gets a context with a deadline; when it is exceeded,
// the process is asked to stop, and killed if it is still alive later.
package execx

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"syscall"
	"time"
)

// Grace is the time between the termination signal and the kill signal.
const Grace = 60 * time.Second

// Graceful makes cmd stop in two steps when its context ends: SIGTERM to let
// the process clean up, and SIGKILL after Grace if it survived. Call it before
// cmd starts. The default of [exec.CommandContext] is an immediate SIGKILL.
func Graceful(cmd *exec.Cmd) {
	cmd.Cancel = func() error { return cmd.Process.Signal(syscall.SIGTERM) }
	cmd.WaitDelay = Grace
}

// Run waits for cmd, and stops it in two steps (see Graceful) when ctx is done
// first. The context of cmd must be ctx.
func Run(ctx context.Context, cmd *exec.Cmd) error {
	Graceful(cmd)
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return fmt.Errorf("%s: %w: %w", cmd.Path, err, ctx.Err())
		}
		return fmt.Errorf("%s: %w", cmd.Path, err)
	}
	return nil
}

// File runs cmd like Run and collects its standard output and its standard
// error in a file of outDir: the output of a long run does not have to stay in
// memory, and the caller can show the end of the output of a failed run.
func File(ctx context.Context, cmd *exec.Cmd, outDir string) ([]byte, error) {
	f, err := os.CreateTemp(outDir, "output.")
	if err != nil {
		return nil, fmt.Errorf("create the output file: %w", err)
	}
	path := f.Name()
	defer os.Remove(path)
	cmd.Stdout, cmd.Stderr = f, f
	runErr := Run(ctx, cmd)
	_ = f.Close() // the reads below need the writes of the flushed process
	out, readErr := os.ReadFile(path)
	if readErr != nil {
		return nil, fmt.Errorf("read the output of %s: %w", cmd.Path, readErr)
	}
	return out, runErr
}
