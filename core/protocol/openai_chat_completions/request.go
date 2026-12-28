package openai_chat_completions

type Request struct {
	Model           string          `json:"model"`
	Messages        []Message       `json:"messages"`
	Tools           []Tool          `json:"tools,omitempty"`
	ReasoningEffort ReasoningEffort `json:"reasoning_effort,omitzero"`
	Stream          alwaysTrue      `json:"stream"`
	StreamOptions   StreamOptions   `json:"stream_options"`
}

type StreamOptions struct {
	IncludeUsage alwaysTrue `json:"include_usage"`
}
