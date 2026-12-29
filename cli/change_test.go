package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/jeonghyeon-net/whale/agent/session"
)

func TestChangesShowTheirPlace(t *testing.T) {
	directory := t.TempDir()
	os.WriteFile(filepath.Join(directory, "a.go"), []byte("1\n2\n3\n4\nnew\nmore\n7\n"), 0o600)
	shown := newFeed(directory)
	edit := session.ToolCall{Name: "edit", Arguments: `{"file_path":"a.go","old_string":"old","new_string":"new\nmore"}`}
	want(t, visible(shown.readChange(edit).lines(40)), "  2   2\n  3   3\n  4   4\n  5 - old\n  5 + new\n  6 + more\n  7   7")
	inside := session.ToolCall{Name: "edit", Arguments: `{"file_path":"a.go","old_string":"li","new_string":"or"}`}
	want(t, visible(shown.readChange(inside).lines(40)), "  3   3\n  4   4\n  5   new\n  6 - mlie\n  6 + more\n  7   7")
	patch := session.ToolCall{Name: "apply_patch", Arguments: `{"input":"*** Begin Patch\n*** Update File: a.go\n@@\n 4\n-old\n+new\n*** Delete File: b\n*** End Patch"}`}
	want(t, visible(shown.readChange(patch).lines(40)), "  Update a.go\n  4   4\n  5 - old\n  5 + new\n  Delete b")
	want(t, shown.readChange(patch).summary(), "Added 1 line, removed 1 line")
}

func TestCallsAreDescribedByTheirTelling(t *testing.T) {
	for _, one := range []struct {
		call session.ToolCall
		want string
	}{
		{{Name: "grep", Arguments: `{"pattern":"x","path":"src"}`}, `pattern: "x", path: "src"`},
		{{Name: "read", Arguments: `{"file_path":"a","offset":10,"limit":5}`}, "a · lines 10-14"},
		{{Name: "web_search", Arguments: `{"queries":["a","b"]}`}, `"a, b"`},
		{{Name: "mcp__x__y", Arguments: `{"b":2,"a":"1"}`}, `a: "1", b: "2"`},
		{{Name: "bash", Arguments: `{"description":"list","command":"ls"}`}, "ls"},
	} {
		want(t, describeCall(one.call), one.want)
	}
	want(t, toolTitle("mcp__x__y"), "x - y (MCP)")
	want(t, toolTitle("job_list"), "Job List")
}
