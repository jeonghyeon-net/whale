package sessions

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"math"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jeonghyeon-net/whale/agent/session"
)

type Tool struct {
	Home           string
	Directory      string
	Current        func() string
	MaxOutputBytes int
	Location       *time.Location
}

func (Tool) Name() string               { return "sessions" }
func (Tool) Description() string        { return description }
func (Tool) Parameters() jsontext.Value { return jsontext.Value(parameters) }
func (Tool) Parallel() bool             { return true }

const description = "List, read, or search earlier whale sessions. Use list to find prior conversations and their titles, read to view a session transcript by id, and search to find past discussions. Use this instead of reading raw session files with bash or read."

const parameters = `{
	"type": "object",
	"properties": {
		"action": {"type": "string", "enum": ["list", "read", "search"], "description": "list sessions, read one transcript, or search transcripts"},
		"id": {"type": "string", "description": "Session id (or unique prefix) for read."},
		"query": {"type": "string", "description": "Case-insensitive text to search for in session transcripts."},
		"limit": {"type": "integer", "minimum": 1, "description": "Maximum sessions/matches for list/search (default 20), or entries for read (default 60)."},
		"offset": {"type": "integer", "minimum": 0, "description": "0-based entry offset for read pagination."},
		"all": {"type": "boolean", "description": "For list/search, include sessions from every directory instead of only the current directory."}
	},
	"required": ["action"]
}`

type arguments struct {
	Action string `json:"action"`
	ID     string `json:"id"`
	Query  string `json:"query"`
	Limit  int    `json:"limit"`
	Offset int    `json:"offset"`
	All    bool   `json:"all"`
}

func sessionTime(when time.Time, location *time.Location) string {
	if location == nil {
		location = time.Local
	}
	return when.In(location).Format("2006-01-02 15:04")
}

func (t Tool) root() string {
	return filepath.Join(t.Home, ".whale", "sessions")
}

func (t Tool) Run(ctx context.Context, data jsontext.Value) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	var args arguments
	if err := json.Unmarshal(data, &args); err != nil {
		return "", fmt.Errorf("invalid arguments: %w", err)
	}
	if args.Limit < 0 || args.Offset < 0 {
		return "", fmt.Errorf("limit and offset must not be negative")
	}
	var output string
	var err error
	switch args.Action {
	case "list":
		output, err = t.list(args)
	case "read":
		output, err = t.read(args)
	case "search":
		output, err = t.search(args)
	default:
		return "", fmt.Errorf("action must be list, read, or search")
	}
	if err != nil {
		return "", err
	}
	return t.limitOutput(output), nil
}

func (t Tool) list(args arguments) (string, error) {
	all, err := session.Recent(t.root(), math.MaxInt)
	if err != nil {
		return "", err
	}
	limit := args.Limit
	if limit == 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	current := ""
	if t.Current != nil {
		current = t.Current()
	}
	var lines []string
	for _, one := range all {
		if !args.All && t.Directory != "" && one.Directory != t.Directory {
			continue
		}
		title := one.Title
		if title == "" {
			title = oneLine(one.FirstMessage, 72)
		}
		if title == "" {
			title = "(untitled)"
		}
		line := fmt.Sprintf("- %s · %s · %s", session.SessionID(one.Path), title, sessionTime(one.LastUsed, t.Location))
		if args.All {
			line += " · " + one.Directory
		}
		if one.Path == current {
			line += " · current"
		}
		lines = append(lines, line)
		if len(lines) == limit {
			break
		}
	}
	if len(lines) == 0 {
		return "No sessions found in this directory.", nil
	}
	return strings.Join(lines, "\n"), nil
}

func (t Tool) read(args arguments) (string, error) {
	one, err := t.resolve(args.ID)
	if err != nil {
		return "", err
	}
	entries, err := session.Transcript(one.Path)
	if err != nil {
		return "", err
	}
	limit := args.Limit
	if limit == 0 {
		limit = 60
	}
	if limit > 200 {
		limit = 200
	}
	start := min(args.Offset, len(entries))
	end := min(start+limit, len(entries))
	title := one.Title
	if title == "" {
		title = oneLine(one.FirstMessage, 80)
	}
	var out strings.Builder
	fmt.Fprintf(&out, "Session %s\n", session.SessionID(one.Path))
	if title != "" {
		fmt.Fprintf(&out, "Title: %s\n", title)
	}
	fmt.Fprintf(&out, "Directory: %s\n", one.Directory)
	if len(entries) == 0 {
		out.WriteString("No messages yet.")
		return out.String(), nil
	}
	fmt.Fprintf(&out, "Entries: %d (showing %d-%d)\n", len(entries), start+1, end)
	for index := start; index < end; index++ {
		entry := entries[index]
		switch entry.Role {
		case "user":
			fmt.Fprintf(&out, "\n[%d] User:\n%s\n", index, entry.Text)
		case "assistant":
			fmt.Fprintf(&out, "\n[%d] Assistant:\n", index)
			if strings.TrimSpace(entry.Text) != "" {
				out.WriteString(entry.Text + "\n")
			}
			for _, call := range entry.ToolCalls {
				fmt.Fprintf(&out, "  → %s %s\n", call.Name, oneLine(call.Arguments, 240))
			}
		case "tool":
			fmt.Fprintf(&out, "\n[%d] Tool result:\n%s\n", index, truncateRunes(entry.Text, 600))
		}
	}
	if end < len(entries) {
		fmt.Fprintf(&out, "\n… %d more entries; call read with offset=%d.\n", len(entries)-end, end)
	}
	return strings.TrimRight(out.String(), "\n"), nil
}

