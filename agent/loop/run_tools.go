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
	if len(calls) == 1 {
		return a.runTool(ctx, calls[0], a.repeats.count(calls[0]))
	}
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
	tool, payload, result, err := a.prepareTool(ctx, call)
	if result.UpdatedInput != nil {
		call.Arguments = session.EncodedJSON(result.UpdatedInput)
		warning += "\n[PreToolUse hook updated tool input]"
	}
	a.show(ToolStarted{call})
	var text string
	var files []session.Content
	if err == nil {
		text, files, err = a.invoke(ctx, tool, payload.Input)
		if result.AdditionalContext != "" {
			warning += "\n[PreToolUse hook]\n" + result.AdditionalContext
		}
		if a.options.Hooks != nil {
			payload.Event = hooks.PostToolUse
			payload.Result = text
			if err != nil {
				payload.Event = hooks.PostToolUseFailure
				payload.Failure = err.Error()
			}
			if extra := a.Observe(ctx, payload); extra != "" {
				warning += "\n[" + string(payload.Event) + " hook]\n" + extra
			}
		}
	}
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

func (a *Agent) prepareTool(ctx context.Context, call session.ToolCall) (Tool, hooks.Payload, hooks.Result, error) {
	tool, found := a.tools[call.Name]
	if !found {
		return nil, hooks.Payload{}, hooks.Result{}, fmt.Errorf("there is no tool named %q", call.Name)
	}
	arguments := fitArguments(jsontext.Value(call.Arguments), tool.Parameters())
	payload := hooks.Payload{Event: hooks.PreToolUse, Tool: string(call.Name), ID: string(call.ID), Input: arguments}
	r, err := a.options.Hooks.Current()
	if err != nil {
		return nil, payload, hooks.Result{}, err
	}
	result, err := a.apply(ctx, r, payload)
	if result.UpdatedInput != nil {
		payload.Input = result.UpdatedInput
	}
	return tool, payload, result, cmp.Or(err, ctx.Err())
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
