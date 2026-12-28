package openai_responses

import "encoding/json/jsontext"

type ModelID string

type Request struct {
	Model             ModelID        `json:"model"`
	Instructions      string         `json:"instructions"`
	Input             []InputItem    `json:"input"`
	Tools             []Tool         `json:"tools,omitempty"`
	ToolChoice        ToolChoice     `json:"tool_choice,omitzero"`
	ParallelToolCalls *bool          `json:"parallel_tool_calls,omitzero"`
	Text              Text           `json:"text,omitzero"`
	Reasoning         Reasoning      `json:"reasoning,omitzero"`
	Include           []Include      `json:"include,omitempty"`
	MaxOutputTokens   int            `json:"max_output_tokens,omitzero"`
	Temperature       *float64       `json:"temperature,omitzero"`
	TopP              *float64       `json:"top_p,omitzero"`
	PromptCacheKey    string         `json:"prompt_cache_key,omitzero"`
	ServiceTier       ServiceTier    `json:"service_tier,omitzero"`
	Store             alwaysFalse    `json:"store"`
	Stream            alwaysTrue     `json:"stream"`
	OtherFields       jsontext.Value `json:",embed"`
}

type Include string

const IncludeEncryptedReasoning Include = "reasoning.encrypted_content"
