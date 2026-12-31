package web_search

import (
	"bufio"
	"bytes"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"strings"
)

const maxAnswerBytes = 4 << 20
const (
	maxEventLineBytes = 1 << 20
	maxEventBytes     = 1 << 20
)

var (
	errAnswerTooLarge = errors.New("the answer is too large")
	errEventTooLarge  = errors.New("an answer event is too large")
)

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
	data, err := readLimited(body, maxAnswerBytes)
	if err != nil {
		return nil, err
	}
	return decodeMessage(data)
}

func readLimited(body io.Reader, limit int64) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(body, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, errAnswerTooLarge
	}
	return data, nil
}

func readEvents(body io.Reader) (found *result, err error) {
	limited := &io.LimitedReader{R: body, N: maxAnswerBytes + 1}
	lines := bufio.NewScanner(limited)
	lines.Buffer(nil, maxEventLineBytes)
	for hasMore := true; hasMore && found == nil && err == nil; {
		var event []byte
		event, hasMore, err = nextEvent(lines)
		if err != nil {
			return nil, err
		}
		found, err = decodeEvent(event)
	}
	if err != nil {
		return found, err
	}
	if err := lines.Err(); err != nil {
		if errors.Is(err, bufio.ErrTooLong) {
			return nil, errEventTooLarge
		}
		return nil, err
	}
	if limited.N == 0 {
		return nil, errAnswerTooLarge
	}
	return found, nil
}

func nextEvent(lines *bufio.Scanner) (event []byte, hasMore bool, err error) {
	for hasMore = lines.Scan(); hasMore && len(lines.Bytes()) > 0; hasMore = lines.Scan() {
		data := dataIn(lines.Bytes())
		if len(event)+len(data) > maxEventBytes {
			return nil, true, errEventTooLarge
		}
		event = append(event, data...)
	}
	return event, hasMore, nil
}

func dataIn(line []byte) []byte {
	data, isData := bytes.CutPrefix(line, []byte("data:"))
	if !isData {
		return nil
	}
	return data
}

func decodeEvent(event []byte) (*result, error) {
	if len(bytes.TrimSpace(event)) == 0 {
		return nil, nil
	}
	return decodeMessage(event)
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
