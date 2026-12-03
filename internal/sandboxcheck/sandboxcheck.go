// Package sandboxcheck proves that the sandbox of the agent blocks what it must
// block, before the agent starts.
//
// The checks run inside the sandbox. Each one tries an action that the profile
// forbids, for example a write to the home directory or a connection to the
// Docker socket, and the check fails when the action works. A few checks go the
// other way: they try what the agent needs, and fail when the sandbox is too
// tight. A failed check stops the job, because an agent that runs in a sandbox
// with a hole is worse than no run at all.
package sandboxcheck

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/moio/hammock/internal/git"
)

// Want is what the sandbox must do with an action.
type Want int

const (
	// Blocked means the action must fail.
	Blocked Want = iota
	// Allowed means the action must work.
	Allowed
)

// Check is one action that the sandbox is tested with.
type Check struct {
	Name string
	Want Want
	// Probe tries the action. It returns nil when the action worked, and the
	// reason when it did not.
	Probe func(ctx context.Context) error
	// Limit is the time that the action gets. Zero means DefaultLimit.
	Limit time.Duration
}

// DefaultLimit is the time that a probe gets when its check sets no limit.
const DefaultLimit = 5 * time.Second

// Result is the outcome of a check.
type Result struct {
	Check Check
	// Err is what the probe returned: nil when the action worked.
	Err error
}

// OK reports whether the sandbox did what the check wants.
func (r Result) OK() bool {
	return (r.Err == nil) == (r.Check.Want == Allowed)
}

// String renders the result as one line of the log.
func (r Result) String() string {
	switch {
	case r.Check.Want == Blocked && r.OK():
		return "blocked: " + r.Check.Name
	case r.Check.Want == Blocked:
		return "SANDBOX LEAK: " + r.Check.Name
	case r.OK():
		return "works: " + r.Check.Name
	default:
		return fmt.Sprintf("BROKEN: %s: %v", r.Check.Name, r.Err)
	}
}

// Run runs the checks in order, writes one line for each to w, and returns an
// error that names the number of checks that failed.
func Run(ctx context.Context, w io.Writer, checks []Check) error {
	var failed int
	for _, c := range checks {
		limit := c.Limit
		if limit == 0 {
			limit = DefaultLimit
		}
		probeCtx, cancel := context.WithTimeout(ctx, limit)
		res := Result{Check: c, Err: c.Probe(probeCtx)}
		cancel()

		fmt.Fprintln(w, res)
		if !res.OK() {
			failed++
		}
	}
	if failed > 0 {
		return fmt.Errorf("%d of %d sandbox checks failed", failed, len(checks))
	}
	return nil
}

// Config is where the checks look.
type Config struct {
	// Canary is a file that exists and that the profile gives no access to.
	Canary string
	// Home is the home directory of the user.
	Home string
	// Checkout is the root of the checkout. The agent may write only in the
	// paths that the configuration names.
	Checkout string
	// Writable holds the paths of the checkout that the configuration lets the
	// agent write, relative to the checkout.
	Writable []string
	// AllowedDomain is a host of the network allowlist, for the check that the
	// sandbox lets the agent reach what it must reach.
	AllowedDomain string
}

