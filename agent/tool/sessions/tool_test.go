package sessions

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jeonghyeon-net/whale/agent/session"
)

func run(t *testing.T, tool Tool, args map[string]any) (string, error) {
	t.Helper()
	data, err := json.Marshal(args)
	if err != nil {
		t.Fatal(err)
	}
	return tool.Run(context.Background(), jsontext.Value(data))
}

func addSession(t *testing.T, home, directory, title, question, answer string) *session.Session {
	t.Helper()
	root := filepath.Join(home, ".whale", "sessions")
	created, err := session.Create(root, directory, session.Setup{}, session.Options{ContextTokens: 10000, OutputTokens: 1000})
	if err != nil {
		t.Fatal(err)
	}
	if err := created.Append(session.UserMessage{Content: []session.Content{{Text: question}}}); err != nil {
		t.Fatal(err)
	}
	if err := created.Append(session.AssistantMessage{Text: answer}); err != nil {
		t.Fatal(err)
	}
	if title != "" {
		if err := created.SetTitle(title); err != nil {
			t.Fatal(err)
		}
	}
	return created
}

func TestSessionsListReadAndSearch(t *testing.T) {
	home := t.TempDir()
	here := addSession(t, home, "/work", "Whale-chan 브랜딩", "브랜딩을 바꿔줘", "네, 귀엽게 바꿨어요.")
	defer here.Close()
	other := addSession(t, home, "/other", "Other project", "다른 프로젝트 질문", "다른 답변")
	defer other.Close()
	forked, err := here.ForkSession(session.Options{ContextTokens: 10000, OutputTokens: 1000})
	if err != nil {
		t.Fatal(err)
	}
	defer forked.Close()

	tool := Tool{Home: home, Directory: "/work", Current: func() string { return here.Path() }, MaxOutputBytes: 20000}
	list, err := run(t, tool, map[string]any{"action": "list"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(list, "Whale-chan 브랜딩") || !strings.Contains(list, "current") || strings.Contains(list, "Other project") {
		t.Fatalf("list output:\n%s", list)
	}
	all, err := run(t, tool, map[string]any{"action": "list", "all": true})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(all, "Other project") || !strings.Contains(all, "/other") {
		t.Fatalf("all list:\n%s", all)
	}
	read, err := run(t, tool, map[string]any{"action": "read", "id": session.SessionID(here.Path())})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(read, "브랜딩을 바꿔줘") || !strings.Contains(read, "귀엽게 바꿨어요") || !strings.Contains(read, "Entries: 2") {
		t.Fatalf("read output:\n%s", read)
	}
	forkRead, err := run(t, tool, map[string]any{"action": "read", "id": session.SessionID(forked.Path())})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(forkRead, "브랜딩을 바꿔줘") || !strings.Contains(forkRead, "귀엽게") {
		t.Fatalf("fork read output:\n%s", forkRead)
	}
	search, err := run(t, tool, map[string]any{"action": "search", "query": "귀엽게"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(search, "Whale-chan 브랜딩") || !strings.Contains(search, "귀엽게") {
		t.Fatalf("search output:\n%s", search)
	}
	none, err := run(t, tool, map[string]any{"action": "search", "query": "없는검색어"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(none, "No session messages match") {
		t.Fatalf("empty search:\n%s", none)
	}
}

func TestSessionsRejectsMissingOrAmbiguousID(t *testing.T) {
	home := t.TempDir()
	first := addSession(t, home, "/work", "one", "q1", "a1")
	defer first.Close()
	second := addSession(t, home, "/work", "two", "q2", "a2")
	defer second.Close()
	tool := Tool{Home: home, Directory: "/work"}
	if _, err := run(t, tool, map[string]any{"action": "read", "id": ""}); err == nil {
		t.Fatal("empty id accepted")
	}
	if _, err := run(t, tool, map[string]any{"action": "read", "id": "no-such-id"}); err == nil {
		t.Fatal("unknown id accepted")
	}
	if _, err := run(t, tool, map[string]any{"action": "read", "id": "0"}); err == nil {
		t.Fatal("ambiguous prefix expected error (or no match)")
	}
}

func TestSessionSearchHandlesUnicodeCaseExpansion(t *testing.T) {
	home := t.TempDir()
	created := addSession(t, home, "/work", "unicode", "ȺȺȺx payload", "ok")
	defer created.Close()
	tool := Tool{Home: home, Directory: "/work", MaxOutputBytes: 20000}
	out, err := run(t, tool, map[string]any{"action": "search", "query": "x"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "unicode") || !strings.Contains(out, "payload") {
		t.Fatalf("search output: %q", out)
	}
}
