package session

import (
	"os"
	"path/filepath"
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

func TestForkForUserRejectsUnusableTitleBeforeForking(t *testing.T) {
	parent := mustCreate(t, testOptions(instantSummary))
	mustNot(t, os.WriteFile(titlePath(parent.Path()), []byte(strings.Repeat("a", maxTitleLetters+1)), 0o600))
	before, err := os.ReadDir(parent.folder)
	mustNot(t, err)
	if _, err := parent.ForkForUser(testOptions(instantSummary)); err == nil {
		t.Fatal("the fork accepted an unusable title")
	}
	after, err := os.ReadDir(parent.folder)
	mustNot(t, err)
	if len(after) != len(before) {
		t.Fatalf("fork leaked files: %d -> %d", len(before), len(after))
	}
}

func TestSetTitleCleansUpTempFileOnFailure(t *testing.T) {
	created := mustCreate(t, testOptions(instantSummary))
	target := titlePath(created.Path())
	mustNot(t, os.Mkdir(target, 0o700))
	mustNot(t, os.WriteFile(filepath.Join(target, "keep"), []byte("x"), 0o600))
	if err := created.SetTitle("new"); err == nil {
		t.Fatal("SetTitle succeeded over a directory")
	}
	matches, err := filepath.Glob(filepath.Join(created.folder, "."+filepath.Base(target)+".*"))
	mustNot(t, err)
	if len(matches) != 0 {
		t.Fatalf("temporary files were left behind: %v", matches)
	}
}

func TestCreateCleansUpOrphanFolderOnOptionsFailure(t *testing.T) {
	root := t.TempDir()
	if _, err := Create(root, "/work", testSetup, Options{}); err == nil {
		t.Fatal("Create accepted invalid options")
	}
	entries, err := os.ReadDir(root)
	mustNot(t, err)
	if len(entries) != 0 {
		t.Fatalf("orphans left behind: %v", entries)
	}
}

func TestForkCleansUpOrphanLogOnOptionsFailure(t *testing.T) {
	parent := mustCreate(t, testOptions(instantSummary))
	before, err := os.ReadDir(parent.folder)
	mustNot(t, err)
	if _, err := parent.Spawn(testSetup, Options{}); err == nil {
		t.Fatal("Spawn accepted invalid options")
	}
	after, err := os.ReadDir(parent.folder)
	mustNot(t, err)
	if len(after) != len(before) {
		t.Fatalf("fork leaked files: %d -> %d", len(before), len(after))
	}
}
