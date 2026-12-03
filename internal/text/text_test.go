package text

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestQuote(t *testing.T) {
	t.Parallel()
	cases := []struct{ in, want string }{
		{"", ""},
		{"hello", "| hello\n"},
		{"a\nb", "| a\n| b\n"},
		{"a\n\nb", "| a\n| \n| b\n"},
		{"c\r\nutf8", "| c\n| utf8\n"},
		{"ctrl \x1b[31m red", "| ctrl ?[31m red\n"},
		{"tab\tkept", "| tab\tkept\n"},
		{"::warning::evil", "| ::warning::evil\n"},
		{"héllo", "| héllo\n"},
	}
	for _, c := range cases {
		assert.Equal(t, c.want, Quote(c.in), "Quote(%q)", c.in)
	}
}

func TestCleanControl(t *testing.T) {
	t.Parallel()
	assert.Equal(t, "a b c", CleanControl("a\x00b\x07c"))
	assert.Equal(t, "normal text", CleanControl("normal text"))
}

func TestClip(t *testing.T) {
	t.Parallel()
	assert.Equal(t, "abcd", Clip("abcd", 10))
	assert.Equal(t, "hello...", Clip("hello world", 5))
	// Runes, not bytes: a multi-byte character stays whole.
	assert.Equal(t, strings.Repeat("é", 5)+"...", Clip(strings.Repeat("é", 10), 5))
}

func TestTailLines(t *testing.T) {
	t.Parallel()
	assert.Equal(t, "before\nafter\nlast", TailLines("go: downloading golang.org/x/y\nbefore\nafter\nlast", 3))
	assert.Equal(t, "4\n5", TailLines("1\n2\n3\n4\n5", 2))
}

func TestFileName(t *testing.T) {
	t.Parallel()
	assert.Equal(t, "Policy__policies_raw-mutation-policy____linter",
		FileName("Policy (policies/raw-mutation-policy) / linter"))
}

func TestHeadLines(t *testing.T) {
	t.Parallel()
	assert.Equal(t, "1\n2", HeadLines("1\n2\n3\n", 2))
	assert.Equal(t, "1\n2", HeadLines("1\n2\n", 5))
}
