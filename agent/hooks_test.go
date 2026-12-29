package agent

import (
	"encoding/json/v2"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jeonghyeon-net/whale/agent/hooks"
	"github.com/jeonghyeon-net/whale/agent/loop"
)

func installHooks(t *testing.T, opts Options, config string) {
	t.Helper()
	t.Setenv("WHALE_HOOK_ACTIVE", "")
	dir := filepath.Join(opts.Home, ".whale")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "hooks.json"), []byte(config), 0600); err != nil {
		t.Fatal(err)
	}
}

func TestHookLifecycle(t *testing.T) {
	opts, seen := testOptions(t, {
		{"do it", use("bash", `{"description":"print","command":"echo hello"}`)},
		{"hello", say("done")},
	})
	installHooks(t, opts, `[
 {"event":"SessionStart","command":"cat > start"},
 {"event":"UserPromptSubmit","command":"cat > prompt"},
 {"event":"PreToolUse","matcher":"read","command":"exit 2"},
 {"event":"PreToolUse","matcher":"bash","command":"cat > pre"},
 {"event":"PostToolUse","command":"cat > post"},
 {"event":"PostToolUse","command":"exit 1"},
 {"event":"Stop","command":"cat > stop"}]`)
	show := opts.Show
	var warnings int
	opts.Show = func(from Name, e loop.Event) {
		if _, ok := e.(loop.HookFailed); ok {
			warnings++
		}
		show(from, e)
	}
	lead := mustStart(t, opts)
	send(t, lead, "do it")
	payload := func(name string) hooks.Payload {
		data, err := os.ReadFile(filepath.Join(opts.Directory, name))
		if err != nil {
			t.Fatal(err)
		}
		var p hooks.Payload
		if err := json.Unmarshal(data, &p); err != nil {
			t.Fatal(err)
		}
		if p.CWD != opts.Directory || p.Agent != "lead" || p.Session == "" {
			t.Fatalf("context: %+v", p)
		}
		return p
	}
	if payload("start").Event != hooks.SessionStart || payload("prompt").Prompt != "do it" || !strings.Contains(string(payload("pre").Input), "echo hello") || !strings.Contains(payload("post").Result, "hello") || payload("stop").Answer != "done" || warnings != 1 || !seen.has("done") {
		t.Fatal("incorrect hook lifecycle")
	}
}

func TestHooksBlockBeforeSideEffects(t *testing.T) {
	opts, seen := testOptions(t, {{"try", use("bash", `{"description":"print","command":"touch forbidden"}`)}, {"denied", say("blocked")}})
	installHooks(t, opts, `[{"event":"PreToolUse","matcher":"bash","command":"echo denied >&2; exit 2"}]`)
	send(t, mustStart(t, opts), "try")
	if _, err := os.Stat(filepath.Join(opts.Directory, "forbidden")); !errors.Is(err, os.ErrNotExist) || !seen.has("blocked") {
		t.Fatal("tool was not blocked")
	}
}

func TestRejectedPromptNotStored(t *testing.T) {
	opts, _ := testOptions(t, nil)
	installHooks(t, opts, `[{"event":"UserPromptSubmit","command":"exit 2"}]`)
	lead := mustStart(t, opts)
	before := len(lead.Messages())
	send(t, lead, "secret")
	if len(lead.Messages()) != before {
		t.Fatal("stored rejected prompt")
	}
}
