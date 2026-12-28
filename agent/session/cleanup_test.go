package session

import (
	"errors"
	"os"
	"testing"
	"time"
)

func TestPruneKeepsNewestAndRemovesSidecars(t *testing.T) {
	root := t.TempDir()
	var sessions []*Session
	for i := range 4 {
		created, err := Create(root, "/work", testSetup, testOptions(instantSummary))
		mustNot(t, err)
		mustAppend(t, created, userText("question"))
		if err := created.SetTitle("title"); err != nil {
			t.Fatal(err)
		}
		sessions = append(sessions, created)
		path := created.Path()
		when := time.Date(2026, 1, 1+i, 0, 0, 0, 0, time.UTC)
		if err := os.Chtimes(path, when, when); err != nil {
			t.Fatal(err)
		}
		mustNot(t, created.Close())
	}
	other, err := Create(root, "/other", testSetup, testOptions(instantSummary))
	mustNot(t, err)
	mustNot(t, other.Close())

	removed, err := Prune(root, "/work", 2)
	mustNot(t, err)
	if len(removed) != 2 {
		t.Fatalf("removed %d sessions: %+v", len(removed), removed)
	}
	for i, one := range sessions {
		_, statErr := os.Stat(one.Path())
		if i < 2 && !errors.Is(statErr, os.ErrNotExist) {
			t.Fatalf("old session %d still exists: %v", i, statErr)
		}
		if i >= 2 && statErr != nil {
			t.Fatalf("new session %d missing: %v", i, statErr)
		}
		if i < 2 {
			if _, err := os.Stat(one.titlePath()); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("old title sidecar %d still exists: %v", i, err)
			}
		}
	}
	if _, err := os.Stat(other.Path()); err != nil {
		t.Fatalf("other directory session removed: %v", err)
	}
}

func TestDeleteRefusesLockedSession(t *testing.T) {
	root := t.TempDir()
	locked, err := Create(root, "/work", testSetup, testOptions(instantSummary))
	mustNot(t, err)
	defer locked.Close()
	if err := Delete(locked.Path()); !errors.Is(err, ErrInUse) {
		t.Fatalf("Delete locked got %v", err)
	}
}
