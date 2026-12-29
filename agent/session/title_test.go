package session

import (
	"strings"
	"testing"
)

func TestTitlesAreStoredAndInherited(t *testing.T) {
	root := t.TempDir()
	parent, err := Create(root, "/work", testSetup, testOptions(instantSummary))
	mustNot(t, err)
	defer parent.Close()
	mustNot(t, parent.SetTitle("  웨일   화면\n고치기  "))
	forked, err := parent.ForkForUser(testOptions(instantSummary))
	mustNot(t, err)
	defer forked.Close()
	if forked.Title() != "웨일 화면 고치기" {
		t.Fatalf("the fork is called %q", forked.Title())
	}
	mustNot(t, forked.SetTitle("another"))
	recent, err := Recent(root, 10)
	mustNot(t, err)
	if parent.Title() != "웨일 화면 고치기" || recent[0].Title == recent[1].Title {
		t.Fatalf("got %q and %+v", parent.Title(), recent)
	}
}

func TestUnusableTitlesAreRefused(t *testing.T) {
	created := mustCreate(t, testOptions(instantSummary))
	if created.SetTitle(" \n\t ") == nil || created.SetTitle(strings.Repeat("a", maxTitleLetters+1)) == nil {
		t.Fatalf("the title became %q", created.Title())
	}
}
