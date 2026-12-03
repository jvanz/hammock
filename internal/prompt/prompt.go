package prompt

import (
	"bytes"
	_ "embed"
	"os"
	"strings"
	"text/template"

	"github.com/moio/hammock/internal/config"
)

//go:embed core.md
var core string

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

// Render returns the prompt of the agent, ready to write to a file.
func Render(d Data) ([]byte, error) {
	t := template.Must(template.New("core").Parse(core))
	var b bytes.Buffer
	if err := t.Execute(&b, d); err != nil {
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
	b, err := Render(d)
	if err != nil {
		return err
	}
	if err = os.MkdirAll(parent(path), 0o750); err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o600)
}

func parent(p string) string {
	for i := len(p) - 1; i >= 0; i-- {
		if p[i] == '/' {
			return p[:i]
		}
	}
	return "."
}
