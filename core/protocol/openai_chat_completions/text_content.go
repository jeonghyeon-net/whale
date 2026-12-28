package openai_chat_completions

type TextContent struct {
	Type textType `json:"type"`
	Text string   `json:"text"`
}
