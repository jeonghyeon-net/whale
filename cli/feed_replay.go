package main

import (
	"errors"
	"regexp"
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
		f.replayInput(textIn(message), message.IsNotice)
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

var noticeStart = regexp.MustCompile(`^(<(system-reminder|goal_round|earlier_conversation)>|The goal (stopped: |is paused because its next round )|Agent \S+ sent a message: )`)

func (f *feed) replayInput(text string, isNotice bool) {
	if isNotice || noticeStart.MatchString(text) || agentNotice.MatchString(text) || jobNotice.MatchString(text) {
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
