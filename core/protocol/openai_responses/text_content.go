package openai_responses

type TextContent struct {
	Type inputTextType `json:"type"`
	Text string        `json:"text"`
}
