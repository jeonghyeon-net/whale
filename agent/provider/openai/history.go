package openai

import (
	"encoding/json/v2"
	"slices"

	responses "github.com/jeonghyeon-net/whale/agent/protocol/openai_responses"
	"github.com/jeonghyeon-net/whale/agent/session"
)

type history struct {
	model  session.ModelID
	origin origin

	readsImages bool
}

type assistantText struct {
	Role    string       `json:"role"`
	Content []outputText `json:"content"`
}

type outputText struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

func (h *history) convert(messages []session.Message) []responses.InputItem {
	converted := make([][]responses.InputItem, len(messages))
	for index, message := range slices.Backward(messages) {
		converted[index] = h.convertMessage(message)
	}
	return slices.Concat(converted...)
}

func (h *history) convertMessage(message session.Message) []responses.InputItem {
	switch message := message.(type) {
	case session.UserMessage:
		return {responses.UserMessage{Content: h.convertContent(message.Content)}}
	case session.ToolResult:
		id := responses.CallID(acceptedName(string(message.CallID)))
		return {responses.FunctionCallOutput{CallID: id, Output: h.convertContent(message.Content)}}
	case session.AssistantMessage:
		return h.convertAnswer(message)
	}
	return nil
}

func (h *history) convertAnswer(message session.AssistantMessage) []responses.InputItem {
	data, isOurs := h.read(message)
	if isOurs && data.StartsFresh {
		h.origin = ""
	}
	if !isOurs || len(data.Items) == 0 {
		return rebuildAnswer(message)
	}
	var items []responses.InputItem
	for _, item := range data.Items {
		items = append(items, item)
	}
	return items
}

func rebuildAnswer(message session.AssistantMessage) []responses.InputItem {
	var items []responses.InputItem
	if message.Text != "" {
		items = append(items, rebuildText(message.Text))
	}
	for _, call := range message.ToolCalls {
		items = append(items, rebuildCall(call))
	}
	return items
}

func rebuildText(text string) responses.OutputItem {
	message := assistantText{Role: "assistant", Content: {{Type: "output_text", Text: text}}}
	fields, _ := json.Marshal(message, acceptSloppyJSON)
	return {Type: responses.OutputItemMessage, OtherFields: fields}
}

func rebuildCall(call session.ToolCall) responses.OutputItem {
	function := responses.FunctionCall{
		CallID:    responses.CallID(acceptedName(string(call.ID))),
		Name:      responses.ToolName(acceptedName(string(call.Name))),
		Arguments: responses.EncodedJSON(call.Arguments),
	}
	return {Type: responses.OutputItemFunctionCall, FunctionCall: function}
}
