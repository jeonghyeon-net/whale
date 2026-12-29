package mcp

import (
	"context"
	"testing"
	"testing/synctest"
	"time"
)

func TestCancelledCallsDoNotReachProcess(t *testing.T) {
	t.Parallel()
	opened := openFake(t, "")
	tool := opened.find(t, "text.echo")
	current, err := tool.server.connect(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	before := current.lastID.Load()
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	const count = 64
	done := make(chan error, count)
	for range count {
		go func() {
			_, err := tool.Run(ctx, []byte(`{}`))
			done <- err
		}()
	}
	deadline := time.After(5 * time.Second)
	for range count {
		select {
		case err := <-done:
			if err != context.Canceled {
				t.Fatal(err)
			}
		case <-deadline:
			t.Fatal("cancelled calls stalled")
		}
	}
	if sent := current.lastID.Load() - before; sent != 0 {
		t.Fatalf("started %d already cancelled requests", sent)
	}
	wantText(t, opened.mustRun(t, "text.echo", `{"text":"still here"}`), "still here")
}

func TestClosingUninitializedEndpointEndsLifetime(t *testing.T) {
	t.Parallel()
	e := newEndpoint(t.Context(), serverSettings{})
	e.close()
	if cause := context.Cause(e.life()); cause != errClosed {
		t.Fatalf("endpoint lifetime after close: %v", cause)
	}
}

func TestProcessDisconnectReleasesPendingCalls(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		p := &process{questions: map[requestID]question{}, outbox: {filled: make(chan struct{}, 1)}}
		p.alive, p.end = context.WithCancelCause(t.Context())
		defer p.end(nil)
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		const count = 64
		done := make(chan error, count)
		for i := range count {
			call := t.Context()
			if i%2 == 0 {
				call = ctx
			}
			go func() {
				_, err := p.exchange(call, {ID: requestID(i + 1), Method: methodCallTool})
				done <- err
			}()
		}
		synctest.Wait()
		if len(p.questions) != count {
			t.Fatalf("only %d calls registered", len(p.questions))
		}
		cancel()
		synctest.Wait()
		if len(p.questions) != count/2 {
			t.Fatalf("%d pending after cancellation", len(p.questions))
		}
		p.end(errClosed)
		synctest.Wait()
		if len(p.questions) != 0 || len(done) != count {
			t.Fatalf("%d pending, %d returned", len(p.questions), len(done))
		}
		for i := range count {
			want := context.Canceled
			if i >= count/2 {
				want = errClosed
			}
			if got := <-done; got != want {
				t.Fatalf("got %v, want %v", got, want)
			}
		}
	})
}
