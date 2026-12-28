package openai_chat_completions

import "slices"

type Chunk struct {
	Choices []Choice `json:"choices"`
	Usage   Usage    `json:"usage"`
}

type Choice struct {
	Delta        Delta        `json:"delta"`
	FinishReason FinishReason `json:"finish_reason"`
}

type FinishReason string

const (
	FinishReasonStop          FinishReason = "stop"
	FinishReasonLength        FinishReason = "length"
	FinishReasonToolCalls     FinishReason = "tool_calls"
	FinishReasonContentFilter FinishReason = "content_filter"
)

func (c Chunk) hasFinishReason() bool {
	return slices.ContainsFunc(c.Choices, func(choice Choice) bool { return choice.FinishReason != "" })
}
