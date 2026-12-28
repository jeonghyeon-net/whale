package openai_chat_completions

import (
	"encoding/json/v2"
	"io"
	"net/http"
)

func attachBody(post *http.Request, request Request) error {
	var length byteCounter
	if err := json.MarshalWrite(&length, request); err != nil {
		return err
	}
	post.ContentLength = int64(length)
	post.GetBody = func() (io.ReadCloser, error) { return streamBody(request), nil }
	post.Body = streamBody(request)
	return nil
}

func streamBody(request Request) io.ReadCloser {
	reader, writer := io.Pipe()
	go func() { writer.CloseWithError(json.MarshalWrite(writer, request)) }()
	return reader
}

type byteCounter int64

func (c *byteCounter) Write(data []byte) (int, error) {
	*c += byteCounter(len(data))
	return len(data), nil
}
