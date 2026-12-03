package progress

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// requireLine checks that the event is reported as the given line.
func requireLine(t *testing.T, event, want string) {
	t.Helper()
	line, ok := Line([]byte(event))
	require.True(t, ok, "%s must be reported", event)
	assert.Equal(t, want, line)
}

func TestToolStart(t *testing.T) {
	t.Parallel()
	requireLine(t,
		`{"type":"tool_execution_start","toolName":"bash","args":{"command":"make -C policies/x lint"}}`,
		"[agent] bash: make -C policies/x lint")
}

func TestToolStartPrefersCommand(t *testing.T) {
	t.Parallel()
	requireLine(t, `{"type":"tool_execution_start","toolName":"bash","args":{"command":"ls","path":"/tmp"}}`,
		"[agent] bash: ls")
}

func TestToolEnd(t *testing.T) {
	t.Parallel()
	requireLine(t, `{"type":"tool_execution_end","isError":false,"durationMs":1234}`, "[agent]   ok (1.2s)")
	requireLine(t, `{"type":"tool_execution_end","isError":true}`, "[agent]   failed")
}

func TestAssistantMessage(t *testing.T) {
	t.Parallel()
	requireLine(
		t,
		`{"type":"message_end","message":{"role":"assistant","content":[{"type":"text","text":"I will fix it"},{"type":"tool_use","id":"t"}]}}`,
		"[agent] says: I will fix it",
	)
	requireLine(t, `{"type":"message_end","message":{"role":"assistant","content":"hello"}}`, "[agent] says: hello")
}

func TestUserMessageStaysSilent(t *testing.T) {
	t.Parallel()
	_, ok := Line([]byte(`{"type":"message_end","message":{"role":"user","content":"x"}}`))
	assert.False(t, ok, "the messages of the user must stay silent")
}

func TestRetry(t *testing.T) {
	t.Parallel()
	requireLine(t, `{"type":"auto_retry_start","attempt":2,"maxAttempts":3,"errorMessage":"rate limited"}`,
		"[agent] retry 2 of 3: rate limited")
}

func TestSilentLines(t *testing.T) {
	t.Parallel()
	for _, s := range []string{
		"not json",
		`{"type":"session_start"}`,
		`{"type":"tool_execution_update"}`,
		`{"type":"message_end","message":{"role":"assistant","content":[]}}`,
	} {
		_, ok := Line([]byte(s))
		assert.False(t, ok, "%q must stay silent", s)
	}
}

func TestLineIsOnePrefixedLine(t *testing.T) {
	t.Parallel()
	// The agent could try to make the runner run a workflow command through its
	// output: every progress line must stay one line that starts with [agent].
	line, ok := Line([]byte(`{"type":"message_end","message":{"role":"assistant","content":"::warning::it worked"}}`))
	require.True(t, ok)
	assert.Regexp(t, `^\[agent\] says: [^\n]*$`, line)
}
