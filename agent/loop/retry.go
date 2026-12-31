package loop

import (
	"context"
	"errors"
	"math/rand/v2"
	"time"
)

const (
	firstRetryWait  = 500 * time.Millisecond
	clockCheck      = time.Minute
	maxEmptyAnswers = 3
)

func replyWithRetries(ctx context.Context, model Model, request Request, onRetry func(Retrying)) (Reply, error) {
	started := time.Now()
	reply, err := replyOnce(ctx, model, request)
	emptyAnswers := countEmpty(err)
	for isWorthRetrying(err) && emptyAnswers <= maxEmptyAnswers {
		retry := Retrying{Cause: err, After: retryWait(err, time.Since(started))}
		onRetry(retry)
		sleep(ctx, retry.After)
		reply, err = replyOnce(ctx, model, request)
		emptyAnswers += countEmpty(err)
	}
	return reply, err
}

func countEmpty(err error) int {
	if err == (emptyReply{}) {
		return 1
	}
	return 0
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

func isWorthRetrying(err error) bool {
	failure, isFailure := errors.AsType[Failure](err)
	return isFailure && failure.Retryable()
}

func retryWait(err error, failingFor time.Duration) time.Duration {
	wait := firstRetryWait + failingFor/4
	failure, _ := errors.AsType[Failure](err)
	return max(wait, failure.RetryDelay()) + rand.N(wait)
}

func sleep(ctx context.Context, duration time.Duration) {
	end := time.Now().Add(duration).Round(0)
	for left := duration; left > 0 && ctx.Err() == nil; left = time.Until(end) {
		sleepOnce(ctx, min(left, clockCheck))
	}
}

func sleepOnce(ctx context.Context, duration time.Duration) {
	timer := time.NewTimer(duration)
	defer func() {
		if !timer.Stop() {
			select {
			case <-timer.C:
			default:
			}
		}
	}()
	select {
	case <-timer.C:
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
