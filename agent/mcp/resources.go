package mcp

import (
	"context"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"slices"
	"strings"
)

type resourcePage struct {
	Resources  jsontext.Value `json:"resources,omitzero"`
	Templates  jsontext.Value `json:"resourceTemplates,omitzero"`
	NextCursor *cursor        `json:"nextCursor,omitzero"`
}

type resourceContents struct {
	Contents []resourceContent `json:"contents"`
}

type resourceContent struct {
	URI  string `json:"uri"`
	Text string `json:"text"`
	Blob string `json:"blob"`
}

func (s *Servers) HasResources() bool { return len(s.withResources) > 0 }

func (s *Servers) ListResources(ctx context.Context, server, page string) (string, error) {
	return s.listPage(ctx, serverName(server), methodListResources, cursor(page))
}

func (s *Servers) ListResourceTemplates(ctx context.Context, server, page string) (string, error) {
	return s.listPage(ctx, serverName(server), methodListTemplates, cursor(page))
}

func (s *Servers) listPage(ctx context.Context, name serverName, list method, page cursor) (string, error) {
	server, err := s.findWithResources(name)
	if err != nil {
		return "", err
	}
	question := request{Method: list}
	if page != "" {
		question.Params.Cursor = &page
	}
	found, err := server.ask[resourcePage](ctx, question)
	if err != nil {
		return "", errors.New(limitText(err.Error(), s.maxOutputBytes))
	}
	return limitText(string(encode(found)), s.maxOutputBytes), nil
}

func (s *Servers) ReadResource(ctx context.Context, name, uri string) (string, error) {
	server, err := s.findWithResources(serverName(name))
	if err != nil {
		return "", err
	}
	found, err := server.ask[resourceContents](ctx, {Method: methodReadResource, Params: {URI: uri}})
	if err != nil {
		return "", errors.New(limitText(err.Error(), s.maxOutputBytes))
	}
	return limitText(found.text(), s.maxOutputBytes), nil
}

func (s *Servers) findWithResources(name serverName) (*server, error) {
	if !slices.Contains(s.withResources, name) {
		return nil, fmt.Errorf("no MCP server %q with resources; use one of %q", name, s.withResources)
	}
	index := slices.IndexFunc(s.servers, func(one *server) bool { return one.name == name })
	return s.servers[index], nil
}

func (r resourceContents) text() string {
	var parts []string
	for _, content := range r.Contents {
		parts = append(parts, content.URI+"\n"+content.describe())
	}
	return strings.Join(parts, "\n\n")
}

func (r resourceContent) describe() string {
	if r.Blob != "" {
		return fmt.Sprintf("[binary resource: %d base64 characters]", len(r.Blob))
	}
	return r.Text
}
