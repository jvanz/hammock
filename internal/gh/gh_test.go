package gh

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLogLine(t *testing.T) {
	t.Parallel()
	cases := []struct{ in, want string }{
		{"2025-06-21T10:00:00.1234567Z ready", "ready"},
		{"\x1b[31mred\x1b[0m text", "red text"},
		{"2025-06-21T10:00:00.1234567Z \x1b[1mgood", "good"},
		{"no timestamp", "no timestamp"},
	}
	for _, c := range cases {
		assert.Equal(t, c.want, logLine(c.in), "logLine(%q)", c.in)
	}
}
