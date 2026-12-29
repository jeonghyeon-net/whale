package grep

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func search(t *testing.T, content, arguments string) (string, error) {
	if !IsAvailable() {
		t.Skip("rg is not installed")
	}
	directory := t.TempDir()
	if err := os.WriteFile(filepath.Join(directory, "a.go"), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return Tool{Directory: directory, MaxOutputBytes: 500}.Run(t.Context(), []byte(arguments))
}

func TestMatchesCarryTheirLineNumbers(t *testing.T) {
	cases := map[string]string{
		`{"pattern":"^b"}`:                    "./a.go\n2:bee",
		`{"pattern":"bee","path":"a.go"}`:     "2:bee",
		`{"pattern":"bee","include":"*.txt"}`: "No matches found (hidden and gitignored files are skipped unless path names the file)",
		`{"pattern":"-x"}`:                    "./a.go\n3:-x",
	}
	for arguments, want := range cases {
		requireFound(t, arguments, want)
	}
}

func requireFound(t *testing.T, arguments, want string) {
	found, err := search(t, "a\nbee\n-x\n", arguments)
	if err != nil || found != want {
		t.Errorf("%s: %q, %v", arguments, found, err)
	}
}

func TestTooManyMatchesAreCut(t *testing.T) {
	found, err := search(t, strings.Repeat("bee\n", 1000), `{"pattern":"bee"}`)
	if err != nil || len(found) > 600 || !strings.Contains(found, "[there is more") {
		t.Fatal(found, err)
	}
}

func TestBrokenPatternIsExplained(t *testing.T) {
	_, err := search(t, "", `{"pattern":"("}`)
	if err == nil || !strings.Contains(err.Error(), "regex parse error") {
		t.Fatal(err)
	}
}
