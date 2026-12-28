package web_search

import (
	"bufio"
	"bytes"
	"cmp"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"strings"
)

const maxAnswerBytes = 64 << 20

type result struct {
	Content []struct {
		Text string `json:"text"`
	} `json:"content"`
	IsError bool `json:"isError"`
}

func readResult(response *http.Response, body io.Reader) (found *result, err error) {
	mediaType, _, _ := mime.ParseMediaType(response.Header.Get("Content-Type"))
	if mediaType == "text/event-stream" {
		found, err = readEvents(body)
	} else {
		found, err = readJSON(body)
	}
	if found == nil && err == nil {
		err = errors.New("the answer has no result")
	}
	return found, err
}

func readJSON(body io.Reader) (*result, error) {
	data, err := io.ReadAll(io.LimitReader(body, maxAnswerBytes))
	if err != nil {
		return nil, err
	}
	return decodeMessage(data)
}

func readEvents(body io.Reader) (found *result, err error) {
	lines := bufio.NewScanner(body)
	lines.Buffer(nil, maxAnswerBytes)
	for found == nil && err == nil && lines.Scan() {
		found, err = decodeEvent(lines.Bytes())
	}
	return found, cmp.Or(err, lines.Err())
}

func decodeEvent(line []byte) (*result, error) {
	data, isData := bytes.CutPrefix(line, []byte("data:"))
	if !isData {
		return nil, nil
	}
	return decodeMessage(data)
}

type message struct {
	Result *result  `json:"result"`
	Error  *failure `json:"error"`
}

type failure struct {
	Message string `json:"message"`
}

func decodeMessage(data []byte) (*result, error) {
	var message message
	if err := json.Unmarshal(data, &message, jsontext.AllowInvalidUTF8(true)); err != nil {
		return nil, fmt.Errorf("unexpected answer: %w", err)
	}
	if message.Error != nil {
		return nil, refusal{reason: message.Error.Message}
	}
	if message.Result != nil && message.Result.IsError {
		return nil, refusal{reason: message.Result.text()}
	}
	return message.Result, nil
}

func (r *result) text() string {
	var texts []string
	for _, content := range r.Content {
		texts = append(texts, content.Text)
	}
	return strings.Join(texts, "\n\n")
}
