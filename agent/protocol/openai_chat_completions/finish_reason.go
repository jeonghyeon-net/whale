package openai_chat_completions

import "strings"

type FinishReason string

const (
	FinishReasonStop          FinishReason = "stop"
	FinishReasonLength        FinishReason = "length"
	FinishReasonToolCalls     FinishReason = "tool_calls"
	FinishReasonContentFilter FinishReason = "content_filter"
)

// CutsShort reports whether an answer ending with this reason is only a
// partial answer and must not be executed as if it were complete.
func (r FinishReason) CutsShort() bool {
	return r == FinishReasonLength || r == FinishReasonContentFilter
}

func (r FinishReason) isInterruption() bool {
	return strings.Contains(string(r), "error")
}
