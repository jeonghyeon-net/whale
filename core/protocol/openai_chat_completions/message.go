package openai_chat_completions

import "encoding/json/jsontext"

type Message struct {
	Role       string     `json:"role"`             // system, user, assistant, tool
	Content    any        `json:"content,omitzero"` // string 또는 []Part
	ToolCalls  []ToolCall `json:"tool_calls,omitempty"`
	ToolCallID string     `json:"tool_call_id,omitzero"`

	// Extra는 받은 그대로 돌려줘야 하는 추론 기록이다.
	Extra map[string]jsontext.Value `json:",embed"`
}

type Part struct {
	Type     string   `json:"type"` // text, image_url
	Text     string   `json:"text,omitzero"`
	ImageURL ImageURL `json:"image_url,omitzero"`
}

type ImageURL struct {
	URL string `json:"url"`
}
