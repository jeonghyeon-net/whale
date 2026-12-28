package openai_responses

import "encoding/json/jsontext"

type JSONSchema = jsontext.Value

type Tool struct {
	Type        functionType `json:"type"`
	Name        string       `json:"name"`
	Description string       `json:"description"`
	Parameters  JSONSchema   `json:"parameters"`
	Strict      alwaysFalse  `json:"strict"`
}
