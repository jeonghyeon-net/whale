package mcp

import (
	"context"
	"encoding/json/v2"
	"fmt"
)

type answerResult interface {
	greeting | toolPage | callResult | resourcePage | resourceContents
}

func (c *connection) ask[R answerResult](ctx context.Context, question request) (result R, err error) {
	ctx, silence := limitSilence(ctx, c.timeout)
	defer silence.end()
	defer context.AfterFunc(c.lifetime, func() { silence.cancel(context.Cause(c.lifetime)) })()
	question.ID = requestID(c.lastID.Add(1))
	question.Params.Meta = c.metadata(question.ID)
	question.version = c.version
	question.alive = silence.alive
	answer, err := c.transport.exchange(ctx, question)
	if ctx.Err() != nil && question.Method == methodCallTool {
		go c.cancel(question.ID)
	}
	if err != nil {
		return result, err
	}
	if answer.Error != nil {
		return result, answer.Error
	}
	if err := json.Unmarshal(answer.Result, &result, acceptSloppyJSON); err != nil {
		return result, fmt.Errorf("the server sent an invalid result: %w", err)
	}
	return result, nil
}

func (c *connection) metadata(id requestID) metadata {
	if c.version != statelessVersion {
		return {ProgressToken: id}
	}
	return {ProgressToken: id, ProtocolVersion: c.version, Capabilities: &capabilities{}, ClientInfo: whale}
}

func (c *connection) cancel(id requestID) {
	ctx, cancel := context.WithTimeout(c.lifetime, c.timeout)
	defer cancel()
	c.transport.notify(ctx, {Method: methodCancelled, Params: {RequestID: id}, version: c.version})
}
