package openai_chat_completions

type ImageContent struct {
	Type     imageURLType `json:"type"`
	ImageURL ImageURL     `json:"image_url"`
}

type ImageURL struct {
	URL DataURL `json:"url"`
}
