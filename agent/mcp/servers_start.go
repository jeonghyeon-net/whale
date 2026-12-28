package mcp

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync"
)

func (s *Servers) readSettings(paths []string) map[serverName]jsontext.Value {
	servers := map[serverName]jsontext.Value{}
	for _, path := range paths {
		file, err := readSettingsFile(path)
		s.note(path, err)
		maps.Copy(servers, file.Servers)
	}
	return servers
}

func (s *Servers) add(ctx context.Context, name serverName, raw jsontext.Value, place place) {
	var settings serverSettings
	err := json.Unmarshal(raw, &settings)
	s.note(name.title(), err)
	if err != nil || settings.IsDisabled {
		return
	}
	for _, reference := range unsetVariables(raw) {
		s.note(name.title(), fmt.Errorf("the environment variable in %s is not set", reference))
	}
	s.servers = append(s.servers, newServer(ctx, name, settings, place))
}

func (s *Servers) start(ctx context.Context) {
	offers := make([]offer, len(s.servers))
	failures := make([]error, len(s.servers))
	var starting sync.WaitGroup
	for i, server := range s.servers {
		starting.Go(func() { offers[i], failures[i] = server.open(ctx) })
	}
	starting.Wait()
	for i, server := range s.servers {
		s.accept(server, offers[i], failures[i])
	}
	slices.SortStableFunc(s.tools, func(a, b *Tool) int { return strings.Compare(a.name, b.name) })
	s.tools = slices.CompactFunc(s.tools, func(a, b *Tool) bool { return a.name == b.name })
}

func (s *Servers) accept(server *server, offer offer, failure error) {
	s.note(server.name.title(), failure)
	if failure != nil {
		server.stop(errClosed)
	}
	for _, definition := range offer.tools {
		s.tools = append(s.tools, newTool(server, definition))
	}
	if offer.hasResources {
		s.withResources = append(s.withResources, server.name)
	}
	if offer.instructions != "" {
		s.instructions = append(s.instructions, "### MCP server: "+string(server.name)+"\n\n"+offer.instructions)
	}
}

func (s *Servers) note(source string, problem error) {
	if problem != nil {
		s.problems = append(s.problems, fmt.Errorf("%s: %w", source, problem))
	}
}

func (n serverName) title() string { return fmt.Sprintf("MCP server %q", string(n)) }
