package glob

import (
	"os"
	"path/filepath"
	"testing"
)

func TestTheShimOfMiseIsNotUsed(t *testing.T) {
	root := t.TempDir()
	shims, installed := filepath.Join(root, "shims"), filepath.Join(root, "installs", "ripgrep", "16.0.0", "ripgrep-16")
	for _, folder := range []string{shims, installed} {
		os.MkdirAll(folder, 0o700)
	}
	mise, real := filepath.Join(root, "mise"), filepath.Join(installed, "rg")
	os.WriteFile(mise, nil, 0o700)
	os.WriteFile(real, nil, 0o700)
	os.Symlink(mise, filepath.Join(shims, "rg"))
	t.Setenv("PATH", shims)
	t.Setenv("MISE_DATA_DIR", root)
	if found := ripgrep(); found != real {
		t.Fatalf("got %q, want %q", found, real)
	}
	t.Setenv("PATH", shims+string(os.PathListSeparator)+installed)
	t.Setenv("MISE_DATA_DIR", t.TempDir())
	if found := ripgrep(); found != real {
		t.Fatalf("got %q, want %q", found, real)
	}
}