func (t Tool) search(args arguments) (string, error) {
	query := strings.ToLower(strings.TrimSpace(args.Query))
	if query == "" {
		return "", fmt.Errorf("query is required for search")
	}
	all, err := session.Recent(t.root(), math.MaxInt)
	if err != nil {
		return "", err
	}
	limit := args.Limit
	if limit == 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	var matches []string
	for _, one := range all {
		if !args.All && t.Directory != "" && one.Directory != t.Directory {
			continue
		}
		entries, err := session.Transcript(one.Path)
		if err != nil {
			continue
		}
		title := one.Title
		if title == "" {
			title = oneLine(one.FirstMessage, 60)
		}
		for index, entry := range entries {
			haystack := entry.Text
			for _, call := range entry.ToolCalls {
				haystack += "\n" + call.Name + " " + call.Arguments
			}
			lower := strings.ToLower(haystack)
			at := strings.Index(lower, query)
			if at < 0 {
				continue
			}
			role := entry.Role
			matches = append(matches, fmt.Sprintf("- %s · %s · [%d %s]\n  %s", session.SessionID(one.Path), title, index, role, snippet(haystack, strings.ToLower(args.Query))))
			if len(matches) == limit {
				return strings.Join(matches, "\n"), nil
			}
		}
	}
	if len(matches) == 0 {
		return "No session messages match " + strings.TrimSpace(args.Query) + ".", nil
	}
	return strings.Join(matches, "\n"), nil
}

func (t Tool) resolve(raw string) (session.Overview, error) {
	id := strings.TrimSpace(raw)
	if id == "" {
		return session.Overview{}, fmt.Errorf("id is required for read")
	}
	all, err := session.Recent(t.root(), math.MaxInt)
	if err != nil {
		return session.Overview{}, err
	}
	var exact, prefixed []session.Overview
	for _, one := range all {
		sid := session.SessionID(one.Path)
		switch {
		case sid == id:
			exact = append(exact, one)
		case strings.HasPrefix(sid, id):
			prefixed = append(prefixed, one)
		}
	}
	if len(exact) == 1 {
		return exact[0], nil
	}
	if len(prefixed) == 1 {
		return prefixed[0], nil
	}
	if len(prefixed) > 1 {
		var ids []string
		for _, one := range prefixed {
			ids = append(ids, session.SessionID(one.Path))
		}
		return session.Overview{}, fmt.Errorf("session id %q is ambiguous: %s", id, strings.Join(ids, ", "))
	}
	return session.Overview{}, fmt.Errorf("no session with id %q", id)
}

func (t Tool) limitOutput(text string) string {
	if t.MaxOutputBytes <= 0 || len(text) <= t.MaxOutputBytes {
		return text
	}
	cut := t.MaxOutputBytes
	for cut > 0 && !utf8.RuneStart(text[cut]) {
		cut--
	}
	if cut == 0 {
		return "… (output cut)"
	}
	return text[:cut] + "\n… (output cut)"
}

func oneLine(text string, limit int) string {
	return truncateRunes(strings.Join(strings.Fields(text), " "), limit)
}

func truncateRunes(text string, limit int) string {
	if utf8.RuneCountInString(text) <= limit {
		return text
	}
	runes := []rune(text)
	return string(runes[:limit]) + "…"
}

func snippet(text, query string) string {
	lower := strings.ToLower(text)
	at := strings.Index(lower, query)
	if at < 0 {
		return ""
	}
	runeAt := utf8.RuneCountInString(lower[:at])
	queryRunes := utf8.RuneCountInString(query)
	runes := []rune(text)
	runeAt = min(runeAt, len(runes))
	start := max(0, runeAt-70)
	end := min(len(runes), runeAt+queryRunes+90)
	part := strings.Join(strings.Fields(string(runes[start:end])), " ")
	if start > 0 {
		part = "…" + part
	}
	if end < len(runes) {
		part += "…"
	}
	return part
}
