package openai_responses

type Request struct {
	Model          string      `json:"model"`
	Instructions   string      `json:"instructions"`
	Input          []InputItem `json:"input"`
	Tools          []Tool      `json:"tools,omitempty"`
	Reasoning      Reasoning   `json:"reasoning,omitzero"`
	Include        []Include   `json:"include,omitempty"`
	PromptCacheKey string      `json:"prompt_cache_key,omitzero"`
	Store          alwaysFalse `json:"store"`
	Stream         alwaysTrue  `json:"stream"`
}

type Include string

const IncludeEncryptedReasoning Include = "reasoning.encrypted_content"
