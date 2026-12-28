package ollama

import (
	"bytes"
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"io"
	"net/http"
	"time"
)

const maxAnswerBytes = 1 << 20

const maxSilence = 30 * time.Second

var questionClient = &http.Client{Transport: impatientTransport()}

func impatientTransport() *http.Transport {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.ResponseHeaderTimeout = maxSilence
	return transport
}

type question struct {
	method string
	path   string
	body   []byte
}

func (a account) ask(ctx context.Context, question question) ([]byte, error) {
	request, err := http.NewRequestWithContext(ctx, question.method, a.URL+question.path, bytes.NewReader(question.body))
	if err != nil {
		return nil, err
	}
	request.Header = a.header()
	response, err := questionClient.Do(request)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", a.Name, err)
	}
	defer response.Body.Close()
	answer, err := io.ReadAll(io.LimitReader(response.Body, maxAnswerBytes))
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: %w", a.Name, refusal(response, answer))
	}
	if err != nil {
		return nil, fmt.Errorf("%s: %w", a.Name, err)
	}
	return answer, nil
}

func refusal(response *http.Response, answer []byte) error {
	var payload struct {
		Error jsontext.Value `json:"error"`
	}
	json.Unmarshal(answer, &payload)
	message := response.Status
	if payload.Error != nil {
		message += ": " + string(payload.Error)
	}
	if wait := response.Header.Get("Retry-After"); wait != "" {
		message += " (Retry-After: " + wait + ")"
	}
	return fmt.Errorf("%s: %s", response.Request.URL.Path, message)
}

func unexpectedAnswer(question question, err error) error {
	return fmt.Errorf("%s: unexpected answer: %w", question.path, err)
}
