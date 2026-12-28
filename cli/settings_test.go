package main

import (
	"os"
	"path/filepath"
	"testing"
)

func homeWith(t *testing.T, settings string) string {
	t.Helper()
	home := t.TempDir()
	os.MkdirAll(filepath.Join(home, ".whale", "provider"), 0o700)
	os.WriteFile(filepath.Join(home, ".whale", "settings.json"), []byte(settings), 0o600)
	os.WriteFile(filepath.Join(home, ".whale", "provider", "ollama.json"), []byte(`{"accounts":[{"name":"a","api_key":"k"}]}`), 0o600)
	return home
}

func TestFlagsWinOverTheSettingsFile(t *testing.T) {
	home := homeWith(t, `{"model":"ollama/a","effort":"high","subagents":{"model":"ollama/b","allowed":["ollama/b"]}}`)
	read, err := readLaunch(home, "/work", []string{"-c", "fix", "it"})
	if err != nil {
		t.Fatal(err)
	}
	if read.options.Route.String() != "ollama/a (high)" || !read.isContinued || read.firstMessage != "fix it" {
		t.Errorf("got %+v", read)
	}
	if models := read.options.SubagentModels; models.Default.Path() != "ollama/b" || len(models.Allowed) != 1 {
		t.Errorf("got %+v", models)
	}
	read, err = readLaunch(home, "/work", []string{"-m", "openai/b"})
	if err != nil || read.options.Route.String() != "openai/b" {
		t.Errorf("got %v, %v", read.options.Route, err)
	}
}

func TestTheLastModelIsUsedAgain(t *testing.T) {
	home := homeWith(t, `{}`)
	read, err := readLaunch(home, "/work", nil)
	if err != nil || read.options.Route.Model != "" {
		t.Fatal(read.options.Route, err)
	}
	if err := rememberModel(home, {Provider: "ollama", Model: "a", Effort: "low"}); err != nil {
		t.Fatal(err)
	}
	read, err = readLaunch(home, "/work", nil)
	want(t, read.options.Route.String(), "ollama/a (low)")
	read, err = readLaunch(home, "/work", []string{"-m", "ollama/b"})
	want(t, read.options.Route.String(), "ollama/b")
}
