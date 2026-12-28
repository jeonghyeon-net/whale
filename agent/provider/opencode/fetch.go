package opencode

import (
	"cmp"
	"context"
	"encoding/json/v2"
	"fmt"
	"io"
	"net/http"
	"time"
)

type source struct {
	url        string
	header     http.Header
	maxSilence time.Duration
}

func fetch[Answer catalogAnswer | usageAnswer](ctx context.Context, source source) (Answer, error) {
	var answer Answer
	ctx, silence := limitSilence(ctx, source.maxSilence)
	defer silence.end()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, source.url, nil)
	if err != nil {
		return answer, err
	}
	request.Header = source.header
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return answer, err
	}
	defer response.Body.Close()
	body := silence.watch(response.Body)
	if response.StatusCode != http.StatusOK {
		return answer, fmt.Errorf("%s: %s: %s", source.url, response.Status, readRefusal(body))
	}
	if err := json.UnmarshalRead(body, &answer); err != nil {
		return answer, fmt.Errorf("%s: %w", source.url, err)
	}
	return answer, nil
}

type refusal struct {
	Error struct {
		Message string `json:"message"`
	} `json:"error"`
}

func readRefusal(body io.Reader) string {
	var refusal refusal
	if json.UnmarshalRead(body, &refusal) != nil {
		return "the answer is not JSON"
	}
	return cmp.Or(refusal.Error.Message, "no reason given")
}
