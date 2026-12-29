package session

func (c *conversation) unreadStart() int {
	last := c.lastAssistant()
	next := last + 1
	if next < len(c.entries) && isToolResult(c.entries[next].message) {
		return last
	}
	return next
}

func (c *conversation) unreadTokens() int {
	return entryTokens(c.entries[c.lastAssistant()+1:])
}

func (c *conversation) unreadUserTokens() int {
	tokens := 0
	for _, message := range messagesOf[UserMessage](c.entries[c.lastAssistant()+1:]) {
		tokens += messageTokens(message)
	}
	return tokens
}

func (c *conversation) splitForSummary(recentTokens int) int {
	latest := c.unreadStart()
	split := latest
	recentTokens -= entryTokens(c.entries[latest:])
	for split > 1 && recentTokens >= c.entries[split-1].tokens {
		split--
		recentTokens -= c.entries[split].tokens
	}
	for split < latest && !c.canSplitAt(split) {
		split++
	}
	return split
}

func (c *conversation) canSplitAt(index int) bool {
	before, after := c.entries[index-1].end, c.entries[index].end
	return !isToolResult(c.entries[index].message) && (before.File != after.File || before.Offset < after.Offset)
}
