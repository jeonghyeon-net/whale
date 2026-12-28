package openai_chat_completions

type FinishReason string

const (
	FinishReasonStop          FinishReason = "stop"
	FinishReasonLength        FinishReason = "length"
	FinishReasonToolCalls     FinishReason = "tool_calls"
	FinishReasonContentFilter FinishReason = "content_filter"

	finishReasonError                      FinishReason = "error"
	finishReasonNetworkError               FinishReason = "network_error"
	finishReasonInsufficientSystemResource FinishReason = "insufficient_system_resource"
)

func (r FinishReason) isInterruption() bool {
	switch r {
	case finishReasonError, finishReasonNetworkError, finishReasonInsufficientSystemResource:
		return true
	}
	return false
}
