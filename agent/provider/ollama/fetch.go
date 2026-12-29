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
