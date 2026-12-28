package openai_chat_completions

import "encoding/json/jsontext"

type EncodedJSON string

type ToolCall struct {
	ID           string         `json:"id"`
	Type         functionType   `json:"type"`
	Function     FunctionCall   `json:"function"`
	ExtraContent jsontext.Value `json:"extra_content,omitzero"`
}

type FunctionCall struct {
	Name      string      `json:"name"`
	Arguments EncodedJSON `json:"arguments"`
}
