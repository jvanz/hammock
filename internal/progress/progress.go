// Package progress turns the JSON events of the pi agent into short lines for
// the log of the workflow step.
//
// pi --mode json writes one JSON object per line on its standard output. A line
// that is not an event is dropped, and so are the events that say nothing about
// what the agent does. Tool results are never printed: a result can contain the
// content of any file.
package progress

import (
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/moio/hammock/internal/text"
)

// The longest text of a progress line, in runes, and the units of a duration.
const (
	clipArg         = 200
	clipMessage     = 400
	clipError       = 120
	msPerTenth      = 100
	tenthsPerSecond = 10
)

// Event is an event of pi, as far as the progress lines need it.
type Event struct {
	Type       string         `json:"type"`
	ToolName   string         `json:"toolName"`
	DurationMs int64          `json:"durationMs"`
	IsError    bool           `json:"isError"`
	Args       map[string]any `json:"args"`
	Attempt    float64        `json:"attempt"`
	MaxAttempt float64        `json:"maxAttempts"`
	Error      any            `json:"errorMessage"`
	Message    struct {
		Role    string          `json:"role"`
		Content json.RawMessage `json:"content"`
	} `json:"message"`
}

// Line turns one event into one short line. It reports false for the events
// that stay silent, and for lines that are not events. A result never starts
// with "::": the runner reads such a line as a workflow command.
func Line(raw []byte) (string, bool) {
	var ev Event
	if json.Unmarshal(raw, &ev) != nil {
		return "", false
	}
	switch ev.Type {
	case "tool_execution_start":
		return "[agent] " + ev.ToolName + ": " + text.Clip(text.CleanControl(ev.arg()), clipArg), true
	case "tool_execution_end":
		state := "ok"
		if ev.IsError {
			state = "failed"
		}
		if ev.DurationMs > 0 {
			state += fmt.Sprintf(" (%ss)", oneDecimal(math.Floor(float64(ev.DurationMs)/msPerTenth)/tenthsPerSecond))
		}
		return "[agent]   " + state, true
	case "message_end":
		if ev.Message.Role != "assistant" {
			return "", false
		}
		t := text.CleanControl(messageText(ev.Message.Content))
		if t == "" {
			return "", false
		}
		return "[agent] says: " + text.Clip(t, clipMessage), true
	case "auto_retry_start":
		return fmt.Sprintf("[agent] retry %d of %d: %s", int(ev.Attempt), int(ev.MaxAttempt),
			text.Clip(text.CleanControl(Value(ev.Error)), clipError)), true
	default:
		return "", false
	}
}

// arg is the value that says the most about the action of the tool, or the
// whole argument object when the tool has none of the known fields.
func (ev *Event) arg() string {
	for _, key := range []string{"command", "path", "pattern"} {
		if v, ok := ev.Args[key]; ok {
			return Value(v)
		}
	}
	b, err := json.Marshal(ev.Args)
	if err != nil {
		return ""
	}
	return string(b)
}

// messageText keeps the text blocks of the content of a message. A message can
// contain blocks of any type, for example instructions that it found in a file:
// only the text blocks are printed, and they are clipped.
func messageText(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return s
	}
	var blocks []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	}
	if json.Unmarshal(raw, &blocks) == nil {
		parts := make([]string, 0, len(blocks))
		for _, b := range blocks {
			if b.Type == "text" {
				parts = append(parts, b.Text)
			}
		}
		return strings.Join(parts, " ")
	}
	return string(raw)
}

// Value renders an untrusted JSON value as text.
func Value(v any) string {
	switch t := v.(type) {
	case nil:
		return "null"
	case string:
		return t
	case bool:
		return strconv.FormatBool(t)
	case float64:
		return strconv.FormatFloat(t, 'f', -1, 64)
	default:
		b, err := json.Marshal(v)
		if err != nil {
			return fmt.Sprint(v)
		}
		return string(b)
	}
}

// oneDecimal formats a number with at most one decimal digit, without a
// trailing ".0".
func oneDecimal(f float64) string {
	return strings.TrimSuffix(strconv.FormatFloat(f, 'f', 1, 64), ".0")
}
