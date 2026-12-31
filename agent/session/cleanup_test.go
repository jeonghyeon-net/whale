package session

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func createUsed(t *testing.T, root, directory string, day int) *Session {
	t.Helper()
	created, err := Create(root, directory, testSetup, testOptions(instantSummary))
	mustNot(t, err)
	mustAppend(t, created, userText("question"))
	mustNot(t, created.SetTitle("title"))
	closeUsed(t, created, day)
	return created
}

func closeUsed(t *testing.T, used *Session, day int) {
	t.Helper()
	mustNot(t, used.Close())
	when := time.Date(2026, 1, day, 0, 0, 0, 0, time.UTC)
	mustNot(t, os.Chtimes(used.Path(), when, when))
}

func wantStored(t *testing.T, used *Session, isStored bool) {
	t.Helper()
	if _, err := os.Stat(used.Path()); isStored != (err == nil) {
		t.Fatalf("%s is stored: %v, want %v", used.Path(), err == nil, isStored)
	}
}

func TestPruneKeepsTheNewestSessions(t *testing.T) {
	root := t.TempDir()
	oldest, elsewhere := createUsed(t, root, "/a", 1), createUsed(t, root, "/b", 2)
	middle, newest := createUsed(t, root, "/a", 3), createUsed(t, root, "/a", 4)
	removed, err := Prune(root, "/a", 2)
	mustNot(t, err)
	if len(removed) != 1 || removed[0].Path != oldest.Path() ||
		removed[0].Directory != "/a" || removed[0].Title != "title" ||
		removed[0].FirstMessage != "question" || removed[0].Name() != "title" {
		t.Fatalf("removed %+v", removed)
	}
	if _, err := os.Stat(filepath.Dir(oldest.Path())); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("files of the removed session are left")
	}
	_, err = Prune(root, "", 1)
	mustNot(t, err)
	wantStored(t, elsewhere, false)
	wantStored(t, middle, false)
	wantStored(t, newest, true)
}

func TestPruneKeepsWhatAForkInherits(t *testing.T) {
	root := t.TempDir()
	original, err := Create(root, "/a", testSetup, testOptions(instantSummary))
	mustNot(t, err)
	mustAppend(t, original, userText("the inherited question"))
	forked, err := original.ForkForUser(testOptions(instantSummary))
	mustNot(t, err)
	closeUsed(t, original, 1)
	closeUsed(t, forked, 9)
	createUsed(t, root, "/a", 5)
	_, err = Prune(root, "", 1)
	mustNot(t, err)
	reopened, err := Open(forked.Path(), testOptions(instantSummary))
	mustNot(t, err)
	defer reopened.Close()
	_, err = Prune(root, "", 0)
	mustNot(t, err)
	wantStored(t, original, true)
	wantStored(t, forked, true)
	if len(reopened.Messages()) != 1 {
		t.Fatalf("the fork lost its history: %+v", reopened.Messages())
	}
}

func TestPrunePreservesCorruptLineageAndDescribesRemoved(t *testing.T) {
	root := t.TempDir()
	parent, err := Create(root, "/corrupt", testSetup, testOptions(instantSummary))
	mustNot(t, err)
	mustAppend(t, parent, userText("parent question"))
	forked, err := parent.ForkForUser(testOptions(instantSummary))
	mustNot(t, err)
	mustNot(t, parent.Close())
	closeUsed(t, forked, 1)
	mustNot(t, os.Remove(parent.Path()))

	middle := createUsed(t, root, "/b", 2)
	newest := createUsed(t, root, "/c", 3)

	removed, err := Prune(root, "", 1)
	mustNot(t, err)
	if len(removed) != 1 || removed[0].Path != middle.Path() ||
		removed[0].Directory != "/b" || removed[0].Title != "title" ||
		removed[0].FirstMessage != "question" || removed[0].Name() != "title" {
		t.Fatalf("removed %+v", removed)
	}
	wantStored(t, forked, true)
	wantStored(t, newest, true)

	removed, err = Prune(root, "", 0)
	mustNot(t, err)
	if len(removed) != 1 || removed[0].Path != newest.Path() ||
		removed[0].Directory != "/c" || removed[0].Title != "title" ||
		removed[0].FirstMessage != "question" || removed[0].Name() != "title" {
		t.Fatalf("removed %+v", removed)
	}
	wantStored(t, forked, true)
	wantStored(t, newest, false)
}

func TestPruneLeavesOpenSessions(t *testing.T) {
	root := t.TempDir()
	open, err := Create(root, "/a", testSetup, testOptions(instantSummary))
	mustNot(t, err)
	defer open.Close()
	past := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	mustNot(t, os.Chtimes(open.Path(), past, past))
	createUsed(t, root, "/a", 2)
	removed, err := Prune(root, "", 1)
	if err != nil || len(removed) != 0 {
		t.Fatalf("removed %+v, %v", removed, err)
	}
	removed, err = Prune(root, "", 0)
	if err != nil || len(removed) != 1 {
		t.Fatalf("removed %+v, %v", removed, err)
	}
	wantStored(t, open, true)
}

func TestPruneAcrossProcesses(t *testing.T) {
	if os.Getenv("WHALE_TEST_PRUNE_CHILD") == "1" {
		removed, err := Prune(".", "", 0)
		mustNot(t, err)
		if len(removed) != 1 {
			t.Fatalf("removed %+v", removed)
		}
		return
	}
	root := t.TempDir()
	options := testOptions(instantSummary)
	active, err := Create(root, "/a", testSetup, options)
	mustNot(t, err)
	defer active.Close()
	parent, err := Create(root, "/b", testSetup, options)
	mustNot(t, err)
	child, err := parent.Spawn(testSetup, options)
	mustNot(t, err)
	defer child.Close()
	mustNot(t, parent.Close())
	idle := createUsed(t, root, "/c", 2)
	cmd := exec.Command(os.Args[0], "-test.run=^TestPruneAcrossProcesses$")
	cmd.Dir = root
	cmd.Env = append(os.Environ(), "WHALE_TEST_PRUNE_CHILD=1")
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, output)
	}
	wantStored(t, active, true)
	wantStored(t, parent, true)
	wantStored(t, child, true)
	wantStored(t, idle, false)
}
