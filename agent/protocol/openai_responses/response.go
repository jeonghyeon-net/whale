package openai_responses

type Response struct {
	Status            ResponseStatus    `json:"status"`
	IncompleteDetails IncompleteDetails `json:"incomplete_details"`
	Usage             Usage             `json:"usage"`
}

type ResponseStatus string

const (
	ResponseCompleted  ResponseStatus = "completed"
	ResponseIncomplete ResponseStatus = "incomplete"
)

type IncompleteDetails struct {
	Reason IncompleteReason `json:"reason"`
}

type IncompleteReason string

const (
	IncompleteMaxOutputTokens IncompleteReason = "max_output_tokens"
	IncompleteContentFilter   IncompleteReason = "content_filter"
)

// CutShort reports whether the response represents a partial answer that
// must not have its unfinished tool calls or provider state executed.
func (r Response) CutShort() bool {
	if r.Status == ResponseIncomplete {
		return true
	}
	switch r.IncompleteDetails.Reason {
	case IncompleteMaxOutputTokens, IncompleteContentFilter:
		return true
	}
	return false
}

// IsContentFilter reports whether the response was stopped by a content
// filter.
func (r Response) IsContentFilter() bool {
	return r.IncompleteDetails.Reason == IncompleteContentFilter
}
