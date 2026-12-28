package openai_chat_completions

import "encoding/json/jsontext"

// Chunk는 스트리밍 조각이다. 마지막 조각은 Choices가 비고 Usage만 올 수 있다.
type Chunk struct {
	Choices []Choice `json:"choices"`
	Usage   Usage    `json:"usage"`
}

type Choice struct {
	Delta        Delta  `json:"delta"`
	FinishReason string `json:"finish_reason"` // stop, length, tool_calls, content_filter
}

type Delta struct {
	Content          string          `json:"content"`
	ReasoningContent string          `json:"reasoning_content"` // DeepSeek
	Reasoning        string          `json:"reasoning"`         // Ollama, OpenRouter
	ToolCalls        []ToolCallDelta `json:"tool_calls"`

	Extra map[string]jsontext.Value `json:",embed"`
}

// ToolCallDelta는 Index가 같은 것끼리 Arguments를 이어 붙인다.
type ToolCallDelta struct {
	Index int `json:"index"`
	ToolCall
}
