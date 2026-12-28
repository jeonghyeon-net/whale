package opencode

import (
	"encoding/json/jsontext"
	"encoding/json/v2"

	responses "github.com/jeonghyeon-net/whale/agent/protocol/openai_responses"
)

type (
	messageRole string
	textType    string
)

type textMessageFields struct {
	Role    messageRole       `json:"role"`
	Content []textMessagePart `json:"content"`
}

type textMessagePart struct {
	Type textType `json:"type"`
	Text string   `json:"text"`
}

func textMessage(role messageRole, kind textType, text string) responses.OutputItem {
	fields, _ := json.Marshal(textMessageFields{Role: role, Content: {{Type: kind, Text: text}}}, jsontext.AllowInvalidUTF8(true))
	return {Type: responses.OutputItemMessage, OtherFields: fields}
}
