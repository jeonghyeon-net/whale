package opencode

import (
	"slices"
	"strings"

	"github.com/jeonghyeon-net/whale/agent/session"
)

const (
	pdf session.MediaType = "application/pdf"
	wav session.MediaType = "audio/wav"
	mp3 session.MediaType = "audio/mpeg"
)

var sendableMedia = []session.MediaType{"image/png", "image/jpeg", "image/gif", "image/webp", pdf, wav, mp3}

func (m catalogModel) readable(content []session.Content) []session.Content {
	var parts []session.Content
	for _, part := range content {
		parts = append(parts, m.readablePart(part)...)
	}
	if len(parts) == 0 {
		return {{Text: "[empty]"}}
	}
	return parts
}

func (m catalogModel) readablePart(part session.Content) []session.Content {
	var parts []session.Content
	if !isBlank(part.Text) {
		parts = append(parts, {Text: part.Text})
	}
	if m.canRead(part.File) {
		return append(parts, {File: part.File})
	}
	if part.File.MediaType != "" {
		parts = append(parts, {Text: "[" + string(part.File.MediaType) + " file left out: this model cannot read it]"})
	}
	return parts
}

func (m catalogModel) splitResult(content []session.Content) (text string, files []session.Content) {
	parts := m.readable(content)
	var lines []string
	for _, part := range parts {
		lines = append(lines, textInResult(part))
	}
	return strings.Join(lines, "\n"), slices.DeleteFunc(parts, isText)
}

func textInResult(part session.Content) string {
	if isText(part) {
		return part.Text
	}
	return "[" + string(part.File.MediaType) + " file attached in the next user message]"
}

func isText(part session.Content) bool {
	return part.File.MediaType == ""
}

func isBlank(text string) bool {
	return strings.TrimSpace(text) == ""
}

func isEmptyAnswer(message session.AssistantMessage) bool {
	return isBlank(message.Text) && len(message.ToolCalls) == 0
}
