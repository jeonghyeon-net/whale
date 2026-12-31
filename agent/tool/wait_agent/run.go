package wait_agent

import (
	"cmp"
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"math"
	"time"
)

const defaultWait = 30 * time.Second
const maxMilliseconds = math.MaxInt64 / int64(time.Millisecond)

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
	if int64(arguments.Milliseconds) > maxMilliseconds {
		return "", errors.New("timeout_ms is too large")
	}
	hasInput := t.Inbox.WaitForInput(ctx, arguments.wait())
	if err := ctx.Err(); err != nil {
		return "", err
	}
	return fmt.Sprintf(`{"timedOut":%t}`, !hasInput), nil
}

func (a arguments) wait() time.Duration {
	return cmp.Or(time.Duration(a.Milliseconds)*time.Millisecond, defaultWait)
}
