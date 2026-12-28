package session

import "encoding/json/jsontext"

type Setup struct {
	System string           `json:"system"`
	Tools  []ToolDefinition `json:"tools"`
}

type ToolDefinition struct {
	Name        ToolName       `json:"name"`
	Description string         `json:"description"`
	Parameters  jsontext.Value `json:"parameters"`
}
