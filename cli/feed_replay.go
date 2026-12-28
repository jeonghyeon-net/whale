package main

import (
	"strings"

	"github.com/jeonghyeon-net/whale/agent/session"
)

func (f *feed) replay(messages []session.Message) {
	for _, message := range messages {
		f.replayMessage(message)
	}
}

func (f *feed) replayMessage(message session.Message) {
	switch message := message.(type) {
	case session.UserMessage:
		f.replayInput(textIn(message))
	case session.AssistantMessage:
		f.replayAnswer(message)
	}
}

func (f *feed) replayInput(text string) {
	if strings.HasPrefix(text, "<") {
		f.showNotice(text)
		return
	}
	f.showUser(text)
}

func (f *feed) replayAnswer(message session.AssistantMessage) {
	f.showDelta({Text: message.Text})
	f.finishAnswer()
	f.usedTokens = message.ContextTokens
	for _, call := range message.ToolCalls {
		f.printTool(call, "", nil)
	}
}
