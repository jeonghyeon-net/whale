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

func TestTokenBudgetsDefaultAndOverride(t *testing.T) {
	home := homeWith(t, `{}`)
	read, err := readLaunch(home, "/work", nil)
	if err != nil {
		t.Fatal(err)
	}
	if read.options.ContextTokens != 200_000 || read.options.OutputTokens != 32_768 {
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
	bad := homeWith(t, `{"limits":{"context_tokens":8000,"output_tokens":8192}}`)
	if _, err := readLaunch(bad, "/work", nil); err == nil {
		t.Fatal("output budget >= context budget was accepted")
	}
}

func TestInvalidConfigurationIsRejected(t *testing.T) {
	cases := []struct {
		settings string
		args     []string
	}{
		{`{"limits":{"context_tokens":-1}}`, nil},
		{`{"limits":{"output_tokens":-5}}`, nil},
		{`{"sessions":{"keep":-3}}`, nil},
		{`{"language":"klingon"}`, nil},
		{`{"limits":{"context_token":50000}}`, nil},
		{`{}`, []string{"--context-tokens", "-5"}},
		{`{}`, []string{"--output-tokens", "-7"}},
		{`{}`, []string{"--lang", "klingon"}},
	}
	for index, one := range cases {
		home := homeWith(t, one.settings)
		if _, err := readLaunch(home, "/work", one.args); err == nil {
			t.Errorf("case %d was accepted: %s %v", index, one.settings, one.args)
		}
	}
}
