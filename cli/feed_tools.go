package main

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/jeonghyeon-net/whale/agent/loop"
	"github.com/jeonghyeon-net/whale/agent/session"
	"github.com/jeonghyeon-net/whale/agent/tool/todo_write"
)

type runningTool struct {
	call    session.ToolCall
	started time.Time
}

func (f *feed) finishTool(finished loop.ToolFinished) {
	index := slices.IndexFunc(f.tools, func(one runningTool) bool { return one.call.ID == finished.CallID })
	if index < 0 {
		return
	}
	tool := f.tools[index]
	f.tools = slices.Delete(f.tools, index, index+1)
	if tool.call.Name == "todo_write" && finished.Err == nil {
		f.todos, _ = todo_write.Parse([]byte(tool.call.Arguments))
		return
	}
	if tool.call.Name == "ask_user_question" && finished.Err == nil {
		return
	}
	f.printTool(tool.call, " "+elapsed(tool.started), finished.Err)
	if errors.Is(finished.Err, context.Canceled) {
		return
	}
	if finished.Err != nil {
		f.print(toolBlock, red.paint(indent(clean(finished.Err.Error()))))
		return
	}
	if preview := previewResult(tool.call, string(finished.Result)); preview != "" {
		f.print(toolBlock, dim.paint(indent(preview)))
	}
}

func (f *feed) printTool(call session.ToolCall, suffix string, err error) {
	mark := green
	if err != nil {
		mark = red
	}
	title := shorten(f.describe(call), columnsOfText()-len(call.Name)-len(suffix)-4)
	f.print(toolBlock, mark.paint("●")+" "+bold.paint(string(call.Name))+" "+title+dim.paint(suffix)+"\n"+changedLines(call))
}

func (f *feed) describe(call session.ToolCall) string {
	return strings.ReplaceAll(describeCall(call), f.directory+"/", "")
}
