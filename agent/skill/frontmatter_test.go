package skill

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestDescriptionForms(t *testing.T) {
	forms := map[string]string{
		"plain":                        "plain",
		"use when: a task # comment":   "use when: a task",
		"plain\n  goes on":             "plain goes on",
		"\n  starts below":             "starts below",
		`"a \"b\" # c: \u00e9" # note`: `a "b" # c: é`,
		"\"two\n  lines\"":             "two lines",
		`"bad \d escape"`:              `bad \d escape`,
		`'it''s # fine' # note`:        "it's # fine",
		">\n  folded: text\n\n  # end": "folded: text # end",
		">-\n  folded\n  text":         "folded text",
		"|\n  literal\n  text":         "literal text",
	}
	for written, want := range forms {
		header := "description: " + written + "\nmetadata:\n  description: nested"
		got := strings.Join(strings.Fields(parseFields(header)["description"]), " ")
		wantSame(t, written, got, want)
	}
}

func TestFrontmatterWithWindowsLineEndings(t *testing.T) {
	home := t.TempDir()
	content := "\uFEFF---\r\nname: windows\r\ndescription: >-\r\n  one\r\n  two\r\n---  \r\n\r\nfirst\r\nsecond\r\n"
	save(t, filepath.Join(home, ".whale/skills/windows", fileName), content)
	skills := New(home, "/missing", enoughBytes)
	wantContains(t, skills.Catalog(enoughBytes), "- `windows`: one two\n")
	wantContains(t, mustLoad(t, skills.LoadForModel, "windows"), "<skill_instructions>\nfirst\nsecond\n</skill_instructions>")
}
