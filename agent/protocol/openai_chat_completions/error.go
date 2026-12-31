package openai_chat_completions

import (
	"context"
	"encoding/json/jsontext"
	"errors"
	"time"
)

type Error struct {
	Kind       ErrorKind     `json:"-"`
	RetryAfter time.Duration `json:"-"`
	StatusCode int           `json:"-"`
	Type       string        `json:"type"`
	Code       ErrorCode     `json:"code"`
	Message    string        `json:"message"`
	Cause      error         `json:"-"`
}

func (e *Error) Error() string { return string(e.Kind) + ": " + e.Message }
func (e *Error) Unwrap() error { return e.Cause }

func newError(kind ErrorKind, cause error) *Error {
	if failure, ok := errors.AsType[*Error](cause); ok {
		return failure
	}
	return &Error{Kind: kind, Message: cause.Error(), Cause: cause}
}

func (e *Error) orCanceled(ctx context.Context) *Error {
	if ctx.Err() == nil {
		return e
	}
	if cause, ok := errors.AsType[*Error](context.Cause(ctx)); ok {
		return cause
	}
	return &Error{Kind: ErrorKindCanceled, Message: ctx.Err().Error(), Cause: ctx.Err()}
}

type ErrorCode string

func (c *ErrorCode) UnmarshalJSONFrom(decoder *jsontext.Decoder) error {
	token, err := decoder.ReadToken()
	if err != nil || token.Kind() == 'n' {
		return err
	}
	*c = ErrorCode(token.String())
	return nil
}
