package hooks

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestConcurrentHookCancellation(t *testing.T) {
	dir := t.TempDir()
	r, err := parse(strings.NewReader(`[{"event":"PreToolUse","command":"printf x >> calls"}]`), dir)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	canceled, stop := context.WithCancel(ctx)
	stop()
	const count = 96
	var group sync.WaitGroup
	start := make(chan struct{})
	for i := range count {
		group.Go(func() {
			<-start
			active := ctx
			var want error
			if i%4 == 0 {
				active, want = canceled, context.Canceled
			}
			if err := r.Run(active, Payload{Event: PreToolUse, Tool: "bash"}); !errors.Is(err, want) {
				t.Errorf("event %d: %v, want %v", i, err, want)
			}
		})
	}
	close(start)
	group.Wait()
	data, err := os.ReadFile(filepath.Join(dir, "calls"))
	if err != nil || len(data) != count*3/4 {
		t.Fatalf("%d commands ran, want %d; %v", len(data), count*3/4, err)
	}
}

func BenchmarkHookExecution(b *testing.B) {
	r, err := parse(strings.NewReader(`[{"event":"Stop","command":"cat >/dev/null"}]`), b.TempDir())
	if err != nil {
		b.Fatal(err)
	}
	defer r.Close()
	for _, tc := range []struct{ name, text string }{{"short", "done"}, {"large", strings.Repeat("고래", 1<<17)}} {
		b.Run(tc.name, func(b *testing.B) {
			p := Payload{Event: Stop, Answer: tc.text}
			ctx := b.Context()
			b.ReportAllocs()
			for b.Loop() {
				if err := r.Run(ctx, p); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

type resources struct {
	heap            uint64
	goroutines, fds int
}

func sample(t *testing.T) resources {
	t.Helper()
	// A second collection drops sync.Pool's victim cache too.
	runtime.GC()
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	files, err := os.ReadDir("/dev/fd")
	if err != nil {
		t.Fatal(err)
	}
	return resources{m.HeapAlloc, runtime.NumGoroutine(), len(files)}
}

func TestHookSoak(t *testing.T) {
	raw := os.Getenv("WHALE_HOOK_SOAK")
	if raw == "" {
		t.Skip("set WHALE_HOOK_SOAK=2m to exercise real hook processes")
	}
	duration, err := time.ParseDuration(raw)
	if err != nil || duration < time.Second {
		t.Fatal("expected WHALE_HOOK_SOAK duration >= 1s")
	}
	dir := t.TempDir()
	r, err := parse(strings.NewReader(`[
		{"event":"Stop","command":"cat >/dev/null && printf x >> finished","async":true},
		{"event":"Stop","command":"cat >/dev/null"}
	]`), dir)
	if err != nil {
		t.Fatal(err)
	}
	r.SetWarning(func(err error) { t.Errorf("background hook: %v", err) })
	t.Cleanup(r.Close)
	// Sample after the asynchronous commands finish, not during a fork.
	settle := func(count int) {
		t.Helper()
		deadline := time.Now().Add(5 * time.Second)
		for {
			// Writing the marker precedes Wait and closing the command's pipes.
			r.async.mu.Lock()
			idle := r.async.active == 0
			r.async.mu.Unlock()
			info, err := os.Stat(filepath.Join(dir, "finished"))
			if idle && err == nil && info.Size() == int64(count) {
				return
			}
			if time.Now().After(deadline) {
				t.Fatalf("expected %d background completions, got %v (%v)", count, info, err)
			}
			time.Sleep(10 * time.Millisecond)
		}
	}
	msg := strings.Repeat("고래", 1<<17)
	run := func() {
		if err := r.Run(t.Context(), Payload{Event: Stop, Answer: msg}); err != nil {
			t.Fatal(err)
		}
	}
	run()
	settle(1)
	before := sample(t)
	t.Logf("start %+v", before)
	ticker := time.NewTicker(200 * time.Millisecond)
	defer ticker.Stop()
	start := time.Now()
	var count int
	for time.Since(start) < duration {
		<-ticker.C
		run()
		count++
		if count%100 == 0 {
			settle(count + 1)
			t.Logf("%v: %d events %+v", time.Since(start), count, sample(t))
		}
	}
	settle(count + 1)
	after := sample(t)
	runtime.KeepAlive(msg)
	t.Logf("%v: %d events, before=%+v after=%+v", time.Since(start), count, before, after)
	if after.heap > before.heap+(2<<20) || after.goroutines > before.goroutines+2 || after.fds > before.fds+2 {
		t.Fatal("resource growth during hook soak")
	}
}
