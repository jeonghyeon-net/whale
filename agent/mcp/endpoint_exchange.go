package mcp

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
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
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	if cause := context.Cause(e.alive); cause != nil {
		return message{}, cause
	}
	stop := context.AfterFunc(e.alive, func() { cancel(context.Cause(e.alive)) })
	defer stop()
	answer, err := e.askAndRead(ctx, asked)
	if ctx.Err() != nil {
		return {}, context.Cause(ctx)
	}
	if cause := context.Cause(e.alive); cause != nil {
		return {}, cause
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
	return readMessage(body, asked.ID)
}

func readMessage(body io.Reader, asked requestID) (message, error) {
	var answer message
	reader := &messageLimitReader{reader: body, remaining: int64(maxMessageBytes())}
	if err := json.UnmarshalRead(reader, &answer, acceptSloppyJSON); err != nil {
		if errors.Is(err, errTooLarge) {
			return message{}, errTooLarge
		}
		return message{}, err
	}
	if !answer.answers(asked) {
		if answer.Method != "" {
			return {}, errors.New("the server sent a request where an answer was expected")
		}
		return {}, fmt.Errorf("the server sent an answer for a different request (id %s instead of %d)", answer.ID, asked)
	}
	return answer, nil
}

type messageLimitReader struct {
	reader    io.Reader
	remaining int64
}

func (m *messageLimitReader) Read(buffer []byte) (int, error) {
	if m.remaining <= 0 {
		var probe [1]byte
		empty := 0
		for {
			count, err := m.reader.Read(probe[:])
			if count > 0 {
				return 0, errTooLarge
			}
			if err != nil {
				return 0, err
			}
			empty++
			if empty >= 100 {
				return 0, io.ErrNoProgress
			}
		}
	}
	if int64(len(buffer)) > m.remaining {
		buffer = buffer[:m.remaining]
	}
	count, err := m.reader.Read(buffer)
	m.remaining -= int64(count)
	return count, err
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
