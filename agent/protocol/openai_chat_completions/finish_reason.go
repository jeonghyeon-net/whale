package openai_chat_completions

import "strings"

type FinishReason string

const (
	FinishReasonStop          FinishReason = "stop"
	FinishReasonLength        FinishReason = "length"
	FinishReasonToolCalls     FinishReason = "tool_calls"
	FinishReasonContentFilter FinishReason = "content_filter"
)

func (r FinishReason) isInterruption() bool {
	return strings.Contains(string(r), "error")
}
