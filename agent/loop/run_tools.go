package loop

import (
	"cmp"
	"context"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"sync"

	"github.com/jeonghyeon-net/whale/agent/hooks"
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
	text, files, err := a.use(ctx, call)
	a.show(ToolFinished{CallID: call.ID, Result: ToolText(text), Files: files, Err: err})
	if err != nil && ctx.Err() != nil {
		return ctx.Err()
	}
	if err != nil {
		text = "Error: " + err.Error()
	}
	content := append([]session.Content{{Text: cmp.Or(text, "(no output)") + warning}}, files...)
	return a.options.Session.Append(session.ToolResult{CallID: call.ID, Content: content})
}

func (a *Agent) use(ctx context.Context, call session.ToolCall) (text string, files []session.Content, err error) {
	tool, found := a.tools[call.Name]
	if !found {
		return "", nil, fmt.Errorf("there is no tool named %q", call.Name)
	}
	arguments := fitArguments(jsontext.Value(call.Arguments), tool.Parameters())
	if a.options.Hooks != nil {
		payload := hooks.Payload{Event: hooks.PreToolUse, Tool: string(call.Name), ID: string(call.ID), Input: arguments}
		if err := a.hook(ctx, payload); err != nil {
			return "", nil, err
		}
		if err := ctx.Err(); err != nil {
			return "", nil, err
		}
		text, files, err = a.invoke(ctx, tool, arguments)
		payload.Event = hooks.PostToolUse
		payload.Result = text
		if err != nil {
			payload.Event = hooks.PostToolUseFailure
			payload.Failure = err.Error()
		}
		a.observe(ctx, payload)
		return text, files, err
	}
	return a.invoke(ctx, tool, arguments)
}

func (a *Agent) invoke(ctx context.Context, tool Tool, arguments jsontext.Value) (text string, files []session.Content, err error) {
	withFiles, hasFiles := tool.(FileTool)
	if !hasFiles {
		text, err = tool.Run(ctx, arguments)
		return text, nil, err
	}
	text, attached, err := withFiles.RunWithFiles(ctx, arguments)
	if err != nil {
		return text, nil, err
	}
	for mediaType, data := range attached {
		files = append(files, {File: {MediaType: session.MediaType(mediaType), Data: data}})
	}
	if len(files) > 0 && !a.options.Model.ReadsImages() {
		return text + "\n[this model cannot read the image]", nil, nil
	}
	return text, files, nil
}
