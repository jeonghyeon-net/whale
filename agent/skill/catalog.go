package skill

import (
	"fmt"
	"slices"
	"sort"
	"strings"
	"unicode/utf8"
)

const introduction = `A skill is a reusable set of task-specific instructions. The following skills are available in this session:`

const guidance = "If the user names a skill, or the task clearly matches a skill's description, call the `skill` tool with the exact skill name before taking task actions. Load all applicable skills, then follow their full instructions. This catalog contains summaries only; do not infer or follow a skill's instructions until it has been loaded.\n" +
	"A user may also invoke a skill directly; its <skill_content> block then appears in this conversation. Follow it, and do not call the `skill` tool again for that skill."

const howToCreate = "To create a skill, write %s/<name>/SKILL.md, or %s/<name>/SKILL.md for this project only. It starts with a frontmatter that has `name` and `description`, where the description says when to use the skill; the instructions follow. The `skill` tool can load it right away."

var escaper = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;")

func (s Skills) Catalog(maxBytes int) string {
	usable, broken := s.find()
	blocks := slices.Concat(s.availableSkills(listed(usable), maxBytes), brokenSkills(broken, maxBytes))
	blocks = append(blocks, fmt.Sprintf(howToCreate, s.forAll, s.forProject))
	return "<system-reminder>\n" + strings.Join(blocks, "\n\n") + "\n</system-reminder>"
}

func (s Skills) availableSkills(skills []summary, maxBytes int) []string {
	if len(skills) == 0 {
		return nil
	}
	lines, dropped := fit(describe(skills, maxBytes), maxBytes)
	if dropped > 0 {
		folders := strings.Join(s.folders, ", ")
		lines = append(lines, fmt.Sprintf("(%d more skills are not listed here. Look for them in %s.)", dropped, folders))
	}
	list := "<available_skills>\n" + strings.Join(lines, "\n") + "\n</available_skills>"
	return {introduction, list, guidance}
}

func brokenSkills(skills []summary, maxBytes int) []string {
	var lines []string
	for _, skill := range skills {
		lines = append(lines, escaper.Replace(fmt.Sprintf("- %s: %v", skill.folder, skill.problem)))
	}
	lines, dropped := fit(lines, maxBytes)
	if dropped > 0 {
		lines = append(lines, fmt.Sprintf("(%d more)", dropped))
	}
	if len(lines) == 0 {
		return nil
	}
	return {"These skills are broken and cannot be loaded:\n" + strings.Join(lines, "\n")}
}

func listed(skills []summary) []summary {
	return slices.DeleteFunc(skills, func(skill summary) bool { return skill.isHidden })
}

func describe(skills []summary, maxBytes int) []string {
	if len(skills) == 0 {
		return nil
	}
	longest := 0
	runes := 0
	for _, skill := range skills {
		count := utf8.RuneCountInString(skill.description)
		longest = max(longest, count)
		runes += count
	}
	ends := make([]int32, 0, runes+len(skills))
	described := make([]describedSkill, len(skills))
	for index, skill := range skills {
		start := len(ends)
		ends = append(ends, 0)
		total := int32(0)
		for _, letter := range skill.description {
			total += int32(escapedRuneLen(letter))
			ends = append(ends, total)
		}
		described[index] = describedSkill{
			prefix:      "- `" + skill.name + "`: ",
			description: skill.description,
			runes:       len(ends) - start - 1,
			ends:        ends[start:len(ends):len(ends)],
		}
	}
	searchLimit := sort.Search(longest, func(limit int) bool {
		total := len(described) - 1
		for _, skill := range described {
			total += skill.length(limit + 1)
			if total > maxBytes {
				return true
			}
		}
		return total > maxBytes
	})
	lines := make([]string, len(described))
	for index, skill := range described {
		lines[index] = skill.line(searchLimit)
	}
	return lines
}

type describedSkill struct {
	prefix      string
	description string
	runes       int
	ends        []int32
}

func (skill describedSkill) length(limit int) int {
	limit = max(limit, len("..."))
	if skill.runes <= limit {
		return len(skill.prefix) + int(skill.ends[skill.runes])
	}
	return len(skill.prefix) + int(skill.ends[limit-len("...")]) + len("...")
}

func (skill describedSkill) line(limit int) string {
	limit = max(limit, len("..."))
	var line strings.Builder
	line.Grow(skill.length(limit))
	line.WriteString(skill.prefix)
	remaining := skill.runes
	if remaining > limit {
		remaining = limit - len("...")
	} else {
		remaining = -1
	}
	for _, letter := range skill.description {
		if remaining == 0 {
			break
		}
		writeEscaped(&line, letter)
		if remaining > 0 {
			remaining--
		}
	}
	if remaining == 0 {
		line.WriteString("...")
	}
	return line.String()
}

func escapedRuneLen(letter rune) int {
	switch letter {
	case '&':
		return 5
	case '<', '>':
		return 4
	default:
		return utf8.RuneLen(letter)
	}
}

func writeEscaped(line *strings.Builder, letter rune) {
	switch letter {
	case '&':
		line.WriteString("&amp;")
	case '<':
		line.WriteString("&lt;")
	case '>':
		line.WriteString("&gt;")
	default:
		line.WriteRune(letter)
	}
}

func shorten(description string, limit int) string {
	limit = max(limit, len("..."))
	if utf8.RuneCountInString(description) <= limit {
		return description
	}
	return string([]rune(description)[:limit-len("...")]) + "..."
}
