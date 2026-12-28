package apply_patch

import (
	"os"
	"path/filepath"
	"strings"
)

func (t Tool) resolve(path string) string {
	path = expandHome(path)
	if filepath.IsAbs(path) {
		return filepath.Clean(path)
	}
	return filepath.Join(t.Directory, path)
}

func expandHome(path string) string {
	home, err := os.UserHomeDir()
	if err == nil && (path == "~" || strings.HasPrefix(path, "~/")) {
		return home + path[1:]
	}
	return path
}

func (t Tool) touchedBy(operation *operation) []string {
	path := t.resolve(operation.path)
	target, err := filepath.EvalSymlinks(path)
	if operation.action != update || err != nil {
		target = withRealDirectory(path)
	}
	if operation.moveTo == "" {
		return []string{target}
	}
	return []string{target, withRealDirectory(t.resolve(operation.moveTo))}
}

func withRealDirectory(path string) string {
	directory, err := filepath.EvalSymlinks(filepath.Dir(path))
	if err != nil {
		return path
	}
	return filepath.Join(directory, filepath.Base(path))
}
