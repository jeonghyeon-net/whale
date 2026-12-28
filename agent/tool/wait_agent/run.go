package wait_agent

import (
	"cmp"
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"time"
)

const (
	defaultWait = 30 * time.Second
	minWait     = 10 * time.Second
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
	hasInput := t.Inbox.WaitForInput(ctx, arguments.wait())
	return fmt.Sprintf(`{"timedOut":%t}`, !hasInput), ctx.Err()
}

func (a arguments) wait() time.Duration {
	milliseconds := min(max(a.Milliseconds, 0), int(maxWait/time.Millisecond))
	return max(cmp.Or(time.Duration(milliseconds)*time.Millisecond, defaultWait), minWait)
}
