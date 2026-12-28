package instructions

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"unicode/utf8"
)

func TestLoadCutsAHugeFile(t *testing.T) {
	project := t.TempDir()
	save(t, filepath.Join(project, "AGENTS.md"), strings.Repeat("가", 10<<20/3))
	got := Load("/missing", project, 5000)
	wantContains(t, got, "budget 5000 bytes: truncated AGENTS.md from 10485759 to 4968 bytes\nRead these files")
	wantContains(t, got, "relative to "+project+".")
	if len(got) > 6000 || !utf8.ValidString(got) {
		t.Fatalf("returned %d bytes, valid: %t", len(got), utf8.ValidString(got))
	}
	whole := Load("/missing", project, 11<<20)
	want(t, whole, framed(introduction, "Instructions from: AGENTS.md\n\n"+strings.Repeat("가", 10<<20/3)))
}

func TestLoadKeepsTheNearestFiles(t *testing.T) {
	home, project := t.TempDir(), t.TempDir()
	save(t, filepath.Join(home, ".whale/AGENTS.md"), "small global")
	save(t, filepath.Join(project, ".git/HEAD"), "")
	save(t, filepath.Join(project, "AGENTS.md"), strings.Repeat("m", 600))
	save(t, filepath.Join(project, "a/AGENTS.md"), strings.Repeat("n", 600))
	rest := "Read these files for the rest. Project files are named relative to " + project + "."
	got := Load(home, filepath.Join(project, "a"), 1000)
	want(t, got, framed(
		"Workspace instruction budget 1000 bytes: omitted ~/.whale/AGENTS.md, AGENTS.md\n"+rest,
		introduction,
		"Instructions from: a/AGENTS.md\n\n"+strings.Repeat("n", 600),
	))
}

func TestLoadNamesWhatItCannotRead(t *testing.T) {
	home, project := t.TempDir(), t.TempDir()
	save(t, filepath.Join(home, ".whale/AGENTS.md"), "a\x00b")
	save(t, filepath.Join(project, "CLAUDE.md"), "still used")
	link(t, "AGENTS.local.md", filepath.Join(project, "AGENTS.local.md"))
	if err := syscall.Mkfifo(filepath.Join(project, "AGENTS.md"), 0o600); err != nil {
		t.Fatal(err)
	}
	want(t, Load(home, project, enoughBytes), framed(
		"Workspace instructions that could not be read as text: AGENTS.md, AGENTS.local.md, ~/.whale/AGENTS.md",
		introduction,
		"Instructions from: CLAUDE.md\n\nstill used",
	))
}

func TestLoadNamesAFileWithoutPermission(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("root can read everything")
	}
	project := t.TempDir()
	path := filepath.Join(project, "AGENTS.md")
	save(t, path, "secret")
	if err := os.Chmod(path, 0); err != nil {
		t.Fatal(err)
	}
	wantContains(t, Load("/missing", project, enoughBytes), "could not be read as text: AGENTS.md")
}

func TestLoadRepairsInvalidText(t *testing.T) {
	project := t.TempDir()
	save(t, filepath.Join(project, "AGENTS.md"), "a\xff\xfe\xfd\xfcb")
	want(t, Load("/missing", project, enoughBytes), framed(introduction, "Instructions from: AGENTS.md\n\na\uFFFDb"))
}
