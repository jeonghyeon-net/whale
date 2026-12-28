package openai_responses

// Usage의 InputTokens에는 CachedTokens가 포함된다.
type Usage struct {
	InputTokens        int                `json:"input_tokens"`
	OutputTokens       int                `json:"output_tokens"`
	InputTokensDetails InputTokensDetails `json:"input_tokens_details"`
}

type InputTokensDetails struct {
	CachedTokens int `json:"cached_tokens"`
}
