package openai_chat_completions

import (
	"cmp"
	"encoding/json/jsontext"
)

type Delta struct {
	Content          string          `json:"content"`
	Refusal          string          `json:"refusal"`
	ReasoningContent string          `json:"reasoning_content"`
	Reasoning        string          `json:"reasoning"`
	ToolCalls        []ToolCallDelta `json:"tool_calls"`
}

func (d Delta) ReasoningText() string {
	return cmp.Or(d.ReasoningContent, d.Reasoning)
}

type ToolCallDelta struct {
	Index        int               `json:"index"`
	ID           ToolCallID        `json:"id"`
	Function     FunctionCallDelta `json:"function"`
	ExtraContent jsontext.Value    `json:"extra_content"`
}

type FunctionCallDelta struct {
	Name              ToolName `json:"name"`
	ArgumentsFragment string   `json:"arguments"`
}
