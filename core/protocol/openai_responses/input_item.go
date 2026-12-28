package openai_responses

type InputItem interface{ isInputItem() }

type UserMessage struct {
	Role    userRole       `json:"role"`
	Content []InputContent `json:"content"`
}

type FunctionCallOutput struct {
	Type   functionCallOutputType `json:"type"`
	CallID string                 `json:"call_id"`
	Output []InputContent         `json:"output"`
}

func (UserMessage) isInputItem()        {}
func (FunctionCallOutput) isInputItem() {}
func (OutputItem) isInputItem()         {}
