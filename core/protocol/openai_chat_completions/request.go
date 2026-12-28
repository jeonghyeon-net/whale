package openai_chat_completions

import "encoding/json/jsontext"

type ModelID string

type Request struct {
	Model               ModelID         `json:"model"`
	Messages            []Message       `json:"messages"`
	Tools               []Tool          `json:"tools,omitempty"`
	ToolChoice          ToolChoice      `json:"tool_choice,omitzero"`
	ParallelToolCalls   *bool           `json:"parallel_tool_calls,omitzero"`
	ResponseFormat      ResponseFormat  `json:"response_format,omitzero"`
	ReasoningEffort     ReasoningEffort `json:"reasoning_effort,omitzero"`
	MaxTokens           int             `json:"max_tokens,omitzero"`
	MaxCompletionTokens int             `json:"max_completion_tokens,omitzero"`
	Temperature         *float64        `json:"temperature,omitzero"`
	TopP                *float64        `json:"top_p,omitzero"`
	PromptCacheKey      string          `json:"prompt_cache_key,omitzero"`
	ServiceTier         ServiceTier     `json:"service_tier,omitzero"`
	Stream              alwaysTrue      `json:"stream"`
	StreamOptions       StreamOptions   `json:"stream_options"`
	OtherFields         jsontext.Value  `json:",embed"`
}

type StreamOptions struct {
	IncludeUsage alwaysTrue `json:"include_usage"`
}
