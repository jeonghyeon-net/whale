package session

import (
	"slices"
	"strings"
)

func (c *conversation) userMessages(work *summaryWork, maxTokens int) []string {
	var texts []string
	if work.isMerge {
		texts = c.summarizedUserMessages()
	}
	for _, message := range messagesOf[UserMessage](c.entries[:work.split]) {
		texts = append(texts, message.writtenByUser()...)
	}
	return keepFirstAndNewest(texts, maxTokens)
}

func (c *conversation) summarizedUserMessages() []string {
	var texts []string
	for _, one := range c.summaries {
		texts = append(texts, one.summary.UserMessages...)
	}
	return texts
}

func (m UserMessage) writtenByUser() []string {
	if m.IsNotice {
		return nil
	}
	return {m.text()}
}

func (m UserMessage) text() string {
	var texts []string
	for _, part := range m.Content {
		texts = append(texts, part.Text)
	}
	return strings.Join(texts, "\n")
}

func keepFirstAndNewest(texts []string, maxTokens int) []string {
	if len(texts) == 0 {
		return nil
	}
	first := cutMiddle(texts[0], maxTokens/4)
	return append([]string{first}, keepNewest(texts[1:], maxTokens-textTokens(first), maxTokens/4)...)
}

func keepNewest(texts []string, maxTokens, maxTokensEach int) []string {
	first := len(texts)
	kept := slices.Clone(texts)
	for first > 0 && maxTokens > 0 {
		first--
		kept[first] = cutMiddle(kept[first], maxTokensEach)
		maxTokens -= textTokens(kept[first])
	}
	if maxTokens < 0 {
		first++
	}
	return kept[first:]
}
