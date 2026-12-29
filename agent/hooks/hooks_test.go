package hooks

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestInvalidSettings(t *testing.T) {
	for _, s := range []string{`null`, `{}`, `[{"event":"Other","command":"true"}]`, `[{"event":"Stop","command":""}]`, `[{"event":"Stop","command":"true","timeout_seconds":61}]`, `[{"event":"Stop","command":"true","typo":1}]`, `[{"event":"PreToolUse","matcher":"[","command":"true"}]`, strings.Repeat(" ", 256<<10) + "[]"} {
		if _, err := parse(strings.NewReader(s), "."); err == nil {
			t.Fatalf("accepted %.80s", s)
		}
	}
}

const config = `[{"event":"PreToolUse","matcher":"bash|write","command":"exit 2"}]`

func TestSlotsRespectCancellation(t *testing.T) {
	r, err := parse(strings.NewReader(config), ".")
	if err != nil {
		t.Fatal(err)
	}
	for range cap(r.slots) {
		r.slots <- struct{}{}
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := r.Run(ctx, Payload{Event: PreToolUse, Tool: "bash"}); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

func BenchmarkSkip(b *testing.B) {
	r, err := parse(strings.NewReader(config), ".")
	if err != nil {
		b.Fatal(err)
	}
	for name, runner := range map[string]*Runner{"disabled": nil, "unmatched": r} {
		b.Run(name, func(b *testing.B) {
			p := Payload{Event: PreToolUse, Tool: "bash_extra", Input: []byte(`invalid`)}
			ctx := b.Context()
			b.ReportAllocs()
			for b.Loop() {
				if err := runner.Run(ctx, p); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
