package openai_chat_completions

import (
	"encoding/base64"
	"encoding/json/v2"
	"io"
	"net/http"
	"slices"
)

func setBody(httpRequest *http.Request, request Request) error {
	length, err := encodedLength(request)
	if err != nil {
		return err
	}
	httpRequest.ContentLength = length
	httpRequest.Body = encodeWhileSending(request)
	httpRequest.GetBody = func() (io.ReadCloser, error) { return encodeWhileSending(request), nil }
	return nil
}

func encodeWhileSending(request Request) io.ReadCloser {
	reader, writer := io.Pipe()
	go func() { writer.CloseWithError(json.MarshalWrite(writer, request, replaceBrokenText)) }()
	return reader
}

func encodedLength(request Request) (int64, error) {
	// Base64 needs no JSON escaping. Only copy slices containing media;
	// leave the original request intact for sending and retries.
	var c byteCounter
	for i, message := range request.Messages {
		user, ok := message.(UserMessage)
		if !ok {
			continue
		}
		var stripped []UserContent
		for j, part := range user.Content {
			var size int
			switch v := part.(type) {
			case ImageContent:
				size, v.ImageURL.URL.Data = len(v.ImageURL.URL.Data), nil
				part = v
			case PDFContent:
				size, v.File.Data = len(v.File.Data), nil
				part = v
			case AudioContent:
				size, v.InputAudio.Data = len(v.InputAudio.Data), nil
				part = v
			default:
				continue
			}
			if size == 0 {
				continue
			}
			if c == 0 {
				request.Messages = slices.Clone(request.Messages)
			}
			if stripped == nil {
				stripped = slices.Clone(user.Content)
			}
			stripped[j] = part
			c += byteCounter(base64.StdEncoding.EncodedLen(size))
		}
		if stripped != nil {
			user.Content = stripped
			request.Messages[i] = user
		}
	}
	err := json.MarshalWrite(&c, request, replaceBrokenText)
	return int64(c), err
}

type byteCounter int64

func (c *byteCounter) Write(data []byte) (int, error) {
	*c += byteCounter(len(data))
	return len(data), nil
}
