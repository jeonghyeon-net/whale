package openai_chat_completions

import "encoding/json/jsontext"

type JSONSchema = jsontext.Value

type ToolName string

type Tool struct {
	Type     functionType `json:"type"`
	Function Function     `json:"function"`
}

type Function struct {
	Name        ToolName   `json:"name"`
	Description string     `json:"description"`
	Parameters  JSONSchema `json:"parameters,omitzero"`
}

type ToolChoice string

const (
	ToolChoiceAuto     ToolChoice = "auto"
	ToolChoiceNone     ToolChoice = "none"
	ToolChoiceRequired ToolChoice = "required"
)
