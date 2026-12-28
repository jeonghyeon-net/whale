package openai_responses

import (
	"context"
	"iter"
)

type Client interface {
	Stream(context.Context, Request) iter.Seq2[Event, *Error]
}
