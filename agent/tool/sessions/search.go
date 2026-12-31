package sessions

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"regexp"
	"runtime"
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
	limit := min(cmp.Or(asked.Limit, defaultSessions), maxSearchMatches)
	matches, err := t.matchesInEach(ctx, sessions, pattern, limit)
	more := len(matches) > limit
	if more {
		matches = matches[:limit]
	}
	described := make([]bool, len(sessions))
	failed := make([]bool, len(sessions))
	var lines []string
	for _, match := range matches {
		index := match.session
		if !described[index] {
			one := sessions[index]
			if describeErr := one.Describe(); describeErr != nil {
				err = errors.Join(err, describeErr)
				failed[index] = true
			} else {
				sessions[index] = one
			}
			described[index] = true
		}
		if failed[index] {
			continue
		}
		lines = append(lines, fmt.Sprintf("- %s · [%d] %s: %s", t.describe(sessions[index]), match.index, match.speaker, match.excerpt))
	}
	if more {
		lines = append(lines, "[there are more matches; use a larger limit or a narrower query]")
	}
	return cmp.Or(strings.Join(lines, "\n"), "No session mentions "+query+"."), errors.Join(err, ctx.Err())
}

type sessionMatch struct {
	session int
	index   int
	speaker session.Speaker
	excerpt string
}

func (t Tool) matchesInEach(ctx context.Context, sessions []session.Overview, pattern *regexp.Regexp, limit int) ([]sessionMatch, error) {
	cap := limit + 1
	workers := max(1, runtime.GOMAXPROCS(0))
	var all []sessionMatch
	var problems []error
	for next := 0; next < len(sessions) && len(all) < cap; {
		if ctx.Err() != nil {
			break
		}
		wave := min(workers, len(sessions)-next)
		remaining := cap - len(all)
		results := make([][]sessionMatch, wave)
		errs := make([]error, wave)
		var searches sync.WaitGroup
		for i := range wave {
			index := next + i
			searches.Go(func() {
				results[i], errs[i] = t.matchesIn(ctx, index, sessions[index], pattern, remaining)
			})
		}
		searches.Wait()
		next += wave
		for i := range wave {
			if errs[i] != nil {
				problems = append(problems, errs[i])
			}
			for _, match := range results[i] {
				if len(all) >= cap {
					break
				}
				all = append(all, match)
			}
		}
	}
	return all, errors.Join(problems...)
}

func (t Tool) matchesIn(ctx context.Context, sessionIndex int, one session.Overview, pattern *regexp.Regexp, limit int) ([]sessionMatch, error) {
	var matches []sessionMatch
	var problem error
	index := 0
	session.Transcript(one.Path)(func(said session.Said, err error) bool {
		if err != nil {
			problem = err
			return false
		}
		if ctx.Err() != nil {
			return false
		}
		text := searchedText(said)
		if at := pattern.FindStringIndex(text); at != nil {
			matches = append(matches, sessionMatch{
				session: sessionIndex,
				index:   index,
				speaker: said.Speaker,
				excerpt: around(text, at[0], at[1]),
			})
		}
		index++
		return len(matches) < limit
	})
	return matches, problem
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
