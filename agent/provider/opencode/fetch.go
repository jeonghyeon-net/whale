package opencode

import (
	"cmp"
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

const (
	maxAnswerBytes  = 8 << 20
	maxRefusalBytes = 64 << 10
)

var errAnswerTooLarge = errors.New("the answer is too large")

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
		return answer, fetchCause(ctx, err)
	}
	defer response.Body.Close()
	body := silence.watch(response.Body)
	if response.StatusCode != http.StatusOK {
		reason, err := readRefusal(body)
		if err != nil {
			return answer, fmt.Errorf("%s: %s: %w", source.url, response.Status, fetchCause(ctx, err))
		}
		return answer, fmt.Errorf("%s: %s: %s", source.url, response.Status, reason)
	}
	data, err := readLimited(body, maxAnswerBytes)
	if err != nil {
		return answer, fmt.Errorf("%s: %w", source.url, fetchCause(ctx, err))
	}
	if err := json.Unmarshal(data, &answer); err != nil {
		return answer, fmt.Errorf("%s: %w", source.url, fetchCause(ctx, err))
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
	Error struct {
		Message string `json:"message"`
	} `json:"error"`
}

func readRefusal(body io.Reader) (string, error) {
	data, err := readLimited(body, maxRefusalBytes)
	if err != nil {
		return "", err
	}
	var refusal refusal
	if json.Unmarshal(data, &refusal) != nil {
		return "the answer is not JSON", nil
	}
	return cmp.Or(refusal.Error.Message, "no reason given"), nil
}
