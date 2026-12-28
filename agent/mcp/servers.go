package mcp

import (
	"context"
	"maps"
	"slices"
	"strings"
	"sync"
)

type Servers struct {
	servers      []*server
	tools        []*Tool
	instructions []string
	problems     []error
}

func Open(ctx context.Context, directory string, maxOutputBytes int, paths ...string) *Servers {
	opened := &Servers{}
	settings := opened.readSettings(paths)
	for _, name := range slices.Sorted(maps.Keys(settings)) {
		opened.add(ctx, name, settings[name], {directory: directory, maxOutputBytes: maxOutputBytes})
	}
	opened.start(ctx)
	return opened
}

func (s *Servers) Tools() []*Tool    { return s.tools }
func (s *Servers) Problems() []error { return s.problems }

func (s *Servers) Instructions(maxBytes int) string {
	return limitText(strings.Join(s.instructions, "\n\n"), maxBytes)
}

func (s *Servers) Close() {
	var closing sync.WaitGroup
	for _, server := range s.servers {
		closing.Go(server.close)
	}
	closing.Wait()
}
