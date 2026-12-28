package openai

import (
	"fmt"

	"github.com/jeonghyeon-net/whale/agent/protocol/openai_responses"
	"github.com/jeonghyeon-net/whale/agent/session"
)

const pdf session.MediaType = "application/pdf"

func convertContent(parts []session.Content) []openai_responses.InputContent {
	var converted []openai_responses.InputContent
	for _, part := range parts {
		converted = append(converted, convertPart(part)...)
	}
	if len(converted) == 0 {
		return {openai_responses.TextContent{Text: "(empty)"}}
	}
	return converted
}

func convertPart(part session.Content) []openai_responses.InputContent {
	var converted []openai_responses.InputContent
	if part.Text != "" {
		converted = append(converted, openai_responses.TextContent{Text: part.Text})
	}
	if part.File.MediaType != "" {
		converted = append(converted, convertFile(part.File))
	}
	return converted
}

func convertFile(file session.File) openai_responses.InputContent {
	image := openai_responses.Image{Format: openai_responses.ImageFormat(file.MediaType), Data: file.Data}
	switch {
	case len(file.Data) == 0:
		return openai_responses.TextContent{Text: fmt.Sprintf("(an empty %s file)", file.MediaType)}
	case file.MediaType == pdf:
		data := openai_responses.File{MediaType: openai_responses.MediaType(pdf), Data: file.Data}
		return openai_responses.FileContent{Filename: "document.pdf", FileData: data}
	case isSupported(image.Format):
		return openai_responses.ImageContent{ImageURL: image}
	}
	return openai_responses.TextContent{Text: fmt.Sprintf("(a %s file that this model cannot read)", file.MediaType)}
}

func isSupported(format openai_responses.ImageFormat) bool {
	switch format {
	case openai_responses.ImageFormatPNG,
		openai_responses.ImageFormatJPEG,
		openai_responses.ImageFormatGIF,
		openai_responses.ImageFormatWebP:
		return true
	}
	return false
}
