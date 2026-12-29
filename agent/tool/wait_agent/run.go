package wait_agent

import (
	"cmp"
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"time"
)

const defaultWait = 30 * time.Second

type arguments struct {
	Milliseconds int `json:"timeout_ms"`
}

func (t Tool) Run(ctx context.Context, data jsontext.Value) (string, error) {
	var arguments arguments
	if err := json.Unmarshal(data, &arguments); err != nil {
		return "", fmt.Errorf("invalid arguments: %w", err)
	}
	if arguments.Milliseconds < 0 {
		return "", errors.New("timeout_ms must not be negative")
	}
	hasInput := t.Inbox.WaitForInput(ctx, arguments.wait())
	return fmt.Sprintf(`{"timedOut":%t}`, !hasInput), ctx.Err()
}

func (a arguments) wait() time.Duration {
	return cmp.Or(time.Duration(a.Milliseconds)*time.Millisecond, defaultWait)
}
