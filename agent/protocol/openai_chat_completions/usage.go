package openai_chat_completions

import "cmp"

type Usage struct {
	PromptTokens            int                     `json:"prompt_tokens"`
	CompletionTokens        int                     `json:"completion_tokens"`
	PromptTokensDetails     PromptTokensDetails     `json:"prompt_tokens_details"`
	CompletionTokensDetails CompletionTokensDetails `json:"completion_tokens_details"`
	PromptCacheHitTokens    int                     `json:"prompt_cache_hit_tokens"`
	TopLevelCachedTokens    int                     `json:"cached_tokens"`
}

func (u Usage) CachedTokens() int {
	return cmp.Or(u.PromptTokensDetails.CachedTokens, u.PromptCacheHitTokens, u.TopLevelCachedTokens)
}

type PromptTokensDetails struct {
	CachedTokens     int `json:"cached_tokens"`
	CacheWriteTokens int `json:"cache_write_tokens"`
}

type CompletionTokensDetails struct {
	ReasoningTokens int `json:"reasoning_tokens"`
}
