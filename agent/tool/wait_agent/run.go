package wait_agent

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"time"
)

const (
	defaultWait = 30 * time.Second
	maxWait     = time.Hour
)

type arguments struct {
	Milliseconds int `json:"timeout_ms"`
}

func (t Tool) Run(ctx context.Context, data jsontext.Value) (string, error) {
	var arguments arguments
	if err := json.Unmarshal(data, &arguments); err != nil {
		return "", fmt.Errorf("invalid arguments: %w", err)
	}
	wait, err := arguments.wait()
	if err != nil {
		return "", err
	}
	hasInput := t.Inbox.WaitForInput(ctx, wait)
	return fmt.Sprintf(`{"timedOut":%t}`, !hasInput), ctx.Err()
}

func (a arguments) wait() (time.Duration, error) {
	if a.Milliseconds < 0 {
		return 0, errors.New("timeout_ms must not be negative")
	}
	if a.Milliseconds == 0 {
		return defaultWait, nil
	}
	if int64(a.Milliseconds) > int64(maxWait/time.Millisecond) {
		return 0, fmt.Errorf("timeout_ms must be at most %d", int64(maxWait/time.Millisecond))
	}
	return time.Duration(a.Milliseconds) * time.Millisecond, nil
}
