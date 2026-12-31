package ollama

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/jeonghyeon-net/whale/agent/loop"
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
		`{"accounts":[{"api_key":"k"}]}`: `an account has no "name"`,
		`{"accounts":[{"name":"a"}]}`:    `account "a" needs an "api_key"`,
		`{"accounts":[{"name":"a","url":"localhost:11434"}]}`:                  `the "url" of account "a" must look like`,
		`{"accounts":[{"name":"a","api_key":"k"},{"name":"a","api_key":"l"}]}`: `two accounts are named "a"`,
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

func TestSaveKeyKeepsConcurrentSavesAndTheLocalAccount(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ollama.json")
	names := []loop.AccountName{"a", "b", "c", "d", "e", "f", "g", "h"}
	var group sync.WaitGroup
	for _, name := range names {
		group.Go(func() {
			if err := SaveKey(path, name, "key-"+string(name)); err != nil {
				t.Error(err)
			}
		})
	}
	group.Wait()
	provider, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[loop.AccountName]bool{}
	for _, account := range provider.accounts {
		seen[account.Name] = true
	}
	for _, name := range append([]loop.AccountName{"local"}, names...) {
		if !seen[name] {
			t.Fatalf("%s is missing: %v", name, seen)
		}
	}
	if len(provider.accounts) != len(names)+1 {
		t.Fatalf("%d accounts: %v", len(provider.accounts), seen)
	}
	saved, err := readSettings(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, account := range saved.Accounts {
		if account.Name == "a" && account.APIKey != "key-a" {
			t.Fatal(account)
		}
	}
}
