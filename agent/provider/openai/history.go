package openai

import (
	"cmp"
	"encoding/json/v2"
	"slices"

	"github.com/jeonghyeon-net/whale/agent/protocol/openai_responses"
	"github.com/jeonghyeon-net/whale/agent/session"
)

type history struct {
	model  session.ModelID
	origin origin
}

type assistantText struct {
	Role    string       `json:"role"`
	Content []outputText `json:"content"`
}

type outputText struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

func (h *history) convert(messages []session.Message) []openai_responses.InputItem {
	converted := make([][]openai_responses.InputItem, len(messages))
	for index, message := range slices.Backward(messages) {
		converted[index] = h.convertMessage(message)
	}
	return slices.Concat(converted...)
}

func (h *history) convertMessage(message session.Message) []openai_responses.InputItem {
	switch message := message.(type) {
	case session.UserMessage:
		return {openai_responses.UserMessage{Content: convertContent(message.Content)}}
	case session.ToolResult:
		id := openai_responses.CallID(acceptedName(string(message.CallID)))
		return {openai_responses.FunctionCallOutput{CallID: id, Output: convertContent(message.Content)}}
	case session.AssistantMessage:
		return h.convertAnswer(message)
	}
	return nil
}

func (h *history) convertAnswer(message session.AssistantMessage) []openai_responses.InputItem {
	data, isOurs := h.read(message)
	if !isOurs {
		return rebuildAnswer(message)
	}
	if data.StartsFresh {
		h.origin = ""
	}
	var items []openai_responses.InputItem
	for _, item := range data.Items {
		items = append(items, item)
	}
	return items
}

func rebuildAnswer(message session.AssistantMessage) []openai_responses.InputItem {
	var items []openai_responses.InputItem
	if message.Text != "" {
		items = append(items, rebuildText(message.Text))
	}
	for _, call := range message.ToolCalls {
		items = append(items, rebuildCall(call))
	}
	return items
}

func rebuildText(text string) openai_responses.OutputItem {
	message := assistantText{Role: "assistant", Content: {{Type: "output_text", Text: text}}}
	fields, _ := json.Marshal(message, acceptSloppyJSON)
	return {Type: openai_responses.OutputItemMessage, OtherFields: fields}
}

func rebuildCall(call session.ToolCall) openai_responses.OutputItem {
	function := openai_responses.FunctionCall{
		CallID:    openai_responses.CallID(acceptedName(string(call.ID))),
		Name:      openai_responses.ToolName(acceptedName(string(call.Name))),
		Arguments: openai_responses.EncodedJSON(cmp.Or(call.Arguments, "{}")),
	}
	return {Type: openai_responses.OutputItemFunctionCall, FunctionCall: function}
}
