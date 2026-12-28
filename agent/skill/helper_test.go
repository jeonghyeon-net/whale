package skill

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const enoughBytes = 1 << 20

func save(t testing.TB, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o640); err != nil {
		t.Fatal(err)
	}
}

func saveSkill(t testing.TB, folder, name, description string) {
	t.Helper()
	header := "---\nname: " + name + "\ndescription: " + description + "\n---\n"
	save(t, filepath.Join(folder, name, fileName), header+"Do "+description)
}

func mustLoad(t *testing.T, load func(string) (string, error), name string) string {
	t.Helper()
	text, err := load(name)
	if err != nil {
		t.Fatal(err)
	}
	return text
}

func wantError(t *testing.T, load func(string) (string, error), name, want string) {
	t.Helper()
	text, err := load(name)
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("got %.200q and error %v, want an error with %q", text, err, want)
	}
}

func wantContains(t *testing.T, text, want string) {
	t.Helper()
	if !strings.Contains(text, want) {
		t.Fatalf("got %.2000q, want it to contain %q", text, want)
	}
}

func wantSame(t *testing.T, input, got, want string) {
	t.Helper()
	if got != want {
		t.Errorf("%q: got %q, want %q", input, got, want)
	}
}
