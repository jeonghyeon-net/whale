package memory

import (
	"encoding/json/v2"
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"
)

func call(t *testing.T, tool Tool, asked arguments) (string, error) {
	t.Helper()
	data, err := json.Marshal(asked)
	if err != nil {
		t.Fatal(err)
	}
	return tool.Run(t.Context(), data)
}

func want(t *testing.T, tool Tool, asked arguments, wanted string) {
	t.Helper()
	got, err := call(t, tool, asked)
	if err != nil || got != wanted {
		t.Fatalf("got %q, %v, want %q", got, err, wanted)
	}
}

func fact(name memoryName, description string) arguments {
	return {Action: "save", Name: name, Description: description, Kind: "feedback", Content: "Keep it short."}
}

func TestAMemoryIsSavedFoundChangedAndDeleted(t *testing.T) {
	tool := Tool{Home: t.TempDir()}
	want(t, tool, {Action: "list"}, "No memories are saved yet.")
	want(t, tool, fact("coding style.md", "how code\nshould look"), "Saved coding style.")
	want(t, tool, {Action: "search", Query: "SHORT"}, "- coding style [feedback]: how code should look")
	want(t, tool, {Action: "search", Query: "missing"}, "No memory matches missing.")
	want(t, tool, {Action: "read", Name: "coding style"}, "---\nname: coding style\ndescription: how code should look\ntype: feedback\n---\n\nKeep it short.\n")
	want(t, tool, fact("coding style", "updated"), "Saved coding style.")
	index, _ := os.ReadFile(tool.path(indexName))
	if string(index) != "- [coding style](coding style.md): updated\n" {
		t.Fatalf("the index is %q", index)
	}
	want(t, tool, {Action: "delete", Name: "coding style"}, "Deleted coding style.")
	want(t, tool, {Action: "list"}, "No memories are saved yet.")
	if _, err := call(t, tool, {Action: "delete", Name: "coding style"}); err == nil {
		t.Fatal("a missing memory was deleted")
	}
}

func TestMemoriesWithoutAHeaderAreDescribedByTheirFirstLine(t *testing.T) {
	want := "- plain [reference]: first line"
	if got := describe("plain", "first line\nsecond"); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestUnusableMemoriesAreRefused(t *testing.T) {
	refused := []arguments{
		fact("x", " "),
		{Action: "save", Name: "x", Description: "d", Kind: "other", Content: "c"},
		{Action: "save", Name: "x", Description: "d", Kind: "user"},
		{Action: "search"},
		{Action: "forget"},
	}
	for _, name := range []memoryName{"", "../x", ".hidden", "a/b", "a](b", "memory", "MEMORY.md"} {
		refused = append(refused, fact(name, "d"))
	}
	for _, asked := range refused {
		wantRefused(t, asked)
	}
}

func wantRefused(t *testing.T, asked arguments) {
	t.Helper()
	if _, err := call(t, Tool{Home: t.TempDir()}, asked); err == nil {
		t.Errorf("%+v was accepted", asked)
	}
}

func TestSavesAtTheSameTimeKeepEveryMemory(t *testing.T) {
	tool := Tool{Home: t.TempDir()}
	var group sync.WaitGroup
	for index := range 40 {
		group.Go(func() { call(t, tool, fact(memoryName(fmt.Sprint("fact ", index%20)), fmt.Sprint("version ", index))) })
	}
	group.Wait()
	index, _ := os.ReadFile(tool.path(indexName))
	listed, err := call(t, tool, {Action: "list"})
	if strings.Count(string(index), "\n") != 20 || strings.Count(listed, "\n") != 19 || err != nil {
		t.Fatalf("got index\n%s\nand list\n%s", index, listed)
	}
}
