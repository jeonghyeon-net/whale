package openai_responses

type Response struct {
	Status            string            `json:"status"` // completed, incomplete, failed
	Usage             Usage             `json:"usage"`
	Error             Error             `json:"error"`
	IncompleteDetails IncompleteDetails `json:"incomplete_details"`
}

type IncompleteDetails struct {
	Reason string `json:"reason"` // max_output_tokens, content_filter
}
