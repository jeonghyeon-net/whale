package main

import (
	"os"
	"path/filepath"
	"testing"
)

func homeWith(t *testing.T, settings string) string {
	t.Helper()
	t.Setenv("LC_ALL", "en_US.UTF-8")
	speak(t, "en")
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

func TestTokenBudgetsDefaultAndOverride(t *testing.T) {
	home := homeWith(t, `{}`)
	read, err := readLaunch(home, "/work", nil)
	if err != nil {
		t.Fatal(err)
	}
	if read.options.ContextTokens != 0 || read.options.OutputTokens != 0 {
		t.Fatalf("default budgets = %d/%d", read.options.ContextTokens, read.options.OutputTokens)
	}
	custom := homeWith(t, `{"limits":{"context_tokens":100000,"output_tokens":8192}}`)
	read, err = readLaunch(custom, "/work", nil)
	if err != nil {
		t.Fatal(err)
	}
	if read.options.ContextTokens != 100_000 || read.options.OutputTokens != 8192 {
		t.Fatalf("configured budgets = %d/%d", read.options.ContextTokens, read.options.OutputTokens)
	}
	read, err = readLaunch(home, "/work", []string{"--context-tokens", "300000", "--output-tokens", "16000"})
	if err != nil {
		t.Fatal(err)
	}
	if read.options.ContextTokens != 300_000 || read.options.OutputTokens != 16_000 {
		t.Fatalf("flagged budgets = %d/%d", read.options.ContextTokens, read.options.OutputTokens)
	}
}

func TestInvalidConfigurationIsRejected(t *testing.T) {
	for _, settings := range []string{
		`{"limits":{"context_tokens":-1}}`, `{"limits":{"output_tokens":-5}}`, `{"limits":{"context_token":50000}}`,
		`{"sessions":{"keep":-3}}`, `{"language":"klingon"}`, `{"timezone":"No/Such_Zone"}`,
	} {
		wantRejected(t, settings)
	}
	wantRejected(t, `{}`, "--context-tokens", "-5")
	wantRejected(t, `{}`, "--output-tokens", "-7")
	wantRejected(t, `{}`, "--lang", "klingon")
}

func wantRejected(t *testing.T, settings string, arguments ...string) {
	t.Helper()
	if _, err := readLaunch(homeWith(t, settings), "/work", arguments); err == nil {
		t.Errorf("%s %v was accepted", settings, arguments)
	}
}
