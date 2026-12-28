package openai

import (
	"os"
	"path/filepath"
	"testing"
)

func TestBrokenSettingsNameTheFile(t *testing.T) {
	broken := map[string]string{
		`{"accounts":[{"name":"a","api_key":`: "EOF",
		``:                                    "EOF",
		`{"accounts":[{"name":"a","apikey":"x"}]}`:                                            "apikey",
		`{"accounts":[{"name":"","api_key":"x"}]}`:                                            "needs a name",
		`{"accounts":[{"name":"a","api_key":"x"},{"name":"a","api_key":"y"}]}`:                "two accounts",
		`{"accounts":[{"name":"a"}]}`:                                                         "either api_key or chatgpt",
		`{"accounts":[{"name":"a","api_key":"x","chatgpt":{"client_id":"c","subject":"s"}}]}`: "either api_key or chatgpt",
	}
	path := filepath.Join(t.TempDir(), "openai.json")
	for text, want := range broken {
		mustNot(t, os.WriteFile(path, []byte(text), 0o600))
		_, err := Open(path)
		wantError(t, err, want)
		wantError(t, err, path)
	}
}

func TestOpenHidesTheKeys(t *testing.T) {
	path := startFake(t).save(t, keyAccount("a"))
	mustNot(t, os.Chmod(path, 0o644))
	mustOpen(t, path)
	info, err := os.Stat(path)
	mustNot(t, err)
	if info.Mode().Perm() != 0o600 {
		t.Fatal(info.Mode())
	}
}

func TestProviderWithoutAccountsAsksForOne(t *testing.T) {
	path := filepath.Join(t.TempDir(), "folder", "openai.json")
	provider := mustOpen(t, path)
	want := "sign in or add an api key in " + path

	_, err := provider.Model(t.Context(), {ID: "gpt-6"})
	wantError(t, err, want)
	_, err = provider.Models(t.Context())
	wantError(t, err, want)
	_, err = (&Model{provider: provider}).Reply(t.Context(), ask())
	wantError(t, err, want)
	if usage := provider.Usage(t.Context()); len(usage) != 0 {
		t.Fatal(usage)
	}
}
