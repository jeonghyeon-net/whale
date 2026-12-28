package openai_chat_completions

import "encoding/json/jsontext"

type Request struct {
	Model           string        `json:"model"`
	Messages        []Message     `json:"messages"`
	Tools           []Tool        `json:"tools,omitempty"`
	ReasoningEffort string        `json:"reasoning_effort,omitzero"`
	Stream          bool          `json:"stream"`
	StreamOptions   StreamOptions `json:"stream_options,omitzero"`

	// Extra는 프로바이더마다 다른 옵션이다.
	Extra map[string]jsontext.Value `json:",embed"`
}

type StreamOptions struct {
	IncludeUsage bool `json:"include_usage"`
}
