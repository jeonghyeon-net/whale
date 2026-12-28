package opencode

import (
	chat "github.com/jeonghyeon-net/whale/agent/protocol/openai_chat_completions"
	"github.com/jeonghyeon-net/whale/agent/session"
)

type chatHistory struct {
	model    catalogModel
	ids      callIDs
	messages []chat.Message
	files    []chat.UserContent
}

func chatMessages(context session.Context, model catalogModel) []chat.Message {
	history := &chatHistory{model: model, ids: callIDs{}}
	if context.Setup.System != "" {
		history.messages = append(history.messages, chat.SystemMessage{Content: context.Setup.System})
	}
	for _, message := range context.Messages {
		history.add(message)
	}
	history.addWaitingFiles()
	return history.messages
}

func (h *chatHistory) add(message session.Message) {
	switch message := message.(type) {
	case session.ToolResult:
		h.addResult(message)
	case session.UserMessage:
		h.addWaitingFiles()
		h.messages = append(h.messages, chat.UserMessage{Content: chatContents(h.model.readable(message.Content))})
	case session.AssistantMessage:
		h.addWaitingFiles()
		h.addAssistant(message)
	}
}

func (h *chatHistory) addResult(result session.ToolResult) {
	text, files := h.model.splitResult(result.Content)
	id := chat.ToolCallID(h.ids.forResult(result.CallID))
	h.messages = append(h.messages, chat.ToolMessage{ToolCallID: id, Content: text})
	h.files = append(h.files, chatContents(files)...)
}

func (h *chatHistory) addWaitingFiles() {
	if len(h.files) > 0 {
		h.messages = append(h.messages, chat.UserMessage{Content: h.files})
		h.files = nil
	}
}

func (h *chatHistory) addAssistant(message session.AssistantMessage) {
	if isEmptyAnswer(message) {
		return
	}
	data, isOwn := readProviderData(message, h.model.ID)
	if !isOwn {
		message.Reasoning = ""
	}
	added := chat.AssistantMessage{Content: message.Text}
	switch h.model.reasoningField() {
	case reasoningFieldContent:
		added.ReasoningContent = &message.Reasoning
	case reasoningFieldPlain:
		added.Reasoning = message.Reasoning
	}
	for _, call := range message.ToolCalls {
		added.ToolCalls = append(added.ToolCalls, h.call(call, data, isOwn))
	}
	h.messages = append(h.messages, added)
}

func (h *chatHistory) call(call session.ToolCall, data providerData, isOwn bool) chat.ToolCall {
	return {
		ID:           chat.ToolCallID(h.ids.forCall(call.ID, isOwn)),
		Function:     {Name: chat.ToolName(call.Name), Arguments: chat.EncodedJSON(validArguments(call.Arguments))},
		ExtraContent: data.ExtraContent[call.ID],
	}
}
