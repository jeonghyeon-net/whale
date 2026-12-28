package openai

import (
	"cmp"
	"strings"

	"github.com/jeonghyeon-net/whale/agent/session"
)

type modelLimits struct {
	ContextTokens int `json:"context_tokens,omitzero"`
	OutputTokens  int `json:"output_tokens,omitzero"`
}

const (
	defaultInputTokens  = 272_000
	defaultOutputTokens = 128_000
)

func (m planModel) limits() modelLimits {
	input := cmp.Or(m.ContextWindow, m.MaxContextWindow, defaultInputTokens)
	return {ContextTokens: input + defaultOutputTokens, OutputTokens: defaultOutputTokens}
}

func apiModelLimits(id session.ModelID) modelLimits {
	switch {
	case strings.HasPrefix(string(id), "gpt-4o"):
		return {ContextTokens: 128_000, OutputTokens: 16_384}
	case strings.HasPrefix(string(id), "gpt-4.1"):
		return {ContextTokens: 1_047_576, OutputTokens: 32_768}
	}
	return {ContextTokens: defaultInputTokens + defaultOutputTokens, OutputTokens: defaultOutputTokens}
}

func (l modelLimits) atMost(other modelLimits) modelLimits {
	return {
		ContextTokens: min(l.ContextTokens, other.ContextTokens),
		OutputTokens:  min(l.OutputTokens, other.OutputTokens),
	}
}

func (l modelLimits) or(other modelLimits) modelLimits {
	return {
		ContextTokens: cmp.Or(l.ContextTokens, other.ContextTokens),
		OutputTokens:  cmp.Or(l.OutputTokens, other.OutputTokens),
	}
}
