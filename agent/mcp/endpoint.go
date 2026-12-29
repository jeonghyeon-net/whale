package mcp

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/url"
	"time"
)

const (
	sessionHeader = "Mcp-Session-Id"
	versionHeader = "Mcp-Protocol-Version"
)

type endpoint struct {
	url     string
	header  http.Header
	client  *http.Client
	session string
	alive   context.Context
	end     context.CancelCauseFunc
}

func newEndpoint(lifetime context.Context, settings serverSettings) *endpoint {
	header := http.Header{
		"Accept":          {"application/json, text/event-stream"},
		"Accept-Encoding": {"identity"},
		"Content-Type":    {"application/json"},
		"User-Agent":      {"whale"},
	}
	for name, value := range settings.Headers {
		header.Set(name, string(value))
	}
	created := &endpoint{url: string(settings.URL), header: header, client: newHTTPClient()}
	created.alive, created.end = context.WithCancelCause(lifetime)
	return created
}

func (e *endpoint) life() context.Context { return e.alive }

const goodbyeTimeout = 2 * time.Second

func (e *endpoint) close() {
	e.end(errClosed)
	defer e.client.CloseIdleConnections()
	if e.session == "" || errors.Is(context.Cause(e.alive), errSessionExpired) {
		return
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(e.alive), goodbyeTimeout)
	defer cancel()
	if response, err := e.send(ctx, http.MethodDelete, e.headerFor({}), nil); err == nil {
		response.Body.Close()
	}
}

func (e *endpoint) headerFor(asked request) http.Header {
	header := e.header.Clone()
	if asked.version != "" {
		header.Set(versionHeader, string(asked.version))
	}
	if e.session != "" {
		header.Set(sessionHeader, e.session)
	}
	if asked.version == statelessVersion {
		asked.mirror(header)
	}
	return header
}

func (e *endpoint) send(ctx context.Context, method string, header http.Header, body []byte) (*http.Response, error) {
	request, err := http.NewRequestWithContext(ctx, method, e.url, bytes.NewReader(body))
	if err != nil {
		return nil, withoutAddress(err)
	}
	request.Header = header
	response, err := e.client.Do(request)
	if err != nil {
		return nil, withoutAddress(err)
	}
	return response, e.check(response)
}

func withoutAddress(err error) error {
	if failure, found := errors.AsType[*url.Error](err); found {
		return failure.Err
	}
	return err
}
