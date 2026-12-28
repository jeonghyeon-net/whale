package openai_chat_completions

import "time"

func (e *Error) Retryable() bool           { return e.Kind.Retryable() }
func (e *Error) RetryDelay() time.Duration { return e.RetryAfter }
func (e *Error) ContextTooLong() bool      { return e.Kind == ErrorKindContextTooLong }
