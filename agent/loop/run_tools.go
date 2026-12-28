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
	for count < len(calls) && a.isParallel(calls[count]) {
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
	content, err := a.use(ctx, call)
	a.show(ToolFinished{CallID: call.ID, Result: ToolText(content.Text), Err: err})
	if err != nil && ctx.Err() != nil {
		return ctx.Err()
	}
	if err != nil {
		content = {Text: "Error: " + err.Error()}
	}
	content.Text = cmp.Or(content.Text, "(no output)") + warning
	return a.options.Session.Append(session.ToolResult{CallID: call.ID, Content: {content}})
}

func (a *Agent) use(ctx context.Context, call session.ToolCall) (session.Content, error) {
	tool, found := a.tools[call.Name]
	if !found {
		return {}, fmt.Errorf("there is no tool named %q", call.Name)
	}
	arguments := jsontext.Value(call.Arguments)
	if reader, readsFiles := tool.(FileTool); readsFiles {
		mediaType, data, err := reader.ReadFile(ctx, arguments)
		return {Text: "Read " + mediaType, File: {MediaType: session.MediaType(mediaType), Data: data}}, err
	}
	text, err := tool.Run(ctx, arguments)
	return {Text: text}, err
}
