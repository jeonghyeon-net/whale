package session

import (
	"slices"
	"testing"
)

func TestRecentListsForkedSessionsAndExcludesSubagents(t *testing.T) {
	root := t.TempDir()
	parent, err := Create(root, "/work", testSetup, testOptions(instantSummary))
	mustNot(t, err)
	defer parent.Close()
	mustAppend(t, parent, userText("parent question"))
	forked, err := parent.ForkSession(testOptions(instantSummary))
	mustNot(t, err)
	defer forked.Close()
	subagent, err := parent.Spawn(testSetup, testOptions(instantSummary))
	mustNot(t, err)
	defer subagent.Close()

	recent, err := Recent(root, 10)
	mustNot(t, err)
	paths := make([]string, len(recent))
	for i, one := range recent {
		paths[i] = one.Path
	}
	if !slices.Contains(paths, parent.Path()) || !slices.Contains(paths, forked.Path()) {
		t.Fatalf("recent paths %v do not include parent %q and fork %q", paths, parent.Path(), forked.Path())
	}
	if slices.Contains(paths, subagent.Path()) {
		t.Fatalf("recent paths %v include the subagent %q", paths, subagent.Path())
	}
	for _, one := range recent {
		if one.Path == forked.Path() {
			if one.Directory != "/work" || one.FirstMessage != "parent question" {
				t.Fatalf("fork overview %+v", one)
			}
		}
	}
}
