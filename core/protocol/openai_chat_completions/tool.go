package openai_chat_completions

import "encoding/json/jsontext"

type Tool struct {
	Type     string   `json:"type"` // function
	Function Function `json:"function"`
}

type Function struct {
	Name        string         `json:"name"`
	Description string         `json:"description,omitzero"`
	Parameters  jsontext.Value `json:"parameters,omitzero"` // JSON 스키마
}

type ToolCall struct {
	ID       string       `json:"id,omitzero"`
	Type     string       `json:"type,omitzero"` // function
	Function FunctionCall `json:"function"`

	// Extra는 받은 그대로 돌려줘야 하는 값이다. Gemini의 추론 서명이 여기에 온다.
	Extra map[string]jsontext.Value `json:",embed"`
}

type FunctionCall struct {
	Name      string `json:"name,omitzero"`
	Arguments string `json:"arguments"` // JSON 문자열
}
