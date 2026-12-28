package openai_responses

import "encoding/json/jsontext"

type JSONSchema = jsontext.Value

type ToolName string

type Tool struct {
	Type        functionType `json:"type"`
	Name        ToolName     `json:"name"`
	Description string       `json:"description"`
	Parameters  JSONSchema   `json:"parameters"`
	Strict      alwaysFalse  `json:"strict"`
}

type ToolChoice string

const (
	ToolChoiceAuto     ToolChoice = "auto"
	ToolChoiceNone     ToolChoice = "none"
	ToolChoiceRequired ToolChoice = "required"
)
