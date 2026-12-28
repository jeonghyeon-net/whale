package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jeonghyeon-net/whale/agent"
	"github.com/jeonghyeon-net/whale/agent/loop"
	"github.com/jeonghyeon-net/whale/agent/session"
)

func TestShortSessionNameUsesRandomSuffix(t *testing.T) {
	first := "019a2bcb-0f21-768f-98bc-d337ebfde9cb"
	second := "019a2bcc-0000-7000-8000-111122223333"
	if got := shortSessionName(first); got != "d337ebfde9cb" {
		t.Fatalf("got %q", got)
	}
	if shortSessionName(first) == shortSessionName(second) {
		t.Fatal("different sessions shared the same short name")
	}
}

type forkTestProvider struct{ model loop.Model }

func (p forkTestProvider) Models(context.Context) ([]session.ModelID, error) {
	return []session.ModelID{"fake"}, nil
}

func (p forkTestProvider) Model(context.Context, loop.ModelChoice) (loop.Model, error) {
	return p.model, nil
}

func (forkTestProvider) Usage(context.Context) []loop.AccountUsage { return nil }

type forkTestModel struct{}

func (forkTestModel) ContextTokens() int     { return 100_000 }
func (forkTestModel) OutputTokens() int      { return 10_000 }
func (forkTestModel) Efforts() []loop.Effort { return nil }
func (forkTestModel) ReadsImages() bool      { return false }

func (forkTestModel) Reply(_ context.Context, request loop.Request) (loop.Reply, error) {
	last := ""
	for i := len(request.Context.Messages) - 1; i >= 0; i-- {
		switch message := request.Context.Messages[i].(type) {
		case session.UserMessage:
			last = message.Content[0].Text
		case session.ToolResult:
			last = message.Content[0].Text
		case session.AssistantMessage:
			last = message.Text
		}
		if !strings.Contains(last, "The time is now") {
			break
		}
	}
	switch {
	case strings.Contains(last, "start background"):
		return loop.Reply{Message: session.AssistantMessage{Model: "fake", ToolCalls: []session.ToolCall{{
			ID: "call-1", Name: "bash",
			Arguments: session.EncodedJSON(`{"command":"sleep 0.15; echo BG_FORK_OK","run_in_background":true}`),
		}}}}, nil
	case strings.Contains(last, "started background job"):
		return loop.Reply{Message: session.AssistantMessage{Model: "fake", Text: "waiting for background job"}}, nil
	default:
		return loop.Reply{Message: session.AssistantMessage{Model: "fake", Text: "BG_FORK_DONE"}}, nil
	}
}

func TestForkSessionKeepsRunningUntilBackgroundJobFinishes(t *testing.T) {
	home, directory := t.TempDir(), t.TempDir()
	options := agent.Options{
		Home: home, Directory: directory,
		Providers: map[loop.ProviderName]loop.Provider{"test": forkTestProvider{model: forkTestModel{}}},
		Route:     agent.Route{Provider: "test", Model: "fake"},
		Show:      func(agent.Name, loop.Event) {},
	}
	lead, err := agent.Start(t.Context(), options)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { lead.Close() })
	chat := &chat{launch: launch{options: options}, feed: newFeed(directory), changed: make(chan struct{}, 1), lead: lead}
	t.Cleanup(func() {
		chat.mutex.Lock()
		chat.isClosed = true
		for _, cancel := range chat.cancelForks {
			cancel()
		}
		chat.mutex.Unlock()
		chat.forks.Wait()
	})
	chat.update(func() { chat.forkSession("start background job") })
	started := time.Now()
	done := make(chan struct{})
	go func() {
		chat.forks.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("fork did not finish after its background job")
	}
	foundChild := false
	err = filepath.WalkDir(filepath.Join(home, ".whale", "sessions"), func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil || entry.IsDir() || !strings.HasSuffix(path, ".jsonl") {
			return walkErr
		}
		data, readErr := os.ReadFile(path)
		if readErr == nil && strings.Contains(string(data), "BG_FORK_DONE") {
			foundChild = true
		}
		return nil
	})
	if err != nil || !foundChild {
		t.Fatalf("background result missing from forked session: %v", err)
	}
	var childLog string
	_ = filepath.WalkDir(filepath.Join(home, ".whale", "sessions"), func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr == nil && !entry.IsDir() && strings.HasSuffix(path, ".jsonl") {
			data, _ := os.ReadFile(path)
			if strings.Contains(string(data), "BG_FORK_DONE") {
				childLog = string(data)
			}
		}
		return nil
	})
	if time.Since(started) < 100*time.Millisecond {
		t.Fatalf("the fork finished in %s without waiting for the background job:\n%s", time.Since(started), childLog)
	}
	if !strings.Contains(childLog, "started background job") || !strings.Contains(childLog, "BG_FORK_OK") {
		t.Fatalf("background job did not run in the fork:\n%s", childLog)
	}
}
