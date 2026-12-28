package opencode

import (
	responses "github.com/jeonghyeon-net/whale/agent/protocol/openai_responses"
	"github.com/jeonghyeon-net/whale/agent/session"
)

func responsesContents(parts []session.Content) []responses.InputContent {
	var contents []responses.InputContent
	for _, part := range parts {
		contents = append(contents, responsesContent(part))
	}
	return contents
}

func responsesContent(part session.Content) responses.InputContent {
	file := part.File
	switch file.MediaType {
	case "":
		return responses.TextContent{Text: part.Text}
	case pdf:
		return responses.FileContent{Filename: "document.pdf", FileData: {MediaType: responses.MediaType(pdf), Data: file.Data}}
	case wav, mp3:
		return responses.AudioContent{AudioURL: {Format: responses.AudioFormat(file.MediaType), Data: file.Data}}
	}
	return responses.ImageContent{ImageURL: {Format: responses.ImageFormat(file.MediaType), Data: file.Data}}
}
