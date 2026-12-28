package bash

import (
	"context"
	"encoding/json/jsontext"
	"math/rand/v2"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestEveryEndIsToldExactlyOnce(t *testing.T) {
	t.Parallel()
	for range 5 {
		t.Run("read", func(t *testing.T) { testEnds(t, readWhileFinishing) })
		t.Run("move", func(t *testing.T) { testEnds(t, moveWhileFinishing) })
	}
}

func testEnds(t *testing.T, finish func(*testing.T, Tool) (isTold bool)) {
	t.Parallel()
	tool, notices := newTool(t, "/")
	for range 20 {
		wantNoticeUnless(t, finish(t, tool), notices)
	}
	wantNoNotice(t, notices)
}

func wantNoticeUnless(t *testing.T, isTold bool, notices <-chan string) {
	t.Helper()
	if !isTold {
		wantContains(t, <-notices, "completed")
	}
}

func readWhileFinishing(t *testing.T, tool Tool) (isTold bool) {
	id := tool.mustStart(t, "sleep 0.01")
	ctx, cancel := context.WithTimeout(t.Context(), aboutTenMilliseconds())
	defer cancel()
	text, _ := tool.Jobs.Output(ctx, id, aboutTenMilliseconds())
	return strings.Contains(text, "completed")
}

func moveWhileFinishing(t *testing.T, tool Tool) (isTold bool) {
	text := tool.mustRun(t, `{"command": "sleep 0.01", "timeout_ms": 11}`)
	return !strings.Contains(text, "moved to background")
}

func aboutTenMilliseconds() time.Duration {
	return 8*time.Millisecond + rand.N(8*time.Millisecond)
}

func BenchmarkOneCommand(b *testing.B) {
	jobs := jobsFor(make(heard, 200), maxOutputBytes)
	defer jobs.Close()
	for b.Loop() {
		Tool{Directory: "/", Jobs: jobs}.Run(b.Context(), jsontext.Value(`{"command": "true"}`))
	}
}

func BenchmarkFiftyCommands(b *testing.B) {
	jobs := jobsFor(make(heard, 200), maxOutputBytes)
	defer jobs.Close()
	run := func() { Tool{Directory: "/", Jobs: jobs}.Run(b.Context(), jsontext.Value(`{"command": "true"}`)) }
	for b.Loop() {
		var commands sync.WaitGroup
		start50(&commands, run)
		commands.Wait()
	}
}

func start50(commands *sync.WaitGroup, run func()) {
	for range 50 {
		commands.Go(run)
	}
}
