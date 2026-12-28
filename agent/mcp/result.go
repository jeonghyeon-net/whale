package mcp

import (
	"cmp"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"strings"
)

type callResult struct {
	Type       string         `json:"resultType"`
	Content    []contentPart  `json:"content"`
	Structured jsontext.Value `json:"structuredContent"`
	IsError    bool           `json:"isError"`
}

type contentPart struct {
	Type      string `json:"type"`
	Text      string `json:"text"`
	Name      string `json:"name"`
	URI       string `json:"uri"`
	MediaType string `json:"mimeType"`
	Resource  struct {
		URI       string `json:"uri"`
		Text      string `json:"text"`
		MediaType string `json:"mimeType"`
	} `json:"resource"`
}

func (r callResult) read(toolName string) (string, error) {
	if r.Type != "" && r.Type != "complete" {
		return "", fmt.Errorf("unsupported result type %q: the tool asks for something whale cannot answer", r.Type)
	}
	if r.IsError {
		return "", errors.New(r.text(toolName))
	}
	return r.text(toolName), nil
}

func (r callResult) text(toolName string) string {
	var parts []string
	hasText := false
	for _, part := range r.Content {
		parts = append(parts, part.describe())
		hasText = hasText || part.Text != "" || part.Resource.Text != ""
	}
	if !hasText && len(r.Structured) > 0 {
		parts = append(parts, string(r.Structured))
	}
	return cmp.Or(strings.Join(parts, "\n"), "("+toolName+" returned no model-visible content)")
}

func (p contentPart) describe() string {
	switch p.Type {
	case "text":
		return p.Text
	case "image":
		return "[image unavailable: " + cmp.Or(p.MediaType, "unknown media type") + "]"
	case "audio":
		return "[audio result unsupported: " + cmp.Or(p.MediaType, "unknown media type") + "]"
	case "resource_link":
		return "Resource link: " + p.Name + " (" + p.URI + ")"
	case "resource":
		return cmp.Or(p.Resource.Text, "[embedded resource unsupported: "+p.Resource.URI+" ("+cmp.Or(p.Resource.MediaType, "unknown media type")+")]")
	}
	return "[unsupported MCP content type: " + p.Type + "]"
}
