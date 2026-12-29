package session

import (
	"os"
	"path/filepath"
	"testing"
)

func TestAnUnusedSessionLeavesNothing(t *testing.T) {
	root := t.TempDir()
	created, err := Create(root, "/a", testSetup, testOptions(instantSummary))
	mustNot(t, err)
	mustNot(t, created.Close())
	if left, _ := os.ReadDir(root); len(left) != 0 {
		t.Fatalf("left %v", left)
	}
}

func TestUnusedSessionsDoNotPushOutUsedOnes(t *testing.T) {
	root := t.TempDir()
	used := createUsed(t, root, "/a", 1)
	for range 5 {
		crashed, err := Create(root, "/a", testSetup, testOptions(instantSummary))
		mustNot(t, err)
		mustNot(t, crashed.log.close())
	}
	_, err := Prune(root, "", 1)
	mustNot(t, err)
	wantStored(t, used, true)
}

func TestOpeningKeepsTheLastUse(t *testing.T) {
	used := createUsed(t, t.TempDir(), "/a", 1)
	before, err := os.Stat(used.Path())
	mustNot(t, err)
	opened, err := Open(used.Path(), testOptions(instantSummary))
	mustNot(t, err)
	mustNot(t, opened.Configure(Setup{System: testSetup.System, Tools: []ToolDefinition{{Name: "bash", Description: "run", Parameters: []byte("{\n\t\"type\": \"object\"\n}")}}}))
	mustNot(t, opened.Close())
	after, err := os.Stat(used.Path())
	mustNot(t, err)
	if !after.ModTime().Equal(before.ModTime()) || after.Size() != before.Size() {
		t.Fatalf("%s changed", filepath.Base(used.Path()))
	}
}
