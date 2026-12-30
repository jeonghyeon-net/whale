package session

import (
	"slices"
	"testing"
)

func TestRecentListsForksOfTheUserButNoSubagents(t *testing.T) {
	root := t.TempDir()
	parent, err := Create(root, "/work", testSetup, testOptions(instantSummary))
	mustNot(t, err)
	defer parent.Close()
	mustAppend(t, parent, userText(reminderStart+"\nthe time"), userText("parent question"))
	forked, err := parent.ForkForUser(testOptions(instantSummary))
	mustNot(t, err)
	defer forked.Close()
	subagent, err := parent.Spawn(testSetup, testOptions(instantSummary))
	mustNot(t, err)
	defer subagent.Close()
	recent, err := Recent(root, 10)
	mustNot(t, err)
	index := slices.IndexFunc(recent, func(one Overview) bool { return one.Path == forked.Path() })
	if len(recent) != 2 || index < 0 || recent[index].Directory != "/work" || recent[index].Name() != "parent question" {
		t.Fatalf("got %+v", recent)
	}
}

func TestRecentNamesASessionAfterTheUserNotTheHook(t *testing.T) {
	root := t.TempDir()
	started, err := Create(root, "/work", testSetup, testOptions(instantSummary))
	mustNot(t, err)
	defer started.Close()
	hook := userText("[SessionStart hook]\nloaded the context")
	hook.IsNotice = true
	mustAppend(t, started, hook)
	recent, err := Recent(root, 10)
	mustNot(t, err)
	if len(recent) != 1 || recent[0].Name() != "" {
		t.Fatalf("got %+v", recent)
	}
	mustAppend(t, started, userText("fix the picker"))
	recent, err = Recent(root, 10)
	mustNot(t, err)
	if len(recent) != 1 || recent[0].Name() != "fix the picker" {
		t.Fatalf("got %+v", recent)
	}
}
