package openai_chat_completions

type UserContent interface{ isUserContent() }

type TextContent struct {
	Type textType `json:"type"`
	Text string   `json:"text"`
}

type ImageContent struct {
	Type     imageURLType `json:"type"`
	ImageURL ImageURL     `json:"image_url"`
}

type ImageURL struct {
	URL string `json:"url"`
}

func (TextContent) isUserContent()  {}
func (ImageContent) isUserContent() {}
