package ollama

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMissingSettingsUseTheLocalOllama(t *testing.T) {
	provider, err := Open(filepath.Join(t.TempDir(), "ollama.json"))
	if err != nil || len(provider.accounts) != 1 || provider.accounts[0] != (account{Name: "local", URL: localURL}) {
		t.Fatal(provider, err)
	}
}

func TestSettingsBecomePrivateAndDefaultToTheCloud(t *testing.T) {
	path := writeSettings(t, `{"accounts":[{"name":"main","api_key":"k"}]}`)
	provider, err := Open(path)
	if err != nil || provider.accounts[0].URL != cloudURL {
		t.Fatal(provider, err)
	}
	if info, err := os.Stat(path); err != nil || info.Mode().Perm() != 0o600 {
		t.Fatal(info.Mode(), err)
	}
}

func TestBrokenSettingsSayWhatToFix(t *testing.T) {
	cases := map[string]string{
		``:                               "EOF",
		`{"accounts":[]}`:                "at least one account",
		`{"accounts":[{"nam":"a"}]}`:     "nam",
		`{"accounts":[{"api_key":"k"}]}`: `account 1 needs a "name"`,
		`{"accounts":[{"name":"a"}]}`:    `account "a" needs an "api_key"`,
		`{"accounts":[{"name":"a","url":"localhost:11434"}]}`:                  `the "url" of account "a" must look like`,
		`{"accounts":[{"name":"a","api_key":"k"},{"name":"a","api_key":"l"}]}`: `the account name "a" is used twice`,
	}
	for content, want := range cases {
		path := writeSettings(t, content)
		_, err := Open(path)
		requireMentions(t, err, path)
		requireMentions(t, err, want)
	}
}

func requireMentions(t *testing.T, err error, want string) {
	t.Helper()
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("got %v, want %s", err, want)
	}
}
