package loop

import (
	"cmp"
	"context"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"sync"

	"github.com/jeonghyeon-net/whale/agent/session"
)

const maxParallelTools = 10

func (a *Agent) runTools(ctx context.Context, calls []session.ToolCall) error {
	var err error
	for len(calls) > 0 && err == nil {
		count := a.countRunnableTogether(calls)
		err = cmp.Or(a.runTogether(ctx, calls[:count]), ctx.Err())
		calls = calls[count:]
	}
	return err
}

func (a *Agent) countRunnableTogether(calls []session.ToolCall) int {
	count := 0
	for count < min(len(calls), maxParallelTools) && a.isParallel(calls[count]) {
		count++
	}
	return max(count, 1)
}

func (a *Agent) isParallel(call session.ToolCall) bool {
	tool, found := a.tools[call.Name]
	return !found || tool.Parallel()
}

func (a *Agent) runTogether(ctx context.Context, calls []session.ToolCall) error {
	var group sync.WaitGroup
	failures := make([]error, len(calls))
	for index, call := range calls {
		warning := a.repeats.count(call)
		group.Go(func() { failures[index] = a.runTool(ctx, call, warning) })
	}
	group.Wait()
	return errors.Join(failures...)
}

func (a *Agent) runTool(ctx context.Context, call session.ToolCall, warning string) error {
	a.show(ToolStarted{call})
	text, err := a.use(ctx, call)
	a.show(ToolFinished{CallID: call.ID, Result: ToolText(text), Err: err})
	if err != nil && ctx.Err() != nil {
		return ctx.Err()
	}
	if err != nil {
		text = "Error: " + err.Error()
	}
	content := []session.Content{{Text: cmp.Or(text, "(no output)") + warning}}
	return a.options.Session.Append(session.ToolResult{CallID: call.ID, Content: content})
}

func (a *Agent) use(ctx context.Context, call session.ToolCall) (string, error) {
	tool, found := a.tools[call.Name]
	if !found {
		return "", fmt.Errorf("there is no tool named %q", call.Name)
	}
	return tool.Run(ctx, jsontext.Value(call.Arguments))
}
