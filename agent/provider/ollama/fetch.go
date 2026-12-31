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
	"slices"
	"sync"
)

type question struct {
	method string
	path   string
	body   []byte
}

const (
	maxAnswerBytes  = 8 << 20
	maxRefusalBytes = 64 << 10
)

var errAnswerTooLarge = errors.New("the answer is too large")

type answered[Answer modelDetails | modelList] struct {
	account int
	answer  Answer
	err     error
}

func (p *Provider) askAll[Answer modelDetails | modelList](ctx context.Context, question question) ([]answered[Answer], error) {
	all := make([]answered[Answer], len(p.accounts))
	var requests sync.WaitGroup
	for index := range p.accounts {
		requests.Go(func() { all[index] = p.askOne[Answer](ctx, index, question) })
	}
	requests.Wait()
	usable := slices.DeleteFunc(slices.Clone(all), func(one answered[Answer]) bool { return one.err != nil })
	if len(usable) > 0 {
		return usable, nil
	}
	var problems []error
	for _, one := range all {
		problems = append(problems, one.err)
	}
	return nil, errors.Join(problems...)
}

func (p *Provider) askOne[Answer modelDetails | modelList](ctx context.Context, index int, question question) answered[Answer] {
	answer, err := p.fetch[Answer](ctx, p.accounts[index], question)
	if err != nil {
		err = fmt.Errorf("%s: %w", p.accounts[index].Name, err)
	}
	return {account: index, answer: answer, err: err}
}

func (p *Provider) fetch[Answer modelDetails | modelList | balance | loadedModels](ctx context.Context, account account, question question) (answer Answer, err error) {
	ctx, silence := limitSilence(ctx, p.maxSilence)
	defer silence.end()
	request, err := http.NewRequestWithContext(ctx, question.method, account.URL+question.path, bytes.NewReader(question.body))
	if err != nil {
		return answer, err
	}
	request.Header = account.header()
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return answer, fetchCause(ctx, err)
	}
	defer response.Body.Close()
	body := silence.watch(response.Body)
	if response.StatusCode != http.StatusOK {
		reason, err := readRefusal(body)
		if err != nil {
			return answer, fmt.Errorf("%s: %s: %w", question.path, response.Status, fetchCause(ctx, err))
		}
		return answer, fmt.Errorf("%s: %s: %s", question.path, response.Status, reason)
	}
	data, err := readLimited(body, maxAnswerBytes)
	if err != nil {
		return answer, fmt.Errorf("%s: unexpected answer: %w", question.path, fetchCause(ctx, err))
	}
	if err := json.Unmarshal(data, &answer); err != nil {
		return answer, fmt.Errorf("%s: unexpected answer: %w", question.path, fetchCause(ctx, err))
	}
	return answer, nil
}

func fetchCause(ctx context.Context, err error) error {
	if cause := context.Cause(ctx); cause != nil {
		return cause
	}
	return err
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

type refusal struct {
	Error jsontext.Value `json:"error"`
}

func readRefusal(body io.Reader) (string, error) {
	data, err := readLimited(body, maxRefusalBytes)
	if err != nil {
		return "", err
	}
	var refusal refusal
	if json.Unmarshal(data, &refusal) != nil || refusal.Error == nil {
		return "no reason given", nil
	}
	return string(refusal.Error), nil
}
