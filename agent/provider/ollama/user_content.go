package ollama

import (
	"net/http"
	"strings"

	protocol "github.com/jeonghyeon-net/whale/agent/protocol/openai_chat_completions"
	"github.com/jeonghyeon-net/whale/agent/session"
)

func (m *Model) userContent(parts []session.Content) []protocol.UserContent {
	var converted []protocol.UserContent
	for _, part := range parts {
		converted = append(converted, textContent(m.text(part))...)
		converted = append(converted, m.images(part.File)...)
	}
	return converted
}

func textContent(text string) []protocol.UserContent {
	if text == "" {
		return nil
	}
	return []protocol.UserContent{protocol.TextContent{Text: text}}
}

func (m *Model) text(part session.Content) string {
	if len(part.File.Data) == 0 || m.canSee(part.File) {
		return part.Text
	}
	note := "[" + string(part.File.MediaType) + " file left out: this model cannot read it]"
	return strings.TrimPrefix(part.Text+"\n"+note, "\n")
}

func (m *Model) images(file session.File) []protocol.UserContent {
	if !m.canSee(file) {
		return nil
	}
	return []protocol.UserContent{protocol.ImageContent{ImageURL: {URL: {Format: imageFormat(file), Data: file.Data}}}}
}

func (m *Model) canSee(file session.File) bool {
	switch imageFormat(file) {
	case protocol.ImageFormatPNG, protocol.ImageFormatJPEG, protocol.ImageFormatWebP:
		return m.seesImages
	}
	return false
}

func imageFormat(file session.File) protocol.ImageFormat {
	return protocol.ImageFormat(http.DetectContentType(file.Data))
}
