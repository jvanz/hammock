// Package execx runs the external commands of the tool with a time limit.
//
// The commands can run longer than they should: a stuck build, an agent that
// lost its way. Every run gets a context with a deadline; when it is exceeded,
// the process is asked to stop, and killed if it is still alive later.
package execx

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"syscall"
	"time"
)

// Grace is the time between the termination signal and the kill signal.
const Grace = 60 * time.Second

// ErrTimeout says that the time limit stopped the command.
var ErrTimeout = errors.New("command reached its time limit")

// Run waits for cmd, or stops it when ctx is done first. A stop is two steps:
// SIGTERM to let the process clean up, and SIGKILL after Grace if it survived.
func Run(ctx context.Context, cmd *exec.Cmd) error {
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start %s: %w", cmd.Path, err)
	}
	// When the package was started, the caller decides whether the context
	// carries a deadline. The two-stage stop runs no matter which of the two
	// ends first: the command itself, or the context.
	stopped := make(chan struct{})
	defer close(stopped)
	go func() {
		select {
		case <-ctx.Done():
			if errors.Is(ctx.Err(), context.Canceled) || errors.Is(ctx.Err(), context.DeadlineExceeded) {
				_ = cmd.Process.Signal(syscall.SIGTERM)
				time.AfterFunc(Grace, func() {
					select {
					case <-stopped:
					default:
						_ = cmd.Process.Kill()
					}
				})
			}
		case <-stopped:
		}
	}()
	if err := cmd.Wait(); err != nil {
		if ctx.Err() != nil {
			return fmt.Errorf("%w (%w)", ErrTimeout, ctx.Err())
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

// ExitCode returns the exit code of the command, or -1 when it did not exit on
// its own, for example when the time limit killed it.
func ExitCode(err error) int {
	if exitErr, ok := errors.AsType[*exec.ExitError](err); ok {
		return exitErr.ExitCode()
	}
	return -1
}
