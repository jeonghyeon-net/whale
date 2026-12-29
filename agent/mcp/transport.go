package mcp

import (
	"context"
	"errors"
	"fmt"
)

type transport interface {
	exchange(context.Context, request) (message, error)
	notify(context.Context, request)
	life() context.Context
	close()
}

type transportType string

type place struct {
	directory      string
	maxOutputBytes int
}

func newTransport(lifetime context.Context, settings serverSettings, place place) (transport, error) {
	kind := settings.kind()
	switch {
	case kind == "sse":
		return nil, errors.New(`the deprecated HTTP+SSE transport is not supported; use the streamable HTTP address of the server with "type": "http"`)
	case kind == "stdio" && settings.Command != "":
		return startProcess(lifetime, settings, place)
	case (kind == "http" || kind == "streamable-http") && settings.URL != "":
		return newEndpoint(lifetime, settings), nil
	}
	return nil, fmt.Errorf(`the settings need a "command" or a "url" that fits the transport type %q`, kind)
}

func (s serverSettings) kind() transportType {
	switch {
	case s.Type != "":
		return s.Type
	case s.URL != "":
		return "http"
	}
	return "stdio"
}
