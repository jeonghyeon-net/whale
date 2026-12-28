package openai_chat_completions

import (
	"context"
	"iter"
)

type Client interface {
	Stream(context.Context, Request) iter.Seq2[Chunk, *Error]
}
