package wait_agent

import (
	"context"
	"encoding/json/jsontext"
	"time"
)

type Tool struct {
	Inbox Inbox
}

type Inbox interface {
	WaitForInput(context.Context, time.Duration) (hasInput bool)
}

func (Tool) Name() string               { return "wait_agent" }
func (Tool) Description() string        { return description }
func (Tool) Parameters() jsontext.Value { return jsontext.Value(parameters) }
func (Tool) Parallel() bool             { return true }

const description = "Wait for input at your next step, including agent messages, completion notifications, and user steering. Returns immediately if new input is pending. `timedOut: false` means new input is pending. Pending input is delivered to you after this call finishes."

const parameters = `{
	"type": "object",
	"properties": {
		"timeout_ms": {"type": "integer", "minimum": 1, "maximum": 3600000, "description": "Wait duration in milliseconds. Defaults to 30000."}
	}
}`
