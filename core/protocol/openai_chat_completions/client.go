// Package openai_chat_completions는 OpenAI Chat Completions 규격이다.
package openai_chat_completions

import (
	"context"
	"iter"
)

type Client interface {
	Stream(context.Context, Request) iter.Seq2[Chunk, error]
}
