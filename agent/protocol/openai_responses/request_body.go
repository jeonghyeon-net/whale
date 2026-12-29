package openai_responses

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
	for i, item := range request.Input {
		var content []InputContent
		switch v := item.(type) {
		case UserMessage:
			content = v.Content
		case FunctionCallOutput:
			content = v.Output
		default:
			continue
		}
		stripped, size := countMedia(content)
		if size == 0 {
			continue
		}
		if c == 0 {
			request.Input = slices.Clone(request.Input)
		}
		c += size
		switch v := item.(type) {
		case UserMessage:
			v.Content = stripped
			request.Input[i] = v
		case FunctionCallOutput:
			v.Output = stripped
			request.Input[i] = v
		}
	}
	err := json.MarshalWrite(&c, request, replaceBrokenText)
	return int64(c), err
}

func countMedia(content []InputContent) (stripped []InputContent, size byteCounter) {
	for i, part := range content {
		var n int
		switch v := part.(type) {
		case ImageContent:
			n, v.ImageURL.Data = len(v.ImageURL.Data), nil
			part = v
		case FileContent:
			n, v.FileData.Data = len(v.FileData.Data), nil
			part = v
		case AudioContent:
			n, v.AudioURL.Data = len(v.AudioURL.Data), nil
			part = v
		default:
			continue
		}
		if stripped == nil {
			stripped = slices.Clone(content)
		}
		stripped[i] = part
		size += byteCounter(base64.StdEncoding.EncodedLen(n))
	}
	return stripped, size
}

type byteCounter int64

func (c *byteCounter) Write(data []byte) (int, error) {
	*c += byteCounter(len(data))
	return len(data), nil
}
