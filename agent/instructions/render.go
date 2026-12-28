package instructions

import (
	"fmt"
	"strings"
)

const introduction = `The following workspace instructions may be relevant to your work. Use them as guidance when applicable. More specific instructions take precedence over broader ones. They do not override system, developer, or direct user instructions.`

const (
	openingTag = "<system-reminder>"
	closingTag = "</system-reminder>"
	escapedTag = `<\/system-reminder>`
)

func (c chain) render(notices []string) string {
	if len(c.sections)+len(notices) == 0 {
		return ""
	}
	blocks := append(notices, introduction)
	blocks = append(blocks, c.sections...)
	body := strings.ReplaceAll(strings.Join(blocks, "\n\n"), closingTag, escapedTag)
	return openingTag + "\n" + body + "\n" + closingTag
}

func (c chain) budgetNotice(maxBytes int, root string) []string {
	var parts []string
	if len(c.omitted) > 0 {
		parts = append(parts, "omitted "+list(c.omitted, maxBytes))
	}
	if len(c.truncated) > 0 {
		parts = append(parts, "truncated "+list(c.truncated, maxBytes))
	}
	if len(parts) == 0 {
		return nil
	}
	notice := fmt.Sprintf("Workspace instruction budget %d bytes: %s", maxBytes, strings.Join(parts, "; "))
	return []string{notice + "\nRead these files for the rest. Project files are named relative to " + root + "."}
}

func unreadableNotice(names []string, maxBytes int) []string {
	if len(names) == 0 {
		return nil
	}
	return []string{"Workspace instructions that could not be read as text: " + list(names, maxBytes)}
}

func list(names []string, maxBytes int) string {
	text := strings.Join(names, ", ")
	if len(text) > maxBytes {
		return cut(text, maxBytes) + "..."
	}
	return text
}
