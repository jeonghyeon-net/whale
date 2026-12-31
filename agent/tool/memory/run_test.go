package memory

import (
	"encoding/json/v2"
	"fmt"
	"os"
	"path/filepath"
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

func TestNamesOnlyIncludesMemoryFiles(t *testing.T) {
	tool := Tool{Home: t.TempDir()}
	folder := tool.folder()
	if err := os.MkdirAll(folder, 0o700); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"style.md", "MEMORY.md", "notes.txt", ".lock", "memory.md"} {
		if err := os.WriteFile(filepath.Join(folder, name), []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(filepath.Join(folder, "folder.md"), 0o700); err != nil {
		t.Fatal(err)
	}
	names, err := tool.names()
	if err != nil {
		t.Fatal(err)
	}
	if len(names) != 1 || names[0] != "style" {
		t.Fatalf("got names %v, want [style]", names)
	}
}

func TestWriteFailureRemovesTemporaryFile(t *testing.T) {
	tool := Tool{Home: t.TempDir()}
	folder := tool.folder()
	if err := os.MkdirAll(folder, 0o700); err != nil {
		t.Fatal(err)
	}
	destination := filepath.Join(folder, "blocked.md")
	if err := os.Mkdir(destination, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := tool.write(destination, "new"); err == nil {
		t.Fatal("writing over a directory succeeded")
	}
	entries, err := os.ReadDir(folder)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), ".new") {
			t.Fatalf("temporary file %q remained after a failed write", entry.Name())
		}
	}
}

func TestIndexFailureRollsBackMemory(t *testing.T) {
	tool := Tool{Home: t.TempDir()}
	want(t, tool, fact("saved", "old description"), "Saved saved.")
	before, err := os.ReadFile(tool.path("saved"))
	if err != nil {
		t.Fatal(err)
	}
	index := tool.path(indexName)
	if err := os.Remove(index); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(index, 0o700); err != nil {
		t.Fatal(err)
	}
	if _, err := call(t, tool, fact("saved", "new description")); err == nil {
		t.Fatal("save with a broken index succeeded")
	}
	after, err := os.ReadFile(tool.path("saved"))
	if err != nil || string(after) != string(before) {
		t.Fatalf("memory after failed save is %q, %v; want %q", after, err, before)
	}
	if _, err := call(t, tool, fact("fresh", "new memory")); err == nil {
		t.Fatal("new save with a broken index succeeded")
	}
	if _, err := os.Stat(tool.path("fresh")); !os.IsNotExist(err) {
		t.Fatalf("fresh memory remained after rollback: %v", err)
	}
	if _, err := call(t, Tool{Home: tool.Home}, {Action: "delete", Name: "saved"}); err == nil {
		t.Fatal("delete with a broken index succeeded")
	}
	after, err = os.ReadFile(tool.path("saved"))
	if err != nil || string(after) != string(before) {
		t.Fatalf("memory after failed delete is %q, %v; want %q", after, err, before)
	}
}

func TestFailedDeleteLeavesIndexUnchanged(t *testing.T) {
	tool := Tool{Home: t.TempDir()}
	want(t, tool, fact("kept", "description"), "Saved kept.")
	index := tool.path(indexName)
	before, err := os.ReadFile(index)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := call(t, tool, {Action: "delete", Name: "missing"}); err == nil {
		t.Fatal("missing memory was deleted")
	}
	after, err := os.ReadFile(index)
	if err != nil || string(after) != string(before) {
		t.Fatalf("index after failed delete is %q, %v; want %q", after, err, before)
	}
}
