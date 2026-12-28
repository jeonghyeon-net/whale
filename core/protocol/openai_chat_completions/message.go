package openai_chat_completions

type Message interface{ isMessage() }

type SystemMessage struct {
	Role    systemRole `json:"role"`
	Content string     `json:"content"`
}

type UserMessage struct {
	Role    userRole      `json:"role"`
	Content []UserContent `json:"content"`
}

type AssistantMessage struct {
	Role             assistantRole `json:"role"`
	Content          string        `json:"content"`
	Refusal          string        `json:"refusal,omitzero"`
	ReasoningContent string        `json:"reasoning_content,omitzero"`
	Reasoning        string        `json:"reasoning,omitzero"`
	ToolCalls        []ToolCall    `json:"tool_calls,omitempty"`
}

type ToolMessage struct {
	Role       toolRole   `json:"role"`
	ToolCallID ToolCallID `json:"tool_call_id"`
	Content    string     `json:"content"`
}

func (SystemMessage) isMessage()    {}
func (UserMessage) isMessage()      {}
func (AssistantMessage) isMessage() {}
func (ToolMessage) isMessage()      {}
