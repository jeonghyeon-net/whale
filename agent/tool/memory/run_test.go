package memory

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
)

func mustRun(t *testing.T, tool Tool, arguments any) string {
	t.Helper()
	data, err := json.Marshal(arguments)
	if err != nil {
		t.Fatal(err)
	}
	text, err := tool.Run(t.Context(), jsontext.Value(data))
	if err != nil {
		t.Fatal(err)
	}
	return text
}

func TestMemoryLifecycle(t *testing.T) {
	tool := Tool{Home: t.TempDir()}
	if got := mustRun(t, tool, map[string]any{"action": "list"}); got != "No memories saved yet." {
		t.Fatalf("got %q", got)
	}
	mustRun(t, tool, map[string]any{
		"action": "save", "name": "coding style", "description": "how the user likes code",
		"type": "feedback", "content": "Keep it short and simple.",
	})
	if saved, err := os.ReadFile(filepath.Join(tool.Home, ".whale/memory/coding style.md")); err != nil ||
		!strings.Contains(string(saved), "type: feedback") || !strings.Contains(string(saved), "Keep it short and simple.") {
		t.Fatalf("saved %q, %v", saved, err)
	}
	index, err := os.ReadFile(filepath.Join(tool.Home, ".whale/memory/MEMORY.md"))
	if err != nil || !strings.Contains(string(index), "- [coding style](coding style.md): how the user likes code") {
		t.Fatalf("index %q, %v", index, err)
	}
	if got := mustRun(t, tool, map[string]any{"action": "list"}); !strings.Contains(got, "coding style [feedback]") {
		t.Fatalf("got %q", got)
	}
	if got := mustRun(t, tool, map[string]any{"action": "read", "name": "coding style.md"}); !strings.Contains(got, "Keep it short") {
		t.Fatalf("got %q", got)
	}
	if got := mustRun(t, tool, map[string]any{"action": "search", "query": "simple"}); !strings.Contains(got, "coding style") {
		t.Fatalf("got %q", got)
	}
	if got := mustRun(t, tool, map[string]any{"action": "search", "query": "missing"}); !strings.Contains(got, "No memories match") {
		t.Fatalf("got %q", got)
	}
	mustRun(t, tool, map[string]any{"action": "save", "name": "coding style", "description": "updated", "type": "feedback", "content": "Updated."})
	index, _ = os.ReadFile(filepath.Join(tool.Home, ".whale/memory/MEMORY.md"))
	if count := strings.Count(string(index), "coding style.md"); count != 1 {
		t.Fatalf("index has %d entries: %q", count, index)
	}
	mustRun(t, tool, map[string]any{"action": "delete", "name": "coding style"})
	if _, err := os.Stat(filepath.Join(tool.Home, ".whale/memory/coding style.md")); !os.IsNotExist(err) {
		t.Fatalf("file still exists: %v", err)
	}
	if got := mustRun(t, tool, map[string]any{"action": "list"}); got != "No memories saved yet." {
		t.Fatalf("got %q", got)
	}
}

func TestMemoryRejectsUnsafeInput(t *testing.T) {
	tool := Tool{Home: t.TempDir()}
	for _, name := range []string{"", "../x", ".hidden", "a/b"} {
		data, _ := json.Marshal(map[string]any{"action": "save", "name": name, "description": "d", "type": "user", "content": "c"})
		if _, err := tool.Run(t.Context(), jsontext.Value(data)); err == nil {
			t.Errorf("name %q was accepted", name)
		}
	}
	data, _ := json.Marshal(map[string]any{"action": "save", "name": "x", "description": "d", "type": "other", "content": "c"})
	if _, err := tool.Run(t.Context(), jsontext.Value(data)); err == nil {
		t.Fatal("invalid type was accepted")
	}
}

func TestMemoryConcurrentSavesKeepEveryIndexLine(t *testing.T) {
	tool := Tool{Home: t.TempDir()}
	var group sync.WaitGroup
	for i := range 12 {
		group.Go(func() {
			data, _ := json.Marshal(map[string]any{
				"action": "save", "name": fmt.Sprintf("fact-%02d", i), "description": fmt.Sprintf("fact %d", i),
				"type": "project", "content": "content",
			})
			if _, err := tool.Run(t.Context(), jsontext.Value(data)); err != nil {
				t.Error(err)
			}
		})
	}
	group.Wait()
	index, err := os.ReadFile(filepath.Join(tool.Home, ".whale/memory/MEMORY.md"))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(index)), "\n")
	slices.Sort(lines)
	if len(lines) != 12 {
		t.Fatalf("got %d index lines: %q", len(lines), index)
	}
}

func TestMemorySameNameWritesStayConsistent(t *testing.T) {
	tool := Tool{Home: t.TempDir()}
	var group sync.WaitGroup
	for i := range 20 {
		group.Go(func() {
			data, _ := json.Marshal(map[string]any{
				"action": "save", "name": "shared", "description": fmt.Sprintf("version %d", i),
				"type": "project", "content": fmt.Sprintf("content %d", i),
			})
			if _, err := tool.Run(t.Context(), jsontext.Value(data)); err != nil {
				t.Error(err)
			}
		})
	}
	group.Wait()
	file, err := os.ReadFile(filepath.Join(tool.Home, ".whale/memory/shared.md"))
	if err != nil {
		t.Fatal(err)
	}
	index, err := os.ReadFile(filepath.Join(tool.Home, ".whale/memory/MEMORY.md"))
	if err != nil {
		t.Fatal(err)
	}
	text, _ := json.Marshal(map[string]any{"action": "read", "name": "shared"})
	read, err := tool.Run(t.Context(), jsontext.Value(text))
	if err != nil {
		t.Fatal(err)
	}
	var description string
	for line := range strings.SplitSeq(string(file), "\n") {
		if after, ok := strings.CutPrefix(line, "description: "); ok {
			description = after
			break
		}
	}
	if description == "" || !strings.Contains(string(index), ": "+description) || !strings.Contains(read, description) {
		t.Fatalf("inconsistent memory: file=%q index=%q read=%q", file, index, read)
	}
	if strings.Count(string(index), "]("+"shared.md)") != 1 {
		t.Fatalf("index has duplicate entries: %q", index)
	}
}
