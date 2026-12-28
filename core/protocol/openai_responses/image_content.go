package openai_responses

type ImageContent struct {
	Type     inputImageType `json:"type"`
	ImageURL DataURL        `json:"image_url"`
}
