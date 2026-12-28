package openai_responses

import "encoding/json/jsontext"

type Request struct {
	Model          string    `json:"model"`
	Instructions   string    `json:"instructions,omitzero"`
	Input          []Item    `json:"input"`
	Tools          []Tool    `json:"tools,omitempty"`
	Reasoning      Reasoning `json:"reasoning,omitzero"`
	Include        []string  `json:"include,omitempty"` // reasoning.encrypted_content
	PromptCacheKey string    `json:"prompt_cache_key,omitzero"`
	Store          bool      `json:"store"` // 생략하면 서버에 저장되므로 항상 보낸다
	Stream         bool      `json:"stream"`

	// Extra는 프로바이더마다 다른 옵션이다.
	Extra map[string]jsontext.Value `json:",embed"`
}

type Reasoning struct {
	Effort  string `json:"effort,omitzero"`
	Summary string `json:"summary,omitzero"` // auto, concise, detailed
}
