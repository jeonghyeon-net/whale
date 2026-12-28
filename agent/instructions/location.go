package instructions

import (
	"path/filepath"
	"strings"
)

type location struct {
	path string
	name string
}

func globalFiles(home string) []location {
	return []location{
		{path: filepath.Join(home, ".claude/CLAUDE.md"), name: "~/.claude/CLAUDE.md"},
		{path: filepath.Join(home, ".whale/AGENTS.md"), name: "~/.whale/AGENTS.md"},
		{path: filepath.Join(home, ".agents/AGENTS.md"), name: "~/.agents/AGENTS.md"},
	}
}

func projectFiles(root, level string) []location {
	var files []location
	for _, fileName := range []string{"AGENTS.md", "CLAUDE.md", "AGENTS.local.md", "CLAUDE.local.md"} {
		path := filepath.Join(level, fileName)
		name := strings.TrimPrefix(strings.TrimPrefix(path, root), "/")
		files = append(files, {path: path, name: name})
	}
	return files
}