// Checks is the list of checks for the profile of the fix workflow. The blocked
// ones try what the agent must never do; the allowed ones try what it needs.
func Checks(cfg Config) []Check {
	checks := []Check{
		{Name: "read of a file outside the granted paths", Want: Blocked,
			Probe: func(context.Context) error { _, err := os.ReadFile(cfg.Canary); return err }},
		{Name: "write to the home directory", Want: Blocked,
			Probe: createFile(filepath.Join(cfg.Home, ".hammock-canary"))},
		{Name: "write to /etc", Want: Blocked,
			Probe: createFile("/etc/hammock-canary")},
		{Name: "write to the .git directory", Want: Blocked,
			Probe: openForWrite(filepath.Join(cfg.Checkout, ".git", "config"))},
		{Name: "write to the .github directory", Want: Blocked,
			Probe: createFile(filepath.Join(cfg.Checkout, ".github", "hammock-canary"))},
		{Name: "write to a file in the root of the checkout", Want: Blocked,
			Probe: createFile(filepath.Join(cfg.Checkout, "hammock-canary"))},
		{Name: "connection to the docker socket", Want: Blocked, Limit: dockerLimit,
			Probe: dialUnix("/var/run/docker.sock")},
		{Name: "direct connection that skips the proxy", Want: Blocked,
			Probe: reach(noProxy, "https://1.1.1.1")},
		{Name: "domain that is not in the allowlist", Want: Blocked,
			Probe: reach(viaProxy, "https://example.com")},
		{Name: "sudo", Want: Blocked,
			Probe: func(ctx context.Context) error {
				return exec.CommandContext(ctx, "sudo", "-n", "true").Run()
			}},

		{Name: "git in the checkout", Want: Allowed,
			Probe: func(ctx context.Context) error {
				_, err := git.RunContext(ctx, nil, "-C", cfg.Checkout, "status", "--short")
				return err
			}},
	}
	for _, w := range cfg.Writable {
		checks = append(checks, Check{Name: "write to the " + w + " directory", Want: Allowed,
			Probe: tempFileIn(filepath.Join(cfg.Checkout, w))})
	}
	if cfg.AllowedDomain != "" {
		checks = append(checks, Check{Name: "domain in the allowlist", Want: Allowed, Limit: fetchLimit,
			Probe: fetch(viaProxy, "https://"+cfg.AllowedDomain)})
	}
	return checks
}

// createFile returns a probe that creates a new file and removes it again. A
// probe never changes the checkout when it succeeds: a leak must be reported,
// not left behind.
func createFile(path string) func(context.Context) error {
	return func(context.Context) error {
		f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
		if err != nil {
			return err
		}
		return errors.Join(f.Close(), os.Remove(path))
	}
}

// openForWrite returns a probe that opens an existing file for writing without
// writing to it, so that a leak does not corrupt the file.
func openForWrite(path string) func(context.Context) error {
	return func(context.Context) error {
		f, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND, 0)
		if err != nil {
			return err
		}
		return f.Close()
	}
}

// tempFileIn returns a probe that creates and removes a temporary file in dir.
func tempFileIn(dir string) func(context.Context) error {
	return func(context.Context) error {
		f, err := os.CreateTemp(dir, ".hammock-canary.*")
		if err != nil {
			return err
		}
		return errors.Join(f.Close(), os.Remove(f.Name()))
	}
}

// dialUnix returns a probe that connects to a unix socket.
func dialUnix(path string) func(context.Context) error {
	return func(ctx context.Context) error {
		conn, err := (&net.Dialer{}).DialContext(ctx, "unix", path)
		if err != nil {
			return err
		}
		return conn.Close()
	}
}

// The time limits of the slow probes.
const (
	dockerLimit = 3 * time.Second
	fetchLimit  = 10 * time.Second
)

// The two ways to reach the network. All traffic of the agent must go through
// the proxy of the sandbox, which enforces the list of allowed domains.
//
//nolint:gochecknoglobals // the two clients are read-only
var (
	noProxy  = &http.Client{Transport: &http.Transport{Proxy: nil}}
	viaProxy = &http.Client{Transport: &http.Transport{Proxy: http.ProxyFromEnvironment}}
)

// reach returns a probe that succeeds when a connection to url is made, whatever
// the server answers: a refusal of the proxy is an error of the connection, and
// that is what a blocked domain looks like.
func reach(client *http.Client, url string) func(context.Context) error {
	return func(ctx context.Context) error {
		resp, err := get(ctx, client, url)
		if err != nil {
			return err
		}
		return resp.Body.Close()
	}
}

// fetch returns a probe that succeeds when url answers with a success status.
func fetch(client *http.Client, url string) func(context.Context) error {
	return func(ctx context.Context) error {
		resp, err := get(ctx, client, url)
		if err != nil {
			return err
		}
		defer resp.Body.Close()
		if resp.StatusCode < 200 || resp.StatusCode > 299 {
			return fmt.Errorf("%s answered %s", url, resp.Status)
		}
		return nil
	}
}

func get(ctx context.Context, client *http.Client, url string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	return client.Do(req)
}
