package glob

import (
	"encoding/json/jsontext"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPatternsAreExplainedInsteadOfFindingNothing(t *testing.T) {
	if !IsAvailable() {
		t.Skip("rg is not installed")
	}
	directory := t.TempDir()
	os.Mkdir(filepath.Join(directory, "real"), 0o700)
	os.WriteFile(filepath.Join(directory, "real/a.ts"), nil, 0o600)
	os.Symlink("real", filepath.Join(directory, "link"))
	for arguments, want := range map[string]string{
		`{"pattern":"./real/*.ts"}`:          "real/a.ts",
		`{"pattern":"*.ts","path":"link"}`:   "real/a.ts",
		`{"pattern":"*.js,*.css"}`:           "one glob",
		`{"pattern":"/tmp/*.ts"}`:            "below path",
		`{"pattern":"../*.ts"}`:              "below path",
		`{"pattern":"*","path":"real/a.ts"}`: "is a file",
	} {
		wantAnswer(t, directory, arguments, want)
	}
}

func wantAnswer(t *testing.T, directory, arguments, want string) {
	t.Helper()
	text, err := Tool{Directory: directory, MaxOutputBytes: 1000}.Run(t.Context(), jsontext.Value(arguments))
	if err != nil {
		text = err.Error()
	}
	if !strings.Contains(text, want) {
		t.Errorf("%s: %s", arguments, text)
	}
}
