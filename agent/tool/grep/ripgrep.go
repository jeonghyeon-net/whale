package grep

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

func IsAvailable() bool { return ripgrep() != "" }

func ripgrep() string {
	folders := filepath.SplitList(os.Getenv("PATH"))
	index := slices.IndexFunc(folders, hasRipgrep)
	if index < 0 {
		return installedByMise()
	}
	return filepath.Join(folders[index], "rg")
}

func hasRipgrep(folder string) bool {
	found, err := exec.LookPath(filepath.Join(folder, "rg"))
	target, _ := filepath.EvalSymlinks(found)
	return err == nil && filepath.Base(target) != "mise"
}

func installedByMise() string {
	home, _ := os.UserHomeDir()
	data := os.Getenv("MISE_DATA_DIR")
	if data == "" {
		data = filepath.Join(home, ".local", "share", "mise")
	}
	versions := filepath.Join(data, "installs", "ripgrep", "*")
	inFolder, _ := filepath.Glob(filepath.Join(versions, "*", "rg"))
	direct, _ := filepath.Glob(filepath.Join(versions, "rg"))
	found := slices.Concat(direct, inFolder)
	slices.SortFunc(found, strings.Compare)
	if len(found) == 0 {
		return ""
	}
	return found[len(found)-1]
}
