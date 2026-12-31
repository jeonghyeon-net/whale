package sessions

import (
	"cmp"
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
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
	defaultSessions  = 20
	defaultMessages  = 60
	maxSessions      = 100
	maxMessages      = 200
	maxSearchMatches = 100
)

func (a arguments) validate() error {
	if a.Limit < 0 || a.Offset < 0 {
		return errors.New("limit and offset must not be negative")
	}
	switch a.Action {
	case "list":
	case "read":
		if strings.TrimSpace(a.ID) == "" {
			return errors.New("id is required for read")
		}
	case "search":
		if strings.TrimSpace(a.Query) == "" {
			return errors.New("query is required for search")
		}
	default:
		return errors.New("action must be list, read, or search")
	}
	return nil
}

func (t Tool) Run(ctx context.Context, data jsontext.Value) (string, error) {
	var asked arguments
	if err := json.Unmarshal(data, &asked); err != nil {
		return "", fmt.Errorf("invalid arguments: %w", err)
	}
	if err := asked.validate(); err != nil {
		return "", err
	}
	sessions, err := session.RecentCandidates(t.Root)
	if err != nil {
		return "", err
	}
	text := ""
	switch asked.Action {
	case "list":
		text = t.list(t.inScope(sessions, asked.All), min(cmp.Or(asked.Limit, defaultSessions), maxSessions), asked.All)
	case "read":
		text, err = t.read(ctx, sessions, asked)
	case "search":
		text, err = t.search(ctx, t.inScope(sessions, asked.All), asked)
	}
	return t.fit(text), err
}

func (t Tool) inScope(sessions []session.Overview, isEverywhere bool) []session.Overview {
	return slices.DeleteFunc(sessions, func(one session.Overview) bool { return !isEverywhere && one.Directory != t.Directory })
}

func (t Tool) list(sessions []session.Overview, limit int, isEverywhere bool) string {
	var lines []string
	used := 0
	for used < len(sessions) && len(lines) < limit {
		one := sessions[used]
		used++
		if one.Describe() != nil {
			continue
		}
		lines = append(lines, "- "+t.describe(one)+t.place(one, isEverywhere))
	}
	if used < len(sessions) {
		lines = append(lines, fmt.Sprintf("[%d older sessions; use a larger limit to see them]", len(sessions)-used))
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
	if t.MaxOutputBytes <= 0 || len(text) <= t.MaxOutputBytes {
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
