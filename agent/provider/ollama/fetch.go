package ollama

import (
	"bytes"
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"net/http"
)

type question struct {
	method string
	path   string
	body   []byte
}

func (p *Provider) askAnyAccount[Answer modelDetails | modelList](ctx context.Context, question question) (answer Answer, err error) {
	var failures error
	isAnswered := false
	for order := p.rotation.order(); !isAnswered && len(order) > 0; order = order[1:] {
		account := p.accounts[order[0]]
		answer, err = p.fetch[Answer](ctx, account, question)
		isAnswered = err == nil
		failures = errors.Join(failures, fmt.Errorf("%s: %w", account.Name, err))
	}
	if isAnswered {
		return answer, nil
	}
	return answer, failures
}

func (p *Provider) fetch[Answer modelDetails | modelList | balance](ctx context.Context, account account, question question) (answer Answer, err error) {
	ctx, silence := limitSilence(ctx, p.maxSilence)
	defer silence.end()
	request, err := http.NewRequestWithContext(ctx, question.method, account.URL+question.path, bytes.NewReader(question.body))
	if err != nil {
		return answer, err
	}
	request.Header = account.header()
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return answer, err
	}
	defer response.Body.Close()
	body := silence.watch(response.Body)
	if response.StatusCode != http.StatusOK {
		return answer, fmt.Errorf("%s: %s: %s", question.path, response.Status, readRefusal(body))
	}
	if err := json.UnmarshalRead(body, &answer); err != nil {
		return answer, fmt.Errorf("%s: unexpected answer: %w", question.path, err)
	}
	return answer, nil
}

type refusal struct {
	Error jsontext.Value `json:"error"`
}

func readRefusal(body io.Reader) string {
	var refusal refusal
	if json.UnmarshalRead(body, &refusal) != nil || refusal.Error == nil {
		return "no reason given"
	}
	return string(refusal.Error)
}
