package agent

import (
	"encoding/json/v2"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jeonghyeon-net/whale/agent/hooks"
	"github.com/jeonghyeon-net/whale/agent/loop"
)

func readHook(t *testing.T, opts Options, name string) hooks.Payload {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(opts.Directory, name))
	if err != nil {
		t.Fatal(err)
	}
	var p hooks.Payload
	if err := json.Unmarshal(data, &p); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestHooksRewriteAndSupplyContext(t *testing.T) {
	opts, seen := testOptions(t, {
		{"ask now", use("bash", `{"description":"original","command":"touch forbidden"}`)},
		{"", sayAbout(func(req loop.Request) string {
			var all strings.Builder
			for _, msg := range req.Context.Messages {
				all.WriteString(textOf(msg))
			}
			return all.String()
		})},
	})
	installHooks(t, opts, `[
 {"event":"SessionStart","json":true,"command":"echo '{\"additionalContext\":\"initial-context\"}'"},
 {"event":"UserPromptSubmit","json":true,"command":"echo '{\"additionalContext\":\"input-context\"}'"},
 {"event":"PreToolUse","json":true,"command":"echo '{\"updatedInput\":{\"description\":\"new\",\"command\":\"echo changed\"},\"additionalContext\":\"pre-context\"}'"},
 {"event":"PostToolUse","json":true,"command":"cat > observed; echo '{\"additionalContext\":\"post-context\"}'"}
 ]`)
	var shown string
	show := opts.Show
	opts.Show = func(from Name, event loop.Event) {
		if started, ok := event.(loop.ToolStarted); ok {
			shown = string(started.Call.Arguments)
		}
		show(from, event)
	}
	lead := mustStart(t, opts)
	send(t, lead, "ask now")
	p := readHook(t, opts, "observed")
	if !strings.Contains(shown, "echo changed") || !strings.Contains(string(p.Input), "echo changed") || !strings.Contains(p.Result, "changed") {
		t.Fatalf("shown %s, post %+v", shown, p)
	}
	for _, text := range []string{"initial-context", "input-context", "pre-context", "post-context"} {
		if !seen.has(text) {
			t.Errorf("no %q in model request", text)
		}
	}
	if _, err := os.Stat(filepath.Join(opts.Directory, "forbidden")); !os.IsNotExist(err) {
		t.Fatal("original command executed")
	}
}

func TestHooksReloadRejectAndRecover(t *testing.T) {
	opts, seen := testOptions(t, {{"", sayAbout(lastText)}})
	t.Setenv("WHALE_HOOK_ACTIVE", "")
	lead := mustStart(t, opts)
	send(t, lead, "before")
	installHooks(t, opts, `[{"event":"UserPromptSubmit","command":"echo '{\"decision\":\"block\",\"reason\":\"no\"}'","json":true},{"event":"StopFailure","command":"cat > failure"}]`)
	send(t, lead, "denied")
	if p := readHook(t, opts, "failure"); !strings.Contains(p.Failure, "blocked") {
		t.Fatalf("missing block result: %+v", p)
	}
	installHooks(t, opts, `[{`)
	send(t, lead, "invalid")
	installHooks(t, opts, `[{"event":"SessionEnd","command":"printf x >> closed"}]`)
	send(t, lead, "after")
	if !seen.has("before") || seen.has("denied") || seen.has("invalid") || !seen.has("after") {
		t.Fatal("reload was not fail-closed or did not recover")
	}
	for range 2 {
		if err := lead.Close(); err != nil {
			t.Fatal(err)
		}
	}
	if data, err := os.ReadFile(filepath.Join(opts.Directory, "closed")); err != nil || string(data) != "x" {
		t.Fatalf("close: %q %v", data, err)
	}
}

func TestSubagentAndNotificationHooks(t *testing.T) {
	opts, seen := testOptions(t, {
		{"first task", use("subagent", `{"description":"count","prompt":"count files"}`)},
		{"count files", say("seven files")},
		{"started subagent", say("delegated")},
		{"", sayAbout(lastText)},
	})
	installHooks(t, opts, `[{"event":"SubagentStart","command":"cat > beginning"},{"event":"SubagentStop","command":"cat > ending"},{"event":"Notification","command":"cat > notice"}]`)
	lead := mustStart(t, opts)
	send(t, lead, "first task")
	eventually(t, func() bool { return seen.has("agent-1 finished") })
	if readHook(t, opts, "beginning").Agent != "agent-1" || readHook(t, opts, "ending").Answer != "seven files" || !strings.Contains(readHook(t, opts, "notice").Prompt, "seven files") {
		t.Fatal("unexpected subagent event")
	}
}

func TestCompactHooks(t *testing.T) {
	opts, _ := testOptions(t, {{"", say("summary")}})
	installHooks(t, opts, `[{"event":"PreCompact","command":"printf a >> compact"},{"event":"PostCompact","command":"printf b >> compact"}]`)
	lead := mustStart(t, opts)
	send(t, lead, "summarize me")
	if err := lead.Compact(t.Context()); err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(filepath.Join(opts.Directory, "compact")); err != nil || string(data) != "ab" {
		t.Fatalf("compact order: %q %v", data, err)
	}
}

func TestFailedToolHookContext(t *testing.T) {
	opts, seen := testOptions(t, {{"check file", use("read", `{"file_path":"does-not-exist"}`)}, {"", sayAbout(lastText)}})
	installHooks(t, opts, `[{"event":"PostToolUseFailure","json":true,"command":"cat > failed; echo '{\"additionalContext\":\"no-retry\"}'"}]`)
	send(t, mustStart(t, opts), "check file")
	if p := readHook(t, opts, "failed"); p.Failure == "" || !seen.has("Error:") || !seen.has("no-retry") {
		t.Fatalf("failed result: %+v", p)
	}
}
