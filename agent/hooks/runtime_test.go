package hooks

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
	"unicode/utf8"
)

func configured(t *testing.T, rules ...rule) *Runner {
	t.Helper()
	data, err := json.Marshal(rules)
	if err != nil {
		t.Fatal(err)
	}
	r, err := parse(strings.NewReader(string(data)), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(r.Close)
	return r
}

func TestChainedResponses(t *testing.T) {
	r := configured(t,
		{Event: PreToolUse, Command: `echo '{"decision":"block"}'`},
		{Event: PreToolUse, JSON: true, Command: `echo '{"updatedInput":{"new":1},"additionalContext":"one"}'`},
		{Event: PreToolUse, JSON: true, Command: `cat > next; echo '{"updatedInput":{"last":2},"additionalContext":"two"}'`})
	p := Payload{Event: PreToolUse, Tool: "write", Input: jsontext.Value(`{"old":0}`)}
	got, err := r.Apply(t.Context(), p)
	if err != nil {
		t.Fatal(err)
	}
	if string(got.UpdatedInput) != `{"last":2}` || got.AdditionalContext != "one\ntwo" {
		t.Fatalf("unexpected result: %+v", got)
	}
	data, err := os.ReadFile(filepath.Join(r.cwd, "next"))
	if err != nil {
		t.Fatal(err)
	}
	var next Payload
	if err := json.Unmarshal(data, &next); err != nil {
		t.Fatal(err)
	}
	if string(next.Input) != `{"new":1}` || string(p.Input) != `{"old":0}` {
		t.Fatalf("invalid chain %s, original %s", next.Input, p.Input)
	}
}

func TestResponseBlockAndLimits(t *testing.T) {
	for _, tc := range []struct{ name, command, reason string }{
		{"block", `printf '%s' '{"decision":"block","reason":"denied\u001b\n"}'`, "blocked: denied"},
		{"output", `yes x | head -c 1000000`, "64 KiB"},
		{"context", `printf '{"additionalContext":"%017000d"}' 0`, "16 KiB"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := configured(t, {Event: PreToolUse, JSON: true, Command: tc.command}, {Event: PreToolUse, Command: "touch never"})
			got, err := r.Apply(t.Context(), Payload{Event: PreToolUse})
			if err == nil || !strings.Contains(err.Error(), tc.reason) || strings.ContainsAny(err.Error(), "\x1b\n") || got.UpdatedInput != nil || got.AdditionalContext != "" {
				t.Fatalf("got %+v, %v", got, err)
			}
			if _, err := os.Stat(filepath.Join(r.cwd, "never")); !errors.Is(err, os.ErrNotExist) {
				t.Fatal("executed after decision failure")
			}
		})
	}
}

func TestInvalidResponsesAndModes(t *testing.T) {
	for _, tc := range []struct {
		event Event
		data  string
	}{
		{PreToolUse, ""}, {PreToolUse, `null`}, {PreToolUse, `{"updatedInput":null}`}, {PreToolUse, `{"updatedInput":false}`},
		{PreToolUse, `{"decision":null}`}, {PreToolUse, `{"decision":""}`},
		{PreToolUse, `{"decision":"other"}`}, {PreToolUse, `{"additionalContent":"typo"}`}, {PreToolUse, `{"decision":"block","decision":""}`},
		{PostToolUse, `{"decision":"block"}`}, {UserPromptSubmit, `{"updatedInput":{}}`},
	} {
		if _, err := (rule{Event: tc.event}).decode(jsontext.Value(tc.data)); err == nil {
			t.Errorf("%s accepted %q", tc.event, tc.data)
		}
	}
	for _, h := range []rule{{Event: PreToolUse, Async: true}, {Event: SessionStart, Async: true}, {Event: UserPromptSubmit, Async: true}, {Event: Stop, JSON: true}, {Event: PostToolUse, Async: true, JSON: true}} {
		h.Command = "true"
		if h.prepare() == nil {
			t.Errorf("invalid mode: %+v", h)
		}
	}
}

func TestPayloadLimits(t *testing.T) {
	r := configured(t, {Event: UserPromptSubmit, Command: "exit 2"}, {Event: Notification, Command: "cat > notice"})
	if err := r.Run(t.Context(), Payload{Event: UserPromptSubmit, Prompt: strings.Repeat("x", (1<<20)+1)}); err == nil || !strings.Contains(err.Error(), "1 MiB") {
		t.Fatalf("got %v", err)
	}
	if err := r.Run(t.Context(), Payload{Event: Notification, Reason: strings.Repeat("고래", 20000)}); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(r.cwd, "notice"))
	if err != nil {
		t.Fatal(err)
	}
	var got Payload
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	if !got.Truncated || !utf8.ValidString(got.Reason) || len(got.Reason) != (64<<10)-1 {
		t.Fatalf("truncated=%v, size=%d", got.Truncated, len(got.Reason))
	}
}

func TestAsyncSaturationAndShutdown(t *testing.T) {
	r := configured(t, {Event: Stop, Async: true, Command: "sleep 10", Timeout: 20})
	var drops atomic.Int64
	r.SetWarning(func(err error) {
		if strings.Contains(err.Error(), "busy") {
			drops.Add(1)
		}
	})
	started := time.Now()
	for range 16 {
		if err := r.Run(t.Context(), Payload{Event: Stop}); err != nil {
			t.Fatal(err)
		}
	}
	if drops.Load() != 1 {
		t.Fatalf("%d warnings", drops.Load())
	}
	var group sync.WaitGroup
	for range 4 {
		group.Go(r.Close)
	}
	group.Wait()
	if time.Since(started) > 3*time.Second {
		t.Fatal("async observers blocked shutdown")
	}
	r.async.mu.Lock()
	defer r.async.mu.Unlock()
	if r.async.active != 0 {
		t.Fatalf("%d observers left", r.async.active)
	}
}

func TestAsyncOutlivesTurnAndReportsErrors(t *testing.T) {
	r := configured(t, {Event: SessionEnd, Async: true, Command: "echo failed >&2; exit 1"})
	warnings := make(chan error, 1)
	r.SetWarning(func(err error) { warnings <- err })
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	if err := r.Run(ctx, Payload{Event: SessionEnd}); err != nil {
		t.Fatal(err)
	}
	cancel()
	r.Close()
	select {
	case err := <-warnings:
		if !strings.Contains(err.Error(), "failed") {
			t.Fatal(err)
		}
	default:
		t.Fatal("missing warning")
	}
}
