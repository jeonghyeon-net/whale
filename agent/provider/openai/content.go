package openai

import (
	"fmt"

	responses "github.com/jeonghyeon-net/whale/agent/protocol/openai_responses"
	"github.com/jeonghyeon-net/whale/agent/session"
)

const pdf session.MediaType = "application/pdf"

func (h *history) convertContent(parts []session.Content) []responses.InputContent {
	var converted []responses.InputContent
	for _, part := range parts {
		converted = append(converted, h.convertPart(part)...)
	}
	if len(converted) == 0 {
		return {responses.TextContent{Text: "(empty)"}}
	}
	return converted
}

func (h *history) convertPart(part session.Content) []responses.InputContent {
	var converted []responses.InputContent
	if part.Text != "" {
		converted = append(converted, responses.TextContent{Text: part.Text})
	}
	if part.File.MediaType != "" {
		converted = append(converted, h.convertFile(part.File))
	}
	return converted
}

func (h *history) convertFile(file session.File) responses.InputContent {
	image := responses.Image{Format: responses.ImageFormat(file.MediaType), Data: file.Data}
	switch {
	case len(file.Data) == 0:
		return responses.TextContent{Text: fmt.Sprintf("(an empty %s file)", file.MediaType)}
	case file.MediaType == pdf:
		data := responses.File{MediaType: responses.MediaType(pdf), Data: file.Data}
		return responses.FileContent{Filename: "document.pdf", FileData: data}
	case h.readsImages && isSupported(image.Format):
		return responses.ImageContent{ImageURL: image}
	}
	return responses.TextContent{Text: fmt.Sprintf("(a %s file that this model cannot read)", file.MediaType)}
}

func isSupported(format responses.ImageFormat) bool {
	switch format {
	case responses.ImageFormatPNG,
		responses.ImageFormatJPEG,
		responses.ImageFormatGIF,
		responses.ImageFormatWebP:
		return true
	}
	return false
}
