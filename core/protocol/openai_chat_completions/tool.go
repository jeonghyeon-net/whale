package openai_chat_completions

import "encoding/json/jsontext"

type JSONSchema = jsontext.Value

type Tool struct {
	Type     functionType `json:"type"`
	Function Function     `json:"function"`
}

type Function struct {
	Name        string     `json:"name"`
	Description string     `json:"description"`
	Parameters  JSONSchema `json:"parameters"`
}
