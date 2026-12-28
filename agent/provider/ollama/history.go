package ollama

import (
	"slices"
	"strings"

	chat "github.com/jeonghyeon-net/whale/agent/protocol/openai_chat_completions"
	"github.com/jeonghyeon-net/whale/agent/session"
)

type history struct {
	model    *Model
	messages []chat.Message
	files    []chat.UserContent
}

func (m *Model) convertHistory(context session.Context) []chat.Message {
	history := &history{model: m}
	if context.Setup.System != "" {
		history.messages = append(history.messages, chat.SystemMessage{Content: context.Setup.System})
	}
	for _, message := range context.Messages {
		history.add(message)
	}
	history.addWaitingFiles()
	return history.messages
}

func (h *history) add(message session.Message) {
	switch message := message.(type) {
	case session.ToolResult:
		h.addResult(message)
	case session.UserMessage:
		h.addWaitingFiles()
		h.messages = append(h.messages, chat.UserMessage{Content: h.model.convertContent(message.Content)})
	case session.AssistantMessage:
		h.addWaitingFiles()
		h.addAssistant(message)
	}
}

func (h *history) addResult(result session.ToolResult) {
	var texts []string
	for _, part := range result.Content {
		texts = append(texts, h.model.text(part))
		h.files = append(h.files, h.model.images(part.File)...)
	}
	h.messages = append(h.messages, chat.ToolMessage{ToolCallID: chat.ToolCallID(result.CallID), Content: strings.Join(slices.DeleteFunc(texts, isEmpty), "\n")})
}

func isEmpty(text string) bool { return text == "" }

func (h *history) addWaitingFiles() {
	if len(h.files) == 0 {
		return
	}
	introduction := chat.TextContent{Text: "[files returned by the tool calls above]"}
	h.messages = append(h.messages, chat.UserMessage{Content: append([]chat.UserContent{introduction}, h.files...)})
	h.files = nil
}

func (h *history) addAssistant(message session.AssistantMessage) {
	added := chat.AssistantMessage{Content: message.Text}
	if message.Model == h.model.choice.ID {
		added.Reasoning = message.Reasoning
	}
	for _, call := range message.ToolCalls {
		function := chat.FunctionCall{Name: chat.ToolName(call.Name), Arguments: chat.EncodedJSON(call.Arguments)}
		added.ToolCalls = append(added.ToolCalls, {ID: chat.ToolCallID(call.ID), Function: function})
	}
	h.messages = append(h.messages, added)
}
