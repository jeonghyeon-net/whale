package opencode

import (
	chat "github.com/jeonghyeon-net/whale/agent/protocol/openai_chat_completions"
	"github.com/jeonghyeon-net/whale/agent/session"
)

func chatContents(parts []session.Content) []chat.UserContent {
	var contents []chat.UserContent
	for _, part := range parts {
		contents = append(contents, chatContent(part))
	}
	return contents
}

func chatContent(part session.Content) chat.UserContent {
	file := part.File
	switch file.MediaType {
	case "":
		return chat.TextContent{Text: part.Text}
	case pdf:
		return chat.PDFContent{File: {Filename: "document.pdf", Data: file.Data}}
	case wav:
		return chat.AudioContent{InputAudio: {Data: file.Data, Format: chat.AudioFormatWAV}}
	case mp3:
		return chat.AudioContent{InputAudio: {Data: file.Data, Format: chat.AudioFormatMP3}}
	}
	return chat.ImageContent{ImageURL: {URL: {Format: chat.ImageFormat(file.MediaType), Data: file.Data}}}
}
