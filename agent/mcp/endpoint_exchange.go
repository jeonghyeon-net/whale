package mcp

import (
	"context"
	"io"
	"mime"
	"net/http"
)

func (e *endpoint) notify(ctx context.Context, notice request) {
	if notice.version != statelessVersion {
		e.deliver(ctx, e.headerFor(notice), encode(notice))
	}
}

func (e *endpoint) deliver(ctx context.Context, header http.Header, body []byte) {
	if response, err := e.send(ctx, http.MethodPost, header, body); err == nil {
		response.Body.Close()
	}
}

func (e *endpoint) exchange(ctx context.Context, asked request) (message, error) {
	answer, err := e.askAndRead(ctx, asked)
	if ctx.Err() != nil {
		return {}, context.Cause(ctx)
	}
	return answer, err
}

func (e *endpoint) askAndRead(ctx context.Context, asked request) (answer message, err error) {
	header := e.headerFor(asked)
	response, err := e.send(ctx, http.MethodPost, header, encode(asked))
	if err != nil {
		return answer, err
	}
	defer response.Body.Close()
	if asked.Method == methodInitialize {
		e.session = response.Header.Get(sessionHeader)
	}
	body := watchedBody{body: response.Body, alive: asked.alive}
	if mediaType, _, _ := mime.ParseMediaType(response.Header.Get("Content-Type")); mediaType == "text/event-stream" {
		return e.readEvents(ctx, header, body, asked.ID)
	}
	return readMessage(body)
}

func readMessage(body io.Reader) (message, error) {
	limit := maxMessageBytes()
	data, err := io.ReadAll(io.LimitReader(body, int64(limit)+1))
	if err != nil {
		return {}, err
	}
	if len(data) > limit {
		return {}, errTooLarge
	}
	return decodeMessage(data)
}

func (e *endpoint) readEvents(ctx context.Context, header http.Header, body io.Reader, asked requestID) (message, error) {
	events := newEventReader(body)
	var received message
	for !received.answers(asked) && events.next() {
		received, _ = decodeMessage(events.data)
		e.replyTo(ctx, header, received)
	}
	if !received.answers(asked) {
		return {}, events.failure()
	}
	return received, nil
}

func (e *endpoint) replyTo(ctx context.Context, header http.Header, received message) {
	if received.isRequest() {
		e.deliver(ctx, header, encode(received.reply()))
	}
}

type watchedBody struct {
	body  io.Reader
	alive func()
}

func (w watchedBody) Read(buffer []byte) (int, error) {
	count, err := w.body.Read(buffer)
	w.alive()
	return count, err
}
