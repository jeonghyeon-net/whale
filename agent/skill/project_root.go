package skill

import (
	"os"
	"path/filepath"
)

func projectRoot(directory string) string {
	level := filepath.Clean(directory)
	for !isProjectRoot(level) && level != filepath.Dir(level) {
		level = filepath.Dir(level)
	}
	if !isProjectRoot(level) {
		return directory
	}
	return level
}

func isProjectRoot(directory string) bool {
	_, err := os.Stat(filepath.Join(directory, ".git"))
	return err == nil
}
