package opencode

import (
	"os"
	"strings"
	"testing"
)

func TestBrokenSettingsNameTheFileAndTheProblem(t *testing.T) {
	cases := map[string]string{
		``:                "EOF",
		`{"accounts":[]}`: "empty",
		`{"accounts":[{"name":"a","api_key":"k","key":"x"}]}`:                      `"key"`,
		`{"max_silence_seconds":-1,"accounts":[{"name":"a","api_key":"k"}]}`:       "negative",
		`{"accounts":[{"api_key":"k"}]}`:                                           `"name"`,
		`{"accounts":[{"name":"a"}]}`:                                              `"api_key"`,
		`{"accounts":[{"name":"a","api_key":"k","plan":"gold"}]}`:                  `"gold"`,
		`{"accounts":[{"name":"a","api_key":"k"},{"name":"a","api_key":"other"}]}`: `two accounts are named "a"`,
	}
	for content, want := range cases {
		requireProblem(t, content, want)
	}
}

func requireProblem(t *testing.T, content, want string) {
	t.Helper()
	path := save(t, content)
	_, err := Open(path)
	if err == nil || !strings.Contains(err.Error(), want) || !strings.Contains(err.Error(), path) {
		t.Errorf("%s: got %v, want %s", content, err, want)
	}
}

func TestSettingsBecomePrivate(t *testing.T) {
	path := save(t, `{"accounts":[{"name":"a","api_key":"k"}]}`)
	mustNot(t, os.Chmod(path, 0o644))
	_, err := Open(path)
	mustNot(t, err)
	info, err := os.Stat(path)
	mustNot(t, err)
	mustEqual(t, info.Mode().Perm(), 0o600)
}

func TestPlanChoosesTheService(t *testing.T) {
	mustEqual(t, account{}.service(), service{plan: "go", url: "https://opencode.ai/inference/go"})
	mustEqual(t, account{Plan: "balance"}.service(), service{plan: "balance", url: "https://opencode.ai/inference"})
	mustEqual(t, account{URL: "http://local/"}.service().url, "http://local")
}
