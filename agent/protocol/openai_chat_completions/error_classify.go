package openai_chat_completions

import (
	"net/http"
	"slices"
	"strconv"
	"strings"
)

var authenticationPhrases = []string{"authentication error", "invalid api key"}

var quotaPhrases = []string{
	"insufficient quota",
	"insufficient balance",
	"insufficient credit",
	"exceeded your current quota",
	"quota exceeded",
	"usage limit",
	"usagelimit",
	"available balance",
	"out of budget",
	"out of credits",
	"budget policy",
	"budget exceeded",
}

var rateLimitPhrases = []string{"rate limit", "too many requests"}

var contextPhrases = []string{
	"context length",
	"context window",
	"context size",
	"context limit",
	"configured input limit",
	"prompt too long",
	"prompt is too long",
	"prompt exceeds max length",
	"maximum prompt length",
	"maximum allowed input length",
	"input is too long",
	"input token count",
	"range of input length",
	"reduce the length of the messages",
	"model token limit",
	"token limit exceeded",
	"too many tokens",
	"decoded body exceeds",
}

func (e *Error) classify() ErrorKind {
	status := e.status()
	switch {
	case status == http.StatusUnauthorized || e.mentions(authenticationPhrases):
		return ErrorKindAuthentication
	case status == http.StatusPaymentRequired || e.mentions(quotaPhrases):
		return ErrorKindQuotaExhausted
	case e.mentions([]string{"request too large"}):
		return ErrorKindContextTooLong
	case status == http.StatusTooManyRequests || e.mentions(rateLimitPhrases):
		return ErrorKindRateLimited
	case status == http.StatusRequestEntityTooLarge || e.mentions(contextPhrases):
		return ErrorKindContextTooLong
	case status == http.StatusForbidden:
		return ErrorKindPermission
	case status == http.StatusNotFound || e.Code == "model_not_found":
		return ErrorKindNotFound
	case status == http.StatusRequestTimeout || status >= http.StatusInternalServerError:
		return ErrorKindServer
	case status >= http.StatusBadRequest || e.mentions([]string{"invalid"}):
		return ErrorKindInvalidRequest
	}
	return ErrorKindServer
}

func (e *Error) status() int {
	if e.StatusCode != 0 {
		return e.StatusCode
	}
	status, _ := strconv.Atoi(string(e.Code))
	return status
}

func (e *Error) mentions(phrases []string) bool {
	words := strings.ToLower(e.Type + " " + string(e.Code) + " " + e.Message)
	words = strings.NewReplacer("_", " ", "-", " ").Replace(words)
	return slices.ContainsFunc(phrases, func(phrase string) bool { return strings.Contains(words, phrase) })
}
