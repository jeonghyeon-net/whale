package web_search

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"time"
)

const fetchTime = 8 * time.Second

var tag = regexp.MustCompile(`<(?:[A-Za-z]|/[A-Za-z]|!)(?:"[^"]*"|'[^']*'|[^'">])*>`)

func (s *Service) fetch(ctx context.Context, parameters url.Values) ([]byte, error) {
	ctx, cancel := context.WithTimeoutCause(ctx, fetchTime, fmt.Errorf("did not answer in %s", fetchTime))
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, s.URL+"?"+parameters.Encode(), nil)
	if err != nil {
		return nil, err
	}
	request.Header.Set("User-Agent", "whale")
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return nil, explain(ctx, err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		_, _ = io.Copy(io.Discard, io.LimitReader(response.Body, maxErrorBytes))
		return nil, refusal{reason: response.Status, wait: max(retryAfter(response.Header), untilReset(response.Header))}
	}
	body, err := readLimited(response.Body, maxAnswerBytes)
	return body, explain(ctx, err)
}

func explain(ctx context.Context, err error) error {
	if err != nil && ctx.Err() != nil {
		return context.Cause(ctx)
	}
	return err
}

func untilReset(header http.Header) time.Duration {
	seconds, err := strconv.ParseInt(header.Get("X-RateLimit-Reset"), 10, 64)
	if err != nil {
		return 0
	}
	return max(time.Until(time.Unix(seconds, 0)), 0)
}

type freeAnswer interface {
	[]mwmblPage | wikipediaAnswer | hackerNewsAnswer | stackOverflowAnswer | gitHubAnswer
}

func fetchJSON[Answer freeAnswer](ctx context.Context, service *Service, parameters url.Values) (Answer, error) {
	var found Answer
	body, err := service.fetch(ctx, parameters)
	if err != nil {
		return found, err
	}
	if err := json.Unmarshal(body, &found, jsontext.AllowInvalidUTF8(true)); err != nil {
		return found, errors.Join(errUnexpected, err)
	}
	return found, nil
}

var errUnexpected = errors.New("unexpected answer")

func plainText(markup string) string {
	return oneLine(html.UnescapeString(tag.ReplaceAllString(markup, "")))
}

func day(moment string) string { return moment[:min(len(moment), len(time.DateOnly))] }
