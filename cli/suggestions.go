package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"
)

type suggestions struct {
	start   int
	choices []choice
	current int
}

func (s *suggestions) move(pressed keyName) (hasMoved bool) {
	step := 1
	if pressed == keyUp {
		step = -1
	}
	s.current = max(0, min(s.current+step, len(s.choices)-1))
	return len(s.choices) > 0
}

func (s suggestions) view(columns, maxRows int) []string {
	first := max(0, min(s.current-maxRows/2, len(s.choices)-maxRows))
	widest := 0
	for _, one := range s.choices {
		widest = max(widest, textWidth(one.label))
	}
	var lines []string
	for at := first; at < min(first+maxRows, len(s.choices)); at++ {
		shown := s.choices[at]
		shown.label = padded(shown.label, min(widest, columns/3))
		lines = append(lines, shown.row("", at == s.current, columns))
	}
	return lines
}

func (c *chat) acceptSuggestion() {
	if len(c.suggested.choices) == 0 {
		return
	}
	accepted := c.suggested.choices[c.suggested.current].label
	if !strings.HasSuffix(accepted, "/") {
		accepted += " "
	}
	c.editor.set(string(c.editor.text[:c.suggested.start]) + accepted)
	c.suggested = c.suggest()
}

func (c *chat) suggest() suggestions {
	text := c.editor.String()
	if c.editor.cursor < len(c.editor.text) {
		return {}
	}
	if name, isCommand := strings.CutPrefix(text, "/"); isCommand && !strings.ContainsAny(name, "/ \n") {
		return {choices: commandChoices(c.commandsStartingWith(name))}
	}
	start, path, isReference := lastReference(text)
	if !isReference {
		return {}
	}
	options := c.launch.options
	return {start: utf8.RuneCountInString(text[:start]), choices: filesStartingWith(options.Home, options.Directory, path)}
}

func lastReference(text string) (start int, path string, isReference bool) {
	quoted := strings.LastIndex(text, `@"`)
	if quoted >= 0 && !strings.Contains(text[quoted+len(`@"`):], `"`) {
		return quoted, text[quoted+len(`@"`):], true
	}
	start = strings.LastIndexAny(text, " \t\n") + 1
	path, isReference = strings.CutPrefix(text[start:], "@")
	return start, path, isReference
}

func filesStartingWith(home, directory, path string) []choice {
	folder, prefix := filepath.Split(path)
	entries, _ := os.ReadDir(resolve(home, directory, folder))
	var files []choice
	for _, entry := range slices.DeleteFunc(entries, func(one os.DirEntry) bool { return !isWanted(one.Name(), prefix) }) {
		files = append(files, {label: reference(folder+entry.Name(), entry.IsDir())})
	}
	return files
}

func isWanted(name, prefix string) bool {
	isHidden := strings.HasPrefix(name, ".") && !strings.HasPrefix(prefix, ".")
	return !isHidden && strings.HasPrefix(strings.ToLower(name), strings.ToLower(prefix))
}

func resolve(home, directory, folder string) string {
	if rest, isAtHome := strings.CutPrefix(folder, "~/"); isAtHome {
		return filepath.Join(home, rest)
	}
	if filepath.IsAbs(folder) {
		return folder
	}
	return filepath.Join(directory, folder)
}

func reference(path string, isFolder bool) string {
	hasSpace := strings.ContainsAny(path, " \t")
	switch {
	case hasSpace && isFolder:
		return `@"` + path + "/"
	case hasSpace:
		return `@"` + path + `"`
	case isFolder:
		return "@" + path + "/"
	}
	return "@" + path
}
