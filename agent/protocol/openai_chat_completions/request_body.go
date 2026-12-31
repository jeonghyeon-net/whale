package openai_chat_completions

import (
	"bytes"
	"encoding/json/v2"
	"io"
	"net/http"
)

func setBody(httpRequest *http.Request, request Request) error {
	data, err := encodeRequest(request)
	if err != nil {
		return err
	}
	httpRequest.ContentLength = int64(len(data))
	httpRequest.Body = io.NopCloser(bytes.NewReader(data))
	httpRequest.GetBody = func() (io.ReadCloser, error) {
		return io.NopCloser(bytes.NewReader(data)), nil
	}
	return nil
}

func encodeRequest(request Request) ([]byte, error) {
	var buffer bytes.Buffer
	if err := json.MarshalWrite(&buffer, request, replaceBrokenText); err != nil {
		return nil, err
	}
	return buffer.Bytes(), nil
}
