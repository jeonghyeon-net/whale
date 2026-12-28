package main

import (
	"errors"
	"strings"

	"github.com/jeonghyeon-net/whale/agent/session"
	"github.com/jeonghyeon-net/whale/agent/tool/todo_write"
)

func (f *feed) replay(messages []session.Message) {
	f.isReplaying = true
	defer func() { f.isReplaying = false }()
	results := resultsIn(messages)
	for _, message := range messages {
		f.replayMessage(message, results)
	}
}

func (f *feed) replayMessage(message session.Message, results map[session.ToolCallID]string) {
	switch message := message.(type) {
	case session.UserMessage:
		f.replayInput(textIn(message))
	case session.AssistantMessage:
		f.replayAnswer(message, results)
	}
}

func resultsIn(messages []session.Message) map[session.ToolCallID]string {
	results := map[session.ToolCallID]string{}
	for _, message := range messages {
		result, _ := message.(session.ToolResult)
		results[result.CallID] = textIn({Content: result.Content})
	}
	return results
}

func (f *feed) replayInput(text string) {
	if strings.HasPrefix(text, "<") {
		f.showNotice(text)
		return
	}
	f.showUser(text)
}

func (f *feed) replayAnswer(message session.AssistantMessage, results map[session.ToolCallID]string) {
	f.showDelta({Text: message.Text})
	f.finishAnswer()
	f.tokens.context = message.ContextTokens
	for _, call := range message.ToolCalls {
		f.replayTool(call, results[call.ID])
	}
}

func (f *feed) replayTool(call session.ToolCall, result string) {
	if call.Name == "todo_write" {
		f.todos, _ = todo_write.Parse([]byte(call.Arguments))
		return
	}
	if problem, hasFailed := strings.CutPrefix(result, "Error: "); hasFailed {
		f.addTool(call, "", 0, errors.New(problem))
		return
	}
	f.addTool(call, result, 0, nil)
}
