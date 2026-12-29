package mcp

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync"
)

type Servers struct {
	servers        []*server
	tools          []*Tool
	instructions   []string
	withResources  []serverName
	problems       []error
	maxOutputBytes int
}

func Open(ctx context.Context, directory string, maxOutputBytes int, paths ...string) *Servers {
	opened := &Servers{maxOutputBytes: maxOutputBytes}
	settings := opened.readSettings(paths)
	for _, name := range slices.Sorted(maps.Keys(settings)) {
		opened.add(ctx, name, settings[name], {directory: directory, maxOutputBytes: maxOutputBytes})
	}
	opened.start(ctx)
	return opened
}

func (s *Servers) LimitedTo(maxOutputBytes int) *Servers {
	limited := *s
	limited.maxOutputBytes, limited.tools = maxOutputBytes, nil
	for _, one := range s.tools {
		tool := *one
		tool.maxOutputBytes = maxOutputBytes
		limited.tools = append(limited.tools, &tool)
	}
	return &limited
}

func (s *Servers) Tools() []*Tool    { return s.tools }
func (s *Servers) Problems() []error { return s.problems }

func (s *Servers) Instructions(maxBytes int) string {
	parts := s.instructions
	if s.HasResources() {
		parts = append(slices.Clip(parts), fmt.Sprintf("## MCP resource servers\n\nUse list_mcp_resources, list_mcp_resource_templates, or read_mcp_resource with one of these names as the server argument: %q.", s.withResources))
	}
	return limitText(strings.Join(parts, "\n\n"), maxBytes)
}

func (s *Servers) Close() {
	var closing sync.WaitGroup
	for _, server := range s.servers {
		closing.Go(server.close)
	}
	closing.Wait()
}
