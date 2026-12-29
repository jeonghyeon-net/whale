package glob

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func search(t *testing.T, maxBytes int, arguments string) string {
	if !IsAvailable() {
		t.Skip("rg is not installed")
	}
	directory := t.TempDir()
	for age, path := range []string{"new.go", "deep/older.go", ".hidden/oldest.go", ".git/config.go", "a.txt"} {
		writeAged(t, filepath.Join(directory, path), time.Duration(age)*time.Hour)
	}
	found, err := Tool{Directory: directory, MaxOutputBytes: maxBytes}.Run(t.Context(), []byte(arguments))
	if err != nil {
		t.Fatal(err)
	}
	return found
}

func writeAged(t *testing.T, path string, age time.Duration) {
	then := time.Now().Add(-age)
	err := errors.Join(os.MkdirAll(filepath.Dir(path), 0o700), os.WriteFile(path, nil, 0o600), os.Chtimes(path, then, then))
	if err != nil {
		t.Fatal(err)
	}
}

func TestNewestFilesComeFirst(t *testing.T) {
	if found := search(t, 1000, `{"pattern":"*.go"}`); found != "new.go\ndeep/older.go\n.hidden/oldest.go" {
		t.Fatal(found)
	}
	if found := search(t, 1000, `{"pattern":"*.rs"}`); !strings.HasPrefix(found, "No files found") {
		t.Fatal(found)
	}
}

func TestLongListIsCutAfterAWholeLine(t *testing.T) {
	if found := search(t, 10, `{"pattern":"*.go"}`); !strings.HasPrefix(found, "new.go\n\n[there is more") {
		t.Fatal(found)
	}
}

func TestOnlyTheNewestOfManyFilesAreKept(t *testing.T) {
	if !IsAvailable() {
		t.Skip("rg is not installed")
	}
	directory, wanted := t.TempDir(), ""
	for age := range 3_000 {
		name := fmt.Sprintf("%04d.go", age)
		writeAged(t, filepath.Join(directory, name), time.Duration(age)*time.Minute)
		wanted += name + "\n"
	}
	found, err := Tool{Directory: directory, MaxOutputBytes: 80}.Run(t.Context(), []byte(`{"pattern":"*.go"}`))
	if err != nil || !strings.HasPrefix(found, wanted[:80]+"\n[there is more") {
		t.Fatalf("%v: %s", err, found)
	}
}
