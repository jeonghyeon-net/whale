package openai_chat_completions

type UserContent interface{ isUserContent() }

func (TextContent) isUserContent()  {}
func (ImageContent) isUserContent() {}
func (PDFContent) isUserContent()   {}
func (AudioContent) isUserContent() {}
