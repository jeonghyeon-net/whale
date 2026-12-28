package openai_responses

type InputContent interface{ isInputContent() }

type TextContent struct {
	Type inputTextType `json:"type"`
	Text string        `json:"text"`
}

type ImageContent struct {
	Type     inputImageType `json:"type"`
	ImageURL string         `json:"image_url"`
}

func (TextContent) isInputContent()  {}
func (ImageContent) isInputContent() {}
