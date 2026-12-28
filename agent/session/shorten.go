package session

import (
	"fmt"
	"slices"
	"strings"
)

func (r ToolResult) shortened(maxTokens, minTokens int) ToolResult {
	maxTokens = max(maxTokens, minTokens)
	r.Content = slices.Clone(r.Content)
	for index, part := range r.Content {
		r.Content[index].Text = cutMiddle(part.Text, maxTokens)
		maxTokens = max(maxTokens-textTokens(part.Text), minTokens/len(r.Content))
	}
	return r
}

func cutMiddle(text string, maxTokens int) string {
	maxBytes := maxTokens * bytesPerToken
	if len(text) <= maxBytes {
		return text
	}
	head := strings.ToValidUTF8(text[:maxBytes/2], "")
	tail := strings.ToValidUTF8(text[len(text)-maxBytes/2:], "")
	return fmt.Sprintf("%s\n[%d bytes cut here]\n%s", head, len(text)-len(head)-len(tail), tail)
}
