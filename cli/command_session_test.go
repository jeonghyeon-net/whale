package main

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/jeonghyeon-net/whale/agent"
	"github.com/jeonghyeon-net/whale/agent/session"
)

func TestCleanSessionsCommand(t *testing.T) {
	home, directory := t.TempDir(), "/work"
	root := filepath.Join(home, ".whale", "sessions")
	for range 3 {
		created, err := session.Create(root, directory, session.Setup{}, session.Options{ContextTokens: 10000, OutputTokens: 1000})
		if err != nil {
			t.Fatal(err)
		}
		if err := created.Append(session.UserMessage{Content: []session.Content{{Text: "question"}}}); err != nil {
			t.Fatal(err)
		}
		created.Close()
	}
	c := &chat{launch: launch{options: agent.Options{Home: home, Directory: directory}, sessionKeep: 1}, feed: newFeed(directory)}
	c.cleanSessions("1")
	lines := visible(c.feed.takeNew(80, false))
	if !strings.Contains(lines, "Cleaned 2 old sessions") {
		t.Fatalf("got %q", lines)
	}
	remaining, err := session.Recent(root, 10)
	if err != nil || len(remaining) != 1 {
		t.Fatalf("remaining %d, err %v", len(remaining), err)
	}
}

func TestCleanHereOnlyCleansCurrentDirectory(t *testing.T) {
	home := t.TempDir()
	root := filepath.Join(home, ".whale", "sessions")
	for _, directory := range []string{"/work", "/other"} {
		for range 2 {
			created, err := session.Create(root, directory, session.Setup{}, session.Options{ContextTokens: 10000, OutputTokens: 1000})
			if err != nil {
				t.Fatal(err)
			}
			if err := created.Append(session.UserMessage{Content: []session.Content{{Text: "question"}}}); err != nil {
				t.Fatal(err)
			}
			created.Close()
		}
	}
	c := &chat{launch: launch{options: agent.Options{Home: home, Directory: "/work"}, sessionKeep: 1}, feed: newFeed("/work")}
	c.cleanSessions("here")
	lines := visible(c.feed.takeNew(80, false))
	if !strings.Contains(lines, "Cleaned 1 old session") {
		t.Fatalf("got %q", lines)
	}
	remaining, err := session.Recent(root, 10)
	if err != nil || len(remaining) != 3 {
		t.Fatalf("remaining %d, err %v", len(remaining), err)
	}
}
