package session

import "encoding/json/jsontext"

type Message interface {
	record() record
}

type UserMessage struct {
	Content  []Content `json:"content"`
	IsNotice bool      `json:"is_notice,omitzero"`
}

type AssistantMessage struct {
	Model         ModelID        `json:"model"`
	Text          string         `json:"text,omitzero"`
	Reasoning     string         `json:"reasoning,omitzero"`
	ToolCalls     []ToolCall     `json:"tool_calls,omitempty"`
	ProviderData  jsontext.Value `json:"provider_data,omitzero"`
	ContextTokens int            `json:"context_tokens,omitzero"`
}

type ToolResult struct {
	CallID  ToolCallID `json:"call_id"`
	Content []Content  `json:"content"`
}

type ToolCall struct {
	ID        ToolCallID  `json:"id"`
	Name      ToolName    `json:"name"`
	Arguments EncodedJSON `json:"arguments"`
}

type Content struct {
	Text string `json:"text,omitzero"`
	File File   `json:"file,omitzero"`
}

type File struct {
	MediaType MediaType `json:"media_type"`
	Data      []byte    `json:"data"`
}

type (
	ModelID     string
	ToolCallID  string
	ToolName    string
	EncodedJSON string
	MediaType   string
)

func (m UserMessage) record() record      { return {User: &m} }
func (m AssistantMessage) record() record { return {Assistant: &m} }
func (m ToolResult) record() record       { return {ToolResult: &m} }
