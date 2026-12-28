package openai_chat_completions

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestClassify(t *testing.T) {
	cases := map[Error]ErrorKind{
		{StatusCode: 401, Code: "invalid_api_key"}:                                         ErrorKindAuthentication,
		{Type: "authentication_error"}:                                                     ErrorKindAuthentication,
		{StatusCode: 402, Message: "Insufficient Balance"}:                                 ErrorKindQuotaExhausted,
		{StatusCode: 429, Code: "insufficient_quota"}:                                      ErrorKindQuotaExhausted,
		{StatusCode: 429, Type: "GoUsageLimitError"}:                                       ErrorKindQuotaExhausted,
		{Code: "subscription_sharing_usage_limit_exceeded"}:                                ErrorKindQuotaExhausted,
		{StatusCode: 429, Message: "Too many tokens, please wait"}:                         ErrorKindRateLimited,
		{Code: "rate_limit_exceeded"}:                                                      ErrorKindRateLimited,
		{StatusCode: 400, Code: "context_length_exceeded"}:                                 ErrorKindContextTooLong,
		{StatusCode: 400, Message: "This model's maximum context length is 131072 tokens"}: ErrorKindContextTooLong,
		{StatusCode: 400, Message: "prompt too long; exceeded max context length"}:         ErrorKindContextTooLong,
		{StatusCode: 403}:                          ErrorKindPermission,
		{StatusCode: 404, Type: "not_found_error"}: ErrorKindNotFound,
		{StatusCode: 400}:                          ErrorKindInvalidRequest,
		{Code: "invalid_prompt"}:                   ErrorKindInvalidRequest,
		{StatusCode: 503}:                          ErrorKindServer,
		{Code: "502"}:                              ErrorKindServer,
		{Code: "server_error"}:                     ErrorKindServer,
	}
	for failure, want := range cases {
		requireKind(t, &failure, failure.classify(), want)
	}
}

func requireKind(t *testing.T, failure *Error, got, want ErrorKind) {
	if got != want {
		t.Errorf("%v: got %s, want %s", failure, got, want)
	}
}

func streamError(ctx context.Context, url string) *Error {
	var last *Error
	for _, err := range (Endpoint{URL: url}).Stream(ctx, {Model: "m"}) {
		last = err
	}
	return last
}

func TestStreamErrorsHaveKind(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, "data: {broken\n\n")
	}))
	defer server.Close()
	cases := map[string]ErrorKind{
		"http://127.0.0.1:1": ErrorKindConnection,
		"://":                ErrorKindInvalidRequest,
		server.URL:           ErrorKindServer,
	}
	for url, want := range cases {
		failure := streamError(t.Context(), url)
		requireKind(t, failure, failure.Kind, want)
	}
}

func TestCanceledStreamIsNotRetryable(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(stayConnected))
	defer server.Close()
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	failure := streamError(ctx, server.URL)
	if failure.Kind != ErrorKindCanceled || failure.Kind.Retryable() || !errors.Is(failure, context.Canceled) {
		t.Fatal(failure)
	}
}

func TestRefusalKeepsPlainErrorText(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
		io.WriteString(w, `{"error":"weekly usage limit reached"}`)
	}))
	defer server.Close()
	failure := streamError(t.Context(), server.URL)
	if failure.Message != "weekly usage limit reached" || failure.Kind != ErrorKindQuotaExhausted {
		t.Fatal(failure)
	}
}

func TestRequestedWaitPrefersMilliseconds(t *testing.T) {
	header := http.Header{"Retry-After": {"2"}, "Retry-After-Ms": {"1500"}}
	if wait := requestedWait(header); wait != 1500*time.Millisecond {
		t.Fatal(wait)
	}
}

func TestFullContextAndEmptyBudgetAreRecognized(t *testing.T) {
	cases := map[string]ErrorKind{
		"Input tokens exceed the model context limit":      ErrorKindContextTooLong,
		"too large for the model's configured input limit": ErrorKindContextTooLong,
		"A budget policy for this model has been reached.": ErrorKindQuotaExhausted,
		"Account budget exceeded":                          ErrorKindQuotaExhausted,
	}
	for message, want := range cases {
		failure := errorInBrokenData([]byte(`{"error":"`+message+`"}`), io.EOF)
		requireKind(t, failure, failure.Kind, want)
	}
}
