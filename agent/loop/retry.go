package loop

import (
	"context"
	"errors"
	"math/rand/v2"
	"time"
)

const (
	maxRetries      = 10
	maxEmptyRetries = 3
	firstRetryWait  = 500 * time.Millisecond
	maxRetryWait    = 30 * time.Second
	maxAskedWait    = 5 * time.Minute
)

func replyWithRetries(ctx context.Context, model Model, request Request, onRetry func(Retrying)) (Reply, error) {
	reply, err := replyOnce(ctx, model, request)
	for attempt := 0; isWorthRetrying(err, attempt); attempt++ {
		retry := Retrying{Cause: err, After: retryWait(err, attempt)}
		onRetry(retry)
		sleep(ctx, retry.After)
		reply, err = replyOnce(ctx, model, request)
	}
	return reply, err
}

func replyOnce(ctx context.Context, model Model, request Request) (Reply, error) {
	if ctx.Err() != nil {
		return {}, ctx.Err()
	}
	reply, err := model.Reply(ctx, request)
	if ctx.Err() != nil {
		return reply, ctx.Err()
	}
	if err == nil && reply.isEmpty() {
		return reply, emptyReply{}
	}
	return reply, err
}

func isWorthRetrying(err error, attempt int) bool {
	if err == (emptyReply{}) {
		return attempt < maxEmptyRetries
	}
	failure, isFailure := errors.AsType[Failure](err)
	return isFailure && failure.Retryable() && failure.RetryDelay() <= maxAskedWait && attempt < maxRetries
}

func retryWait(err error, attempt int) time.Duration {
	wait := min(firstRetryWait<<attempt, maxRetryWait)
	wait += rand.N(wait / 10)
	failure, _ := errors.AsType[Failure](err)
	return max(wait, failure.RetryDelay())
}

func sleep(ctx context.Context, duration time.Duration) {
	select {
	case <-time.After(duration):
	case <-ctx.Done():
	}
}

func (r Reply) isEmpty() bool {
	return r.Message.Text == "" && len(r.Message.ToolCalls) == 0 && !r.CutShort
}

type emptyReply struct{}

func (emptyReply) Error() string             { return "the model returned an empty answer" }
func (emptyReply) Retryable() bool           { return true }
func (emptyReply) RetryDelay() time.Duration { return 0 }
func (emptyReply) ContextTooLong() bool      { return false }
