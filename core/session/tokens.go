package session

const (
	bytesPerToken = 3
	tokensPerFile = 1500
)

func textTokens(text string) int {
	return len(text)/bytesPerToken + 1
}

func messageTokens(message Message) int {
	switch message := message.(type) {
	case UserMessage:
		return contentTokens(message.Content)
	case ToolResult:
		return contentTokens(message.Content)
	case AssistantMessage:
		return assistantTokens(message)
	}
	return 0
}

func contentTokens(content []Content) int {
	tokens := 0
	for _, part := range content {
		tokens += textTokens(part.Text) + part.File.tokens()
	}
	return tokens
}

func (f File) tokens() int {
	if len(f.Data) == 0 {
		return 0
	}
	return tokensPerFile
}

func assistantTokens(message AssistantMessage) int {
	tokens := textTokens(message.Text) + textTokens(message.Reasoning)
	for _, call := range message.ToolCalls {
		tokens += textTokens(string(call.Name)) + textTokens(string(call.Arguments))
	}
	return tokens
}

func (s Setup) tokens() int {
	tokens := textTokens(s.System)
	for _, tool := range s.Tools {
		tokens += textTokens(tool.Description) + textTokens(string(tool.Parameters))
	}
	return tokens
}

func (c *conversation) forgetReport() {
	c.reportedTokens, c.reportedEntries = 0, 0
}

func (c *conversation) tokens() int {
	tokens := c.reportedTokens
	if tokens == 0 {
		tokens = c.setup.tokens() + c.summaryTokens()
	}
	return tokens + entryTokens(c.entries[c.reportedEntries:])
}

func (c *conversation) summaryTokens() int {
	tokens := 0
	for _, one := range c.summaries {
		tokens += textTokens(one.summary.render(""))
	}
	return tokens
}

func entryTokens(entries []entry) int {
	tokens := 0
	for _, one := range entries {
		tokens += one.tokens
	}
	return tokens
}
