package session

import (
	"strings"
	"testing"
)

func TestSessionTitlePersistsForRecentAndForks(t *testing.T) {
	root := t.TempDir()
	parent, err := Create(root, "/work", testSetup, testOptions(instantSummary))
	mustNot(t, err)
	defer parent.Close()
	if err := parent.SetTitle("  Whale-chan   브랜딩\n작업  "); err != nil {
		t.Fatal(err)
	}
	if got := parent.Title(); got != "Whale-chan 브랜딩 작업" {
		t.Fatalf("title got %q", got)
	}
	recent, err := Recent(root, 10)
	mustNot(t, err)
	var found bool
	for _, one := range recent {
		if one.Path == parent.Path() {
			found = true
			if one.Title != "Whale-chan 브랜딩 작업" {
				t.Fatalf("overview title %q", one.Title)
			}
		}
	}
	if !found {
		t.Fatal("parent session not listed")
	}
	forked, err := parent.ForkSession(testOptions(instantSummary))
	mustNot(t, err)
	defer forked.Close()
	if got := forked.Title(); got != "Whale-chan 브랜딩 작업" {
		t.Fatalf("fork did not inherit title: %q", got)
	}
	if err := forked.SetTitle("fork topic"); err != nil {
		t.Fatal(err)
	}
	if got := parent.Title(); got != "Whale-chan 브랜딩 작업" {
		t.Fatalf("fork title changed parent: %q", got)
	}
}

func TestSessionTitleRejectsEmptyAndOverlong(t *testing.T) {
	root := t.TempDir()
	created, err := Create(root, "/work", testSetup, testOptions(instantSummary))
	mustNot(t, err)
	defer created.Close()
	if err := created.SetTitle(" \n\t "); err == nil {
		t.Fatal("empty title was accepted")
	}
	if err := created.SetTitle(strings.Repeat("a", MaxTitleRunes+1)); err == nil {
		t.Fatal("overlong title was accepted")
	}
}
