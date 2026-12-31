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

func TestRecentNamesASessionAfterTheUserNotANotice(t *testing.T) {
	root := t.TempDir()
	started, err := Create(root, "/work", testSetup, testOptions(instantSummary))
	mustNot(t, err)
	defer started.Close()
	notice := userText("[system notice]\nloaded the context")
	notice.IsNotice = true
	mustAppend(t, started, notice)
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

func TestRecentCandidatesDescribesOnlyWhenAsked(t *testing.T) {
	root := t.TempDir()
	started, err := Create(root, "/work", testSetup, testOptions(instantSummary))
	mustNot(t, err)
	defer started.Close()
	mustAppend(t, started, userText("fix the picker"))
	mustNot(t, started.SetTitle("picker"))
	candidates, err := RecentCandidates(root)
	mustNot(t, err)
	if len(candidates) != 1 {
		t.Fatalf("got %+v", candidates)
	}
	one := candidates[0]
	if one.Path != started.Path() || one.Directory != "/work" || one.LastUsed.IsZero() || one.Title != "" || one.FirstMessage != "" {
		t.Fatalf("got %+v", one)
	}
	if err := one.Describe(); err != nil {
		t.Fatal(err)
	}
	if one.Title != "picker" || one.Name() != "picker" {
		t.Fatalf("got %+v", one)
	}
}
