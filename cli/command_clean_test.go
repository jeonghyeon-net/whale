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
	wantCleaned(t, c, "here 2", "Cleaned 1 old session across 1 directory (in this directory, keeping the newest 2).", 4)
	wantCleaned(t, c, "", "Cleaned 3 old sessions across 2 directories (overall, keeping the newest 1).", 1)
	wantCleaned(t, c, "", "No old sessions to clean (overall, keeping the newest 1).", 1)
	for _, argument := range []string{"0", "x", "here x", "1 2"} {
		wantCleaned(t, c, argument, "say how many recent sessions to keep", 1)
	}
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
