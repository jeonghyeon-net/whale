package openai_chat_completions

import (
	"encoding/base64"
	"encoding/json/jsontext"
)

func writeDataURL(encoder *jsontext.Encoder, mediaType string, data []byte) error {
	url := append(encoder.AvailableBuffer(), `"data:`...)
	url = append(url, mediaType...)
	url = append(url, ";base64,"...)
	url = base64.StdEncoding.AppendEncode(url, data)
	return encoder.WriteValue(append(url, '"'))
}
