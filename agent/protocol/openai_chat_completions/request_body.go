package openai_chat_completions

import (
	"encoding/json/v2"
	"io"
	"net/http"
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
	var counter byteCounter
	err := json.MarshalWrite(&counter, request, replaceBrokenText)
	return int64(counter), err
}

type byteCounter int64

func (c *byteCounter) Write(data []byte) (int, error) {
	*c += byteCounter(len(data))
	return len(data), nil
}
