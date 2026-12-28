package opencode

import (
	responses "github.com/jeonghyeon-net/whale/agent/protocol/openai_responses"
	"github.com/jeonghyeon-net/whale/agent/session"
)

type responsesHistory struct {
	model  catalogModel
	origin origin
	ids    callIDs
	input  []responses.InputItem
	files  []responses.InputContent
}

func responsesInput(context session.Context, model catalogModel, origin origin) []responses.InputItem {
	history := &responsesHistory{model: model, origin: origin, ids: callIDs{}}
	if context.Setup.System != "" {
		history.input = append(history.input, textMessage("developer", "input_text", context.Setup.System))
	}
	for _, message := range context.Messages {
		history.add(message)
	}
	history.addWaitingFiles()
	return history.input
}

func (h *responsesHistory) add(message session.Message) {
	switch message := message.(type) {
	case session.ToolResult:
		h.addResult(message)
	case session.UserMessage:
		h.addWaitingFiles()
		h.input = append(h.input, responses.UserMessage{Content: responsesContents(h.model.readable(message.Content))})
	case session.AssistantMessage:
		h.addWaitingFiles()
		h.addAssistant(message)
	}
}

func (h *responsesHistory) addResult(result session.ToolResult) {
	text, files := h.model.splitResult(result.Content)
	id := responses.CallID(h.ids.forResult(result.CallID))
	h.input = append(h.input, responses.FunctionCallOutput{CallID: id, Output: {responses.TextContent{Text: text}}})
	h.files = append(h.files, responsesContents(files)...)
}

func (h *responsesHistory) addWaitingFiles() {
	if len(h.files) > 0 {
		h.input = append(h.input, responses.UserMessage{Content: h.files})
		h.files = nil
	}
}

func (h *responsesHistory) addAssistant(message session.AssistantMessage) {
	if isEmptyAnswer(message) {
		return
	}
	data, isOwn := readProviderData(message, h.model.ID)
	items := data.OutputItems
	if data.Origin != h.origin || len(items) == 0 {
		items = rebuiltItems(message)
	}
	for _, item := range items {
		h.input = append(h.input, h.withCallID(item, isOwn))
	}
}

func (h *responsesHistory) withCallID(item responses.OutputItem, isOwn bool) responses.OutputItem {
	if item.Type == responses.OutputItemFunctionCall {
		item.CallID = responses.CallID(h.ids.forCall(session.ToolCallID(item.CallID), isOwn))
	}
	return item
}

func rebuiltItems(message session.AssistantMessage) []responses.OutputItem {
	var items []responses.OutputItem
	if !isBlank(message.Text) {
		items = append(items, textMessage("assistant", "output_text", message.Text))
	}
	for _, call := range message.ToolCalls {
		items = append(items, {Type: responses.OutputItemFunctionCall, FunctionCall: rebuiltCall(call)})
	}
	return items
}

func rebuiltCall(call session.ToolCall) responses.FunctionCall {
	return {
		CallID:    responses.CallID(call.ID),
		Name:      responses.ToolName(call.Name),
		Arguments: responses.EncodedJSON(validArguments(call.Arguments)),
	}
}
