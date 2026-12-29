package sessions

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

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
	var text strings.Builder
	fmt.Fprintf(&text, "Session %s\nDirectory: %s\n", t.describe(one), one.Directory)
	index, end := 0, asked.Offset+cmp.Or(asked.Limit, defaultMessages)
	for said, problem := range session.Transcript(one.Path) {
		err = cmp.Or(err, problem, ctx.Err())
		text.WriteString(shownIf(index >= asked.Offset && index < end, index, said))
		index++
	}
	if end < index {
		fmt.Fprintf(&text, "\n[%d more messages; continue with offset %d]", index-end, end)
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

func shownIf(isWanted bool, index int, said session.Said) string {
	if !isWanted {
		return ""
	}
	return fmt.Sprintf("\n[%d] %s\n", index, describeSaid(said))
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
