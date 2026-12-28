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

var (
	errOldTransport = errors.New(`the deprecated HTTP+SSE transport is not supported; use the streamable HTTP address of the server with "type": "http"`)
	errNoTarget     = errors.New(`the settings need a "command" or a "url"`)
)

func newTransport(lifetime context.Context, settings serverSettings, place place) (transport, error) {
	switch settings.Type {
	case "http", "streamable-http":
		if settings.URL == "" {
			return nil, fmt.Errorf("transport type %q needs a url", settings.Type)
		}
		return newEndpoint(lifetime, settings), nil
	case "stdio":
		if settings.Command == "" {
			return nil, errors.New(`transport type "stdio" needs a command`)
		}
		return startProcess(lifetime, settings, place)
	case "":
		if settings.URL != "" {
			return newEndpoint(lifetime, settings), nil
		}
		if settings.Command != "" {
			return startProcess(lifetime, settings, place)
		}
		return nil, errNoTarget
	case "sse":
		return nil, errOldTransport
	default:
		return nil, fmt.Errorf("unknown transport type %q", settings.Type)
	}
}
