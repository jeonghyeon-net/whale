package loop

import (
	"context"

	"github.com/jeonghyeon-net/whale/agent/session"
)

func Summarize(ctx context.Context, model Model, id SessionID, wanted session.SummaryRequest) (string, error) {
	request := Request{SessionID: id, Context: wanted.Context, MaxTokens: wanted.MaxTokens, Show: func(Delta) {}}
	reply, err := replyWithRetries(ctx, model, request, func(Retrying) {})
	return reply.Message.Text, err
}
