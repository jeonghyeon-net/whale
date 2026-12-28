package openai_responses

type CallID string

type EncodedJSON string

type FunctionCall struct {
	CallID    CallID      `json:"call_id,omitzero"`
	Name      ToolName    `json:"name,omitzero"`
	Arguments EncodedJSON `json:"arguments,omitzero"`
}
