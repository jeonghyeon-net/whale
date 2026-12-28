package openai_responses

type InputContent interface{ isInputContent() }

func (TextContent) isInputContent()  {}
func (ImageContent) isInputContent() {}
func (FileContent) isInputContent()  {}
func (AudioContent) isInputContent() {}
