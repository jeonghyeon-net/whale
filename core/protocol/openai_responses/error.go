package openai_responses

import (
	"encoding/json/jsontext"
	"fmt"
	"net/http"
	"time"
)

type Error struct {
	StatusCode int           `json:"-"`
	RetryAfter time.Duration `json:"-"`
	Type       string        `json:"type"`
	Code       ErrorCode     `json:"code"`
	Message    string        `json:"message"`
}

func (e *Error) Error() string {
	return fmt.Sprintf("%d %s %s: %s", e.StatusCode, e.Type, e.Code, e.Message)
}

func (e *Error) Retryable() bool {
	switch e.Code {
	case ErrorCodeInsufficientQuota, ErrorCodeContextLengthExceeded, ErrorCodeSubscriptionLimitExceeded:
		return false
	}
	return e.failedMidStream() ||
		e.StatusCode == http.StatusRequestTimeout ||
		e.StatusCode == http.StatusTooManyRequests ||
		e.StatusCode >= http.StatusInternalServerError
}

func (e *Error) failedMidStream() bool {
	return e.StatusCode == 0
}

type ErrorCode string

const (
	ErrorCodeInsufficientQuota         ErrorCode = "insufficient_quota"
	ErrorCodeContextLengthExceeded     ErrorCode = "context_length_exceeded"
	ErrorCodeSubscriptionLimitExceeded ErrorCode = "subscription_sharing_usage_limit_exceeded"
)

func (c *ErrorCode) UnmarshalJSONFrom(decoder *jsontext.Decoder) error {
	token, err := decoder.ReadToken()
	if err != nil || token.Kind() == 'n' {
		return err
	}
	*c = ErrorCode(token.String())
	return nil
}
