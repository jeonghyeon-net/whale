package sessions

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/jeonghyeon-net/whale/agent/session"
)

const (
	shownArguments  = 240
	shownToolResult = 600
)

func (t Tool) read(ctx context.Context, sessions []session.Overview, asked arguments) (string, error) {
	one, err := find(sessions, strings.TrimSpace(asked.ID))
	if err != nil {
		return "", err
	}
	if err := one.Describe(); err != nil {
		return "", err
	}
	var text strings.Builder
	fmt.Fprintf(&text, "Session %s\nDirectory: %s\n", t.describe(one), one.Directory)
	limit := min(cmp.Or(asked.Limit, defaultMessages), maxMessages)
	index, end := 0, asked.Offset+limit
	if end < asked.Offset {
		end = math.MaxInt
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	more := false
	for said, problem := range session.Transcript(one.Path) {
		if problem != nil {
			err = errors.Join(err, problem)
			break
		}
		if ctxErr := ctx.Err(); ctxErr != nil {
			err = errors.Join(err, ctxErr)
			break
		}
		if index >= end {
			more = true
			break
		}
		if index >= asked.Offset {
			text.WriteString(t.shownIf(true, index, said))
		}
		index++
	}
	if more {
		fmt.Fprintf(&text, "\n[more messages; continue with offset %d]", end)
	}
	return text.String(), err
}

func find(sessions []session.Overview, id string) (session.Overview, error) {
	if id == "" {
		return {}, errors.New("id is required for read")
	}
	matching := slices.DeleteFunc(sessions, func(one session.Overview) bool { return !strings.HasPrefix(session.ID(one.Path), id) })
	exact := slices.IndexFunc(matching, func(one session.Overview) bool { return session.ID(one.Path) == id })
	switch {
	case exact >= 0:
		return matching[exact], nil
	case len(matching) == 0:
		return {}, fmt.Errorf("there is no session %q", id)
	case len(matching) > 1:
		return {}, fmt.Errorf("%d sessions start with %q; give more of the id", len(matching), id)
	}
	return matching[0], nil
}

func (t Tool) shownIf(isWanted bool, index int, said session.Said) string {
	if !isWanted {
		return ""
	}
	return fmt.Sprintf("\n[%d%s] %s\n", index, t.saidAt(said.Time), describeSaid(said))
}

func (t Tool) saidAt(when time.Time) string {
	if when.IsZero() {
		return ""
	}
	return when.In(t.Location).Format(" · 2006-01-02 15:04")
}

func describeSaid(said session.Said) string {
	text := said.Text
	if said.Speaker == session.ToolSaid && len(text) > shownToolResult {
		text = strings.ToValidUTF8(text[:shownToolResult], "") + "…"
	}
	lines := []string{string(said.Speaker) + ":"}
	if text != "" {
		lines = append(lines, text)
	}
	for _, call := range said.ToolCalls {
		lines = append(lines, "→ "+string(call.Name)+" "+shorten(string(call.Arguments), shownArguments))
	}
	return strings.Join(lines, "\n")
}
