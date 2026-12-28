package session

import (
	"fmt"
	"strings"
)

const (
	excerptIntroduction = "[No model summary was available. These are excerpts of what the assistant said and did, newest last.]"
	excerptTokens       = 300
)

func (c *conversation) excerpt(split int, isMerge bool, maxTokens int) string {
	var lines []string
	if isMerge {
		lines = c.summaryTexts(maxTokens / 2)
	}
	for _, message := range messagesOf[AssistantMessage](c.entries[:split]) {
		lines = append(lines, message.excerpt())
	}
	return excerptIntroduction + "\n" + strings.Join(keepNewest(lines, maxTokens, maxTokens/2), "\n")
}

func messagesOf[Kind Message](entries []entry) []Kind {
	var found []Kind
	for _, one := range entries {
		found = appendIfKind(found, one.message)
	}
	return found
}

func appendIfKind[Kind Message](found []Kind, message Message) []Kind {
	if matching, isKind := message.(Kind); isKind {
		return append(found, matching)
	}
	return found
}

func (c *conversation) summaryTexts(maxTokens int) []string {
	var texts []string
	for _, one := range c.summaries {
		texts = append(texts, cutMiddle(one.summary.Text, maxTokens/len(c.summaries)))
	}
	return texts
}

func (m AssistantMessage) excerpt() string {
	lines := []string{cutMiddle(m.Text, excerptTokens)}
	for _, call := range m.ToolCalls {
		lines = append(lines, fmt.Sprintf("[called %s %s]", call.Name, cutMiddle(string(call.Arguments), excerptTokens)))
	}
	return strings.Join(lines, "\n")
}
