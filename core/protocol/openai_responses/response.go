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
