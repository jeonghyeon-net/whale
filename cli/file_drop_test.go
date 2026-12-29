package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func write(t *testing.T, path string, content []byte) string {
	t.Helper()
	if err := os.WriteFile(path, content, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestDroppedFilesAreRecognized(t *testing.T) {
	folder := t.TempDir()
	path, other := write(t, filepath.Join(folder, "my shot.png"), nil), write(t, filepath.Join(folder, "it's.txt"), nil)
	escaped := strings.ReplaceAll(path, " ", `\ `)
	for _, dropped := range []string{path, "'" + path + "' ", `"` + path + `"`, escaped, "file://" + strings.ReplaceAll(path, " ", "%20")} {
		wantLines(t, droppedPaths("/home", dropped), path)
	}
	wantLines(t, droppedPaths("/home", escaped+" "+strings.ReplaceAll(other, "'", `\'`)), path, other)
	wantLines(t, droppedPaths(folder, "~/it's.txt"), other)
	for _, text := range []string{"", "look at " + path, path + "/missing", "it's.txt", ".", "/tmp", "/nowhere/a.png"} {
		wantLines(t, droppedPaths("/home", text))
	}
}

func TestDroppedFilesJoinTheInputAndTypedPathsStay(t *testing.T) {
	c := chatIn(t)
	path := write(t, filepath.Join(c.launch.options.Directory, "my notes.txt"), nil)
	c.editor.set("check ")
	c.press({name: keyPaste, text: path})
	want(t, c.editor.String(), `check @"`+path+`" `)
	c.editor.set("")
	for _, letter := range path + " " {
		c.press({name: keyText, text: string(letter)})
	}
	want(t, c.editor.String(), path+" ")
}

func TestDroppedImagesAreAttached(t *testing.T) {
	c := chatIn(t)
	c.paste(write(t, filepath.Join(c.launch.options.Directory, "picture.png"), picture(t, 20, 10).Data))
	eventually(t, c, func() bool { return c.editor.String() == "[Image #1] " })
	want(t, visible(c.attached.captions(c.editor.String(), 80)), "  picture.png · 20×10")
	want(t, len(c.attached.expand(c.editor.String())), 2)
	c.paste(write(t, filepath.Join(c.launch.options.Directory, "broken.png"), []byte("x")))
	eventually(t, c, func() bool { return len(c.feed.entries) == 1 })
}
