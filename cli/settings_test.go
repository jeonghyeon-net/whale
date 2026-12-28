package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFlagsWinOverTheSettingsFile(t *testing.T) {
	home := t.TempDir()
	os.MkdirAll(filepath.Join(home, ".whale"), 0o700)
	os.WriteFile(filepath.Join(home, ".whale", "settings.json"), []byte(`{"model":"ollama/a","effort":"high"}`), 0o600)
	options, err := readChatOptions(home, []string{"-m", "openai/b", "-c", "fix", "it"})
	if err != nil {
		t.Fatal(err)
	}
	if options.Model != "openai/b" || options.Effort != "high" || !options.isContinued || options.firstMessage != "fix it" {
		t.Fatalf("got %+v", options)
	}
}

func TestMissingModelIsExplained(t *testing.T) {
	if _, err := (settings{}).openModel(t.Context(), t.TempDir()); err == nil {
		t.Fatal("a chat without a model started")
	}
	if _, err := (settings{Model: "nobody/x"}).openModel(t.Context(), t.TempDir()); err == nil {
		t.Fatal("an unknown provider was accepted")
	}
}
