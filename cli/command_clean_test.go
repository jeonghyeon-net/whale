package main

import (
	"strings"
	"testing"

	"github.com/jeonghyeon-net/whale/agent"
	"github.com/jeonghyeon-net/whale/agent/session"
)

func storeSession(t *testing.T, home, directory string) {
	t.Helper()
	created, err := session.Create(agent.SessionsFolder(home), directory, {}, {ContextTokens: 10_000, OutputTokens: 1_000})
	want(t, err, nil)
	want(t, created.Append(session.UserMessage{Content: {{Text: "question"}}}), nil)
	want(t, created.Close(), nil)
}

func TestOldSessionsAreCleaned(t *testing.T) {
	c := chatIn(t)
	c.launch.sessionKeep = 1
	here := c.launch.options.Directory
	for _, directory := range []string{here, here, here, "/other", "/other"} {
		storeSession(t, c.launch.options.Home, directory)
	}
	wantCleaned(t, c, "here 2", "Deleted 1 old session from 1 directory (keeping the newest 2 in this directory).", 4)
	wantCleaned(t, c, "1", "Deleted 3 old sessions from 2 directories (keeping the newest 1 overall).", 1)
	wantCleaned(t, c, "1", "No old sessions to delete (keeping the newest 1 overall).", 1)
	for _, argument := range []string{"-1", "x", "here x", "here0", "1 2"} {
		wantCleaned(t, c, argument, "say how many recent sessions to keep", 1)
	}
}

func TestCleanDefaultsToAllUnusedSessions(t *testing.T) {
	c := chatIn(t)
	c.launch.sessionKeep = 50
	storeSession(t, c.launch.options.Home, c.launch.options.Directory)
	storeSession(t, c.launch.options.Home, "/other")
	wantCleaned(t, c, "here", "Sessions deleted: 1", 1)
	storeSession(t, c.launch.options.Home, c.launch.options.Directory)
	wantCleaned(t, c, "", "Sessions deleted: 2", 0)
	wantCleaned(t, c, "", "No sessions to delete", 0)
}

func wantCleaned(t *testing.T, c *chat, argument, wanted string, left int) {
	t.Helper()
	c.update(func() { c.cleanSessions(argument) })
	eventually(t, c, func() bool { return c.busy == "" })
	shown := strings.Join(strings.Fields(visible(c.feed.takeNew(80, false))), " ")
	want(t, strings.Contains(shown, wanted), true)
	sessions, err := session.Recent(agent.SessionsFolder(c.launch.options.Home), 10)
	want(t, err, nil)
	want(t, len(sessions), left)
}
