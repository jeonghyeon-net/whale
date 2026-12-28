package session

import "slices"

const interruptedText = "[interrupted: no result was recorded; the tool may or may not have finished]"

type conversation struct {
	setup           Setup
	setupAt         position
	summaries       []placedSummary
	entries         []entry
	unanswered      []ToolCallID
	reportedTokens  int
	reportedEntries int
	lastRecordAt    position
}

type entry struct {
	message Message
	start   position
	end     position
	tokens  int
}

type placedSummary struct {
	summary summary
	at      position
}

func (c *conversation) configure(setup Setup, at position) {
	c.setup, c.setupAt = setup, at
	c.forgetReport()
}

func (c *conversation) addRecord(read record, start, end position) {
	c.lastRecordAt = start
	if read.Setup != nil {
		c.configure(*read.Setup, start)
	}
	if read.Summary != nil {
		c.forgetReport()
	}
	if message := read.message(); message != nil {
		c.add(message, start, end)
	}
}

func (c *conversation) add(message Message, start, end position) {
	added := entry{message: message, start: start, end: end, tokens: messageTokens(message)}
	switch message := message.(type) {
	case UserMessage:
		c.entries = append(c.entries, added)
	case AssistantMessage:
		c.interruptUnanswered()
		c.entries = append(c.entries, added)
		c.expectResults(message)
	case ToolResult:
		c.addResult(message.CallID, added)
	}
}

func (c *conversation) expectResults(message AssistantMessage) {
	for _, call := range message.ToolCalls {
		c.unanswered = append(c.unanswered, call.ID)
	}
	if message.ContextTokens > 0 {
		c.reportedTokens, c.reportedEntries = message.ContextTokens, len(c.entries)
	}
}

func (c *conversation) addResult(id ToolCallID, result entry) {
	index := slices.Index(c.unanswered, id)
	if index < 0 {
		return
	}
	c.unanswered = slices.Delete(c.unanswered, index, index+1)
	c.entries = slices.Insert(c.entries, c.afterLastResult(), result)
}

func (c *conversation) afterLastResult() int {
	index := c.lastAssistant() + 1
	for index < len(c.entries) && isToolResult(c.entries[index].message) {
		index++
	}
	return index
}

func (c *conversation) interruptUnanswered() {
	for _, id := range slices.Clone(c.unanswered) {
		result, before := interruptedResult(id), c.entries[c.afterLastResult()-1]
		c.addResult(id, entry{message: result, start: before.end, end: before.end, tokens: messageTokens(result)})
	}
}

func interruptedResult(id ToolCallID) ToolResult {
	return {CallID: id, Content: {{Text: interruptedText}}}
}

func (c *conversation) lastAssistant() int {
	index := len(c.entries) - 1
	for index >= 0 && !isAssistant(c.entries[index].message) {
		index--
	}
	return index
}

func isAssistant(message Message) bool {
	_, isAssistant := message.(AssistantMessage)
	return isAssistant
}

func isToolResult(message Message) bool {
	_, isResult := message.(ToolResult)
	return isResult
}
