package loop

import (
	"context"
	"errors"

	"github.com/jeonghyeon-net/whale/agent/session"
)

var ErrCutShort = errors.New("the answer reached the output limit of the model")

func (a *Agent) step(ctx context.Context) (session.AssistantMessage, error) {
	reply, err := a.ask(ctx)
	if err != nil {
		if keepErr := a.keepUnfinished(reply.Message); keepErr != nil {
			return reply.Message, errors.Join(err, keepErr)
		}
		return reply.Message, err
	}
	message := withUsableCalls(reply.Message)
	if err := a.options.Session.Append(message); err != nil {
		return message, err
	}
	a.show(Replied{reply})
	if reply.CutShort && len(message.ToolCalls) == 0 {
		return message, ErrCutShort
	}
	return message, a.runTools(ctx, message.ToolCalls)
}

func (a *Agent) keepUnfinished(message session.AssistantMessage) error {
	if message.Text == "" {
		return nil
	}
	return a.options.Session.Append(session.AssistantMessage{Model: message.Model, Text: message.Text})
}

func (a *Agent) ask(ctx context.Context) (Reply, error) {
	reply, err := a.askOnce(ctx)
	for isContextTooLong(err) {
		a.options.Session.ReportOverflow()
		reply, err = a.askOnce(ctx)
	}
	return reply, err
}

func (a *Agent) askOnce(ctx context.Context) (Reply, error) {
	conversation, err := a.options.Session.Context(ctx)
	if err != nil {
		return {}, err
	}
	request := Request{SessionID: a.options.SessionID, Context: conversation, MaxTokens: a.options.Model.OutputTokens(), Show: a.showDelta}
	return replyWithRetries(ctx, a.options.Model, request, func(retry Retrying) { a.show(retry) })
}

func isContextTooLong(err error) bool {
	failure, isFailure := errors.AsType[Failure](err)
	return isFailure && failure.ContextTooLong()
}

func (a *Agent) showDelta(delta Delta) {
	a.show(Shown{delta})
}
