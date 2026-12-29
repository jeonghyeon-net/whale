package sessions

import (
	"cmp"
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/jeonghyeon-net/whale/agent/session"
)

type action string

type arguments struct {
	Action action `json:"action"`
	ID     string `json:"id"`
	Query  string `json:"query"`
	Limit  int    `json:"limit"`
	Offset int    `json:"offset"`
	All    bool   `json:"all"`
}

const (
	defaultSessions = 20
	defaultMessages = 60
)

func (t Tool) Run(ctx context.Context, data jsontext.Value) (string, error) {
	var asked arguments
	if err := json.Unmarshal(data, &asked); err != nil {
		return "", fmt.Errorf("invalid arguments: %w", err)
	}
	if asked.Limit < 0 || asked.Offset < 0 {
		return "", errors.New("limit and offset must not be negative")
	}
	sessions, err := session.Recent(t.Root, math.MaxInt)
	if err != nil {
		return "", err
	}
	text := ""
	switch asked.Action {
	case "list":
		text = t.list(t.inScope(sessions, asked.All), cmp.Or(asked.Limit, defaultSessions), asked.All)
	case "read":
		text, err = t.read(ctx, sessions, asked)
	case "search":
		text, err = t.search(ctx, t.inScope(sessions, asked.All), asked)
	default:
		err = errors.New("action must be list, read, or search")
	}
	return t.fit(text), err
}

func (t Tool) inScope(sessions []session.Overview, isEverywhere bool) []session.Overview {
	return slices.DeleteFunc(sessions, func(one session.Overview) bool { return !isEverywhere && one.Directory != t.Directory })
}

func (t Tool) list(sessions []session.Overview, limit int, isEverywhere bool) string {
	var lines []string
	for _, one := range sessions[:min(limit, len(sessions))] {
		lines = append(lines, "- "+t.describe(one)+t.place(one, isEverywhere))
	}
	if len(lines) < len(sessions) {
		lines = append(lines, fmt.Sprintf("[%d older sessions; use a larger limit to see them]", len(sessions)-len(lines)))
	}
	return cmp.Or(strings.Join(lines, "\n"), "There are no sessions.")
}

func (t Tool) place(one session.Overview, isEverywhere bool) (place string) {
	if isEverywhere {
		place = " · " + one.Directory
	}
	if one.Path == t.Current.SessionPath() {
		place += " · current"
	}
	return place
}

func (t Tool) describe(one session.Overview) string {
	name := cmp.Or(shorten(one.Name(), 80), "(untitled)")
	return session.ID(one.Path) + " · " + name + " · " + one.LastUsed.In(t.Location).Format("2006-01-02 15:04")
}

func (t Tool) fit(text string) string {
	if len(text) <= t.MaxOutputBytes {
		return text
	}
	return strings.ToValidUTF8(text[:t.MaxOutputBytes], "") + "\n[there is more; use a smaller limit]"
}

func shorten(text string, letters int) string {
	text = strings.Join(strings.Fields(text), " ")
	if all := []rune(text); len(all) > letters {
		return string(all[:letters]) + "…"
	}
	return text
}
