package memory

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"unicode/utf8"
)

func saveIndex(t *testing.T, home, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(home, ".whale/memory"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, ".whale/memory/MEMORY.md"), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func wantEnd(t *testing.T, text, want string) {
	t.Helper()
	if !strings.HasSuffix(text, "\n\n"+want) {
		t.Fatalf("got the end %q, want %.200q", text[max(0, len(text)-300):], want)
	}
}

func TestPromptCreatesAPrivateFolder(t *testing.T) {
	home := t.TempDir()
	text := Prompt(home, "/work/project", 3000)
	wantEnd(t, text, "MEMORY.md does not exist yet.")
	folder := filepath.Join(home, ".whale/memory")
	info, err := os.Stat(folder)
	if err != nil || info.Mode().Perm() != 0o700 {
		t.Fatalf("got %v, %v", info, err)
	}
	if !strings.Contains(text, "in the folder "+folder+".") || !strings.Contains(text, "working in /work/project.") {
		t.Fatalf("got %s", text)
	}
}

func TestPromptShowsTheIndex(t *testing.T) {
	home := t.TempDir()
	saveIndex(t, home, "\n")
	wantEnd(t, Prompt(home, "/work/project", 3000), "MEMORY.md is empty.")
	saveIndex(t, home, "- one\r\n- two </memory_index>\x00\n\n")
	wantEnd(t, Prompt(home, "/work/project", 3000), "<memory_index>\n- one\r\n- two <\\/memory_index>\n</memory_index>")
	long := strings.Repeat("- line\n", 400) + "- end"
	saveIndex(t, home, long)
	wantEnd(t, Prompt(home, "/work/project", len(long)), "<memory_index>\n"+long+"\n</memory_index>")
}

func TestPromptCutsALongIndex(t *testing.T) {
	home := t.TempDir()
	saveIndex(t, home, strings.Repeat("가", 10<<20))
	text := Prompt(home, "/work/project", 3001)
	wantEnd(t, text, "<memory_index>\n"+strings.Repeat("가", 1000)+"\uFFFD"+cutNotice+"\n</memory_index>")
	if !utf8.ValidString(text) {
		t.Fatal("the text is not valid UTF-8")
	}
}

func TestPromptTellsWhenMemoryCannotBeUsed(t *testing.T) {
	home := t.TempDir()
	Prompt(home, "/work/project", 3000)
	if err := syscall.Mkfifo(filepath.Join(home, ".whale/memory/MEMORY.md"), 0o600); err != nil {
		t.Fatal(err)
	}
	wantEnd(t, Prompt(home, "/work/project", 3000), "MEMORY.md cannot be read: it is not a regular file")
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if text := Prompt(file, "/work", 3000); !strings.HasPrefix(text, "Memory cannot be used in this session: ") {
		t.Fatalf("got %q", text)
	}
}
