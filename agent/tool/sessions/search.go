package sessions

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"sync"

	"github.com/jeonghyeon-net/whale/agent/session"
)

const (
	shownBefore = 70
	shownAfter  = 90
)

func (t Tool) search(ctx context.Context, sessions []session.Overview, asked arguments) (string, error) {
	query := strings.TrimSpace(asked.Query)
	if query == "" {
		return "", errors.New("query is required for search")
	}
	pattern := regexp.MustCompile(`(?i)` + regexp.QuoteMeta(query))
	limit := cmp.Or(asked.Limit, defaultSessions)
	matches := slices.Concat(t.matchesInEach(ctx, sessions, pattern, limit)...)
	if len(matches) > limit {
		matches = append(matches[:limit], "[there are more matches; use a larger limit or a narrower query]")
	}
	return cmp.Or(strings.Join(matches, "\n"), "No session mentions "+query+"."), ctx.Err()
}

func (t Tool) matchesInEach(ctx context.Context, sessions []session.Overview, pattern *regexp.Regexp, limit int) [][]string {
	found := make([][]string, len(sessions))
	slots := make(chan struct{}, runtime.GOMAXPROCS(0))
	var searches sync.WaitGroup
	for i, one := range sessions {
		slots <- struct{}{}
		searches.Go(func() { found[i] = t.matchesIn(ctx, one, pattern, limit, slots) })
	}
	searches.Wait()
	return found
}

func (t Tool) matchesIn(ctx context.Context, one session.Overview, pattern *regexp.Regexp, limit int, slots <-chan struct{}) []string {
	defer func() { <-slots }()
	var matches []string
	index := 0
	session.Transcript(one.Path)(func(said session.Said, err error) bool {
		matches = append(matches, t.matchIn(one, index, said, pattern)...)
		index++
		return err == nil && ctx.Err() == nil && len(matches) <= limit
	})
	return matches
}

func (t Tool) matchIn(one session.Overview, index int, said session.Said, pattern *regexp.Regexp) []string {
	text := searchedText(said)
	at := pattern.FindStringIndex(text)
	if at == nil {
		return nil
	}
	return {fmt.Sprintf("- %s · [%d] %s: %s", t.describe(one), index, said.Speaker, around(text, at[0], at[1]))}
}

func searchedText(said session.Said) string {
	parts := []string{said.Text}
	for _, call := range said.ToolCalls {
		parts = append(parts, string(call.Name)+" "+string(call.Arguments))
	}
	return strings.Join(parts, "\n")
}

func around(text string, start, end int) string {
	before, after := []rune(text[:start]), []rune(text[end:])
	from, until := max(0, len(before)-shownBefore), min(len(after), shownAfter)
	shown := string(before[from:]) + text[start:end] + string(after[:until])
	if from > 0 {
		shown = "…" + shown
	}
	if until < len(after) {
		shown += "…"
	}
	return strings.Join(strings.Fields(shown), " ")
}
