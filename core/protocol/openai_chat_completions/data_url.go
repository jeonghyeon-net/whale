package openai_chat_completions

import "encoding/base64"

type DataURL struct {
	MediaType string
	Data      []byte
}

func (u DataURL) MarshalText() ([]byte, error) {
	prefix := "data:" + u.MediaType + ";base64,"
	return base64.StdEncoding.AppendEncode([]byte(prefix), u.Data), nil
}
