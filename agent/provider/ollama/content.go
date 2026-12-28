package ollama

import (
	"net/http"
	"strings"

	chat "github.com/jeonghyeon-net/whale/agent/protocol/openai_chat_completions"
	"github.com/jeonghyeon-net/whale/agent/session"
)

func (m *Model) convertContent(parts []session.Content) []chat.UserContent {
	var converted []chat.UserContent
	for _, part := range parts {
		converted = append(converted, textContent(m.text(part))...)
		converted = append(converted, m.images(part.File)...)
	}
	return converted
}

func textContent(text string) []chat.UserContent {
	if text == "" {
		return nil
	}
	return []chat.UserContent{chat.TextContent{Text: text}}
}

func (m *Model) text(part session.Content) string {
	if len(part.File.Data) == 0 || m.canSee(part.File) {
		return part.Text
	}
	note := "[" + string(part.File.MediaType) + " file left out: this model cannot read it]"
	return strings.TrimPrefix(part.Text+"\n"+note, "\n")
}

func (m *Model) images(file session.File) []chat.UserContent {
	if !m.canSee(file) {
		return nil
	}
	return []chat.UserContent{chat.ImageContent{ImageURL: {URL: {Format: imageFormat(file), Data: file.Data}}}}
}

func (m *Model) canSee(file session.File) bool {
	switch imageFormat(file) {
	case chat.ImageFormatPNG, chat.ImageFormatJPEG, chat.ImageFormatWebP:
		return m.seesImages
	}
	return false
}

func imageFormat(file session.File) chat.ImageFormat {
	return chat.ImageFormat(http.DetectContentType(file.Data))
}
