// Package prepare turns the configuration of the run into the files and the
// directories of the sandbox before it starts:
//
//	DIR/profile.json          the profile of the nono sandbox
//	DIR/prompt.md             the prompt of the agent
//	PIDir/models.json         the provider configuration of pi
//
// It also creates the cache directories that the profile lets the sandbox
// write in: the sandbox cannot create them itself, and a cache of a build tool
// must exist when the sandbox starts.
//
// The command runs on the runner, outside the sandbox, with the checkout of the
// pull request as its working directory.
package prepare

import (
	"encoding/json"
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
	// PIDir is the configuration directory of pi on the runner.
	PIDir string
	// Model is the model of the agent, as pi names it.
	Model string
	// LLMAPI is the API of the model provider, as pi names it.
	LLMAPI string
	// LLMAPIHeaders are the headers for the model provider, a JSON object.
	LLMAPIHeaders string
}

// Run writes the files and creates the caches of the run.
func Run(r Runner) error {
	if r.Base == "" {
		return fmt.Errorf("the directory of the run must not be empty")
	}
	if r.LLM == "" {
		return fmt.Errorf("the URL of the model provider must not be empty")
	}
	if r.PIDir == "" {
		return fmt.Errorf("the directory of pi must not be empty")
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
		Description: "Sandbox of the AI agent that proposes a fix for a failing CI run",
	}); err != nil {
		return err
	}
	if err = writeModels(r); err != nil {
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

// writeModels writes the provider configuration of pi: the agent meets the
// proxy of nono on the fixed port of the sandbox, and the proxy adds the key
// of the model provider to every request. The agent never sees the key.
func writeModels(r Runner) error {
	if err := json.Unmarshal([]byte(r.LLMAPIHeaders), &map[string]any{}); err != nil {
		return fmt.Errorf("the headers of the model provider are not a JSON object")
	}
	b, err := json.Marshal(map[string]any{"providers": map[string]any{
		//nolint:gosec // apiKey names the variable of the key, not a key
		"llm": map[string]any{
			"baseUrl": "http://127.0.0.1:" + profile.ProxyPort + "/llm",
			"api":     r.LLMAPI,
			"apiKey":  "$HAMMOCK_LLM_TOKEN",
			"headers": r.LLMAPIHeaders,
			"models":  []map[string]string{{"id": r.Model, "name": r.Model}},
		},
	}})
	if err != nil {
		return err
	}
	if err = os.MkdirAll(r.PIDir, 0o750); err != nil {
		return fmt.Errorf("create the directory of pi: %w", err)
	}
	return os.WriteFile(filepath.Join(r.PIDir, "models.json"), b, 0o600)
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
