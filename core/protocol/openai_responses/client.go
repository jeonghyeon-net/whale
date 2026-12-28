// Package openai_responses는 OpenAI Responses 규격이다.
package openai_responses

import (
	"context"
	"iter"
)

type Client interface {
	Stream(context.Context, Request) iter.Seq2[Event, error]
}
