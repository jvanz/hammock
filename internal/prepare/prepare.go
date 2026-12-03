// Package prepare turns the configuration of the run into the files and the
// directories that the workflow needs before the sandbox starts:
//
//	DIR/profile.json  the profile of the nono sandbox
//	DIR/prompt.md     the prompt of the agent, from the core and the addendum
//
// It also creates the cache directories that the profile lets the sandbox
// write in: the sandbox cannot create them itself, and a cache of a build tool
// must exist when the sandbox starts.
//
// The command runs on the runner, outside the sandbox, with the checkout of the
// pull request as its working directory.
package prepare

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/moio/hammock/internal/config"
	"github.com/moio/hammock/internal/profile"
	"github.com/moio/hammock/internal/prompt"
)

// Runner is the environment of the workflow step. The caller fills it in, so
// that the package keeps no global state.
type Runner struct {
	// Conf is the validated configuration of the run.
	Conf config.Config
	// Base is the directory of the run on the runner.
	Base string
	// LLM is the URL of the model provider, which the proxy of the sandbox
	// forwards to.
	LLM string
	// About describes the run in the profile, for the person who read it.
	About string
}

// Run writes the files and creates the caches of the run.
func Run(r Runner) error {
	if r.Base == "" {
		return fmt.Errorf("the directory of the run must not be empty")
	}
	if r.LLM == "" {
		return fmt.Errorf("the URL of the model provider must not be empty")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("find the home directory: %w", err)
	}

	// The checked configuration starts every one of these paths either at $HOME
	// or at the root of the file system.
	for _, dir := range slices.Concat(r.Conf.Sandbox.Caches, r.Conf.Sandbox.Created) {
		path := dir
		if rest, ok := strings.CutPrefix(dir, "$HOME/"); ok {
			path = filepath.Join(home, rest)
		}
		if err = os.MkdirAll(path, 0o750); err != nil {
			return fmt.Errorf("create the directory %s: %w", dir, err)
		}
	}

	if err = profile.Write(filepath.Join(r.Base, "profile.json"), profile.Input{
		Conf:        r.Conf,
		Upstream:    r.LLM,
		Description: r.About,
	}); err != nil {
		return err
	}
	text, err := addendum(r.Conf)
	if err != nil {
		return err
	}
	return prompt.Write(filepath.Join(r.Base, "prompt.md"), prompt.Data{
		Writable:  r.Conf.Checkout.Writable,
		Protected: r.Conf.Checkout.Protected,
		Addendum:  text,
	})
}

// addendum reads the file that the configuration names, relative to the
// checkout. A configuration with no addendum names none; a missing addendum
// file is a break of the run, not a silent empty section.
func addendum(c config.Config) (string, error) {
	if c.Prompt.Addendum == "" {
		return "", nil
	}
	b, err := os.ReadFile(c.Prompt.Addendum)
	if err != nil {
		return "", fmt.Errorf("read the prompt addendum: %w", err)
	}
	return strings.TrimSpace(string(b)), nil
}
