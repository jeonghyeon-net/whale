package bash

import (
	"os"
	"path/filepath"
	"testing"
)

func TestOldestUnusedLogFilesAreRemoved(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	inUse, unused, newest := writeLogFile(t), writeLogFile(t), writeLogFile(t)
	defer inUse.Close()
	unused.Close()
	newest.Close()
	removeOldestFiles(filepath.Dir(inUse.Name()), 200)
	for file, want := range map[*os.File]bool{inUse: true, unused: false, newest: true} {
		wantExists(t, file.Name(), want)
	}
	inUse.Close()
	removeOldestFiles(filepath.Dir(inUse.Name()), 100)
	wantExists(t, inUse.Name(), false)
	wantExists(t, newest.Name(), true)
}

func TestLogFileMayUseAShareOfTheFreeSpace(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	file, budget, err := createLogFile()
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	free, err := freeSpace(filepath.Dir(file.Name()))
	if err != nil || budget < free/200 || budget > free/50 {
		t.Fatalf("budget %d, free %d, error %v", budget, free, err)
	}
}

func writeLogFile(t *testing.T) *os.File {
	t.Helper()
	file, _, err := createLogFile()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := file.Write(make([]byte, 100)); err != nil {
		t.Fatal(err)
	}
	return file
}

func wantExists(t *testing.T, path string, want bool) {
	t.Helper()
	if _, err := os.Stat(path); (err == nil) != want {
		t.Fatalf("%s: got error %v, want it to exist: %v", path, err, want)
	}
}
