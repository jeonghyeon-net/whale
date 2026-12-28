package skill

import (
	"fmt"
	"path/filepath"
	"strings"
)

const contentFormat = `<skill_content name="%s">
<skill_resources>
Base directory for this skill: %s
Resolve relative paths mentioned by this skill against the base directory before using them. Load referenced resources only as needed.
</skill_resources>

<skill_instructions>
%s
</skill_instructions>
</skill_content>`

func (s summary) load(maxBytes int) (string, error) {
	path := filepath.Join(s.folder, fileName)
	text, isCut, err := readText(path, maxBytes)
	if err != nil {
		return "", fmt.Errorf("load skill %q: %w", s.name, err)
	}
	_, body, err := splitFrontmatter(text)
	if err != nil {
		return "", fmt.Errorf("load skill %q: %w", s.name, err)
	}
	body = strings.TrimSpace(body)
	if isCut {
		nextLine := strings.Count(text, "\n") + 1
		body += fmt.Sprintf("\n\n(These instructions are cut. Read %s from line %d for the rest.)", path, nextLine)
	}
	return fmt.Sprintf(contentFormat, s.name, escaper.Replace(s.folder), body), nil
}
