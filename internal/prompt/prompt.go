// Package prompt renders the prompt of the agent from the core text and from the
// configuration of the run.
package prompt

import (
	"bytes"
	_ "embed"
	"os"
	"path/filepath"
	"strings"
	"text/template"

	"github.com/moio/hammock/internal/config"
)

//go:embed core.md
var core string

//nolint:gochecknoglobals // parsed once, read-only
var coreTemplate = template.Must(template.New("core").Parse(core))

// Data is the part of the prompt that comes from the configuration and from
// the repository.
type Data struct {
	// Writable holds the paths of the checkout that the agent may change.
	Writable []string
	// Protected holds the globs of the files that a person maintains, with the
	// reason for each one.
	Protected []config.Protected
	// Addendum is the text of the repository, from the file that the
	// configuration names. It may be empty.
	Addendum string
}

// render returns the prompt of the agent, ready to write to a file.
func render(d Data) ([]byte, error) {
	var b bytes.Buffer
	if err := coreTemplate.Execute(&b, d); err != nil {
		return nil, err
	}
	return []byte(collapseBlankLines(b.String())), nil
}

// collapseBlankLines pulls a run of blank lines back to one, so that a missing
// list or addendum leaves no hole behind.
func collapseBlankLines(s string) string {
	for strings.Contains(s, "\n\n\n") {
		s = strings.ReplaceAll(s, "\n\n\n", "\n\n")
	}
	return s
}

// Write renders the prompt of the agent to path, with its parent directory.
func Write(path string, d Data) error {
	b, err := render(d)
	if err != nil {
		return err
	}
	if err = os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o600)
}
