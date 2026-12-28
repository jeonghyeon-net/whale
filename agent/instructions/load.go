package instructions

import (
	"os"
	"path/filepath"
)

func Load(home, directory string, maxBytes int) string {
	reader := reader{maxBytes: maxBytes, seen: map[string]bool{}}
	chain := chain{free: maxBytes}
	levels := levelsUpToRoot(directory)
	root := levels[len(levels)-1]
	for _, level := range levels {
		chain.add(reader.read(projectFiles(root, level)))
	}
	chain.add(reader.read(globalFiles(home)))
	notices := append(chain.budgetNotice(maxBytes, root), unreadableNotice(reader.unreadable, maxBytes)...)
	return chain.render(notices)
}

func levelsUpToRoot(directory string) []string {
	level := filepath.Clean(directory)
	levels := []string{level}
	for !isProjectRoot(level) && level != filepath.Dir(level) {
		level = filepath.Dir(level)
		levels = append(levels, level)
	}
	if !isProjectRoot(level) {
		return levels[:1]
	}
	return levels
}

func isProjectRoot(directory string) bool {
	_, err := os.Stat(filepath.Join(directory, ".git"))
	return err == nil
}
