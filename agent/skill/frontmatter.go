package skill

import (
	"errors"
	"regexp"
	"strconv"
	"strings"
)

var (
	frontmatter  = regexp.MustCompile(`(?s)\A\x{FEFF}?---[ \t]*\n(.*?)\n---[ \t]*(\n|\z)`)
	doubleQuoted = regexp.MustCompile(`^"(?:[^"\\]|\\.)*"`)
	singleQuoted = regexp.MustCompile(`^'((?:[^']|'')*)'`)
)

func splitFrontmatter(text string) (header, body string, err error) {
	parts := frontmatter.FindStringSubmatch(text)
	if parts == nil {
		return "", "", errors.New("the file has no complete frontmatter")
	}
	return parts[1], text[len(parts[0]):], nil
}

func parseFields(header string) map[string]string {
	fields := map[string]string{}
	key, value := "", ""
	for line := range strings.Lines(header) {
		key, value = splitLine(line, key)
		fields[key] += " " + strings.TrimSpace(value)
	}
	for key, value := range fields {
		fields[key] = parseValue(strings.TrimSpace(value))
	}
	return fields
}

func splitLine(line, currentKey string) (key, value string) {
	key, value, found := strings.Cut(line, ":")
	isIndented := strings.HasPrefix(line, " ") || strings.HasPrefix(line, "\t")
	if !found || isIndented {
		return currentKey, line
	}
	return strings.TrimSpace(key), value
}

func parseValue(value string) string {
	if strings.HasPrefix(value, "|") || strings.HasPrefix(value, ">") {
		_, text, _ := strings.Cut(value, " ")
		return strings.TrimSpace(text)
	}
	if quoted := doubleQuoted.FindString(value); quoted != "" {
		return unquote(quoted)
	}
	if quoted := singleQuoted.FindStringSubmatch(value); quoted != nil {
		return strings.ReplaceAll(quoted[1], "''", "'")
	}
	text, _, _ := strings.Cut(" "+value, " #")
	return strings.TrimSpace(text)
}

func unquote(quoted string) string {
	text, err := strconv.Unquote(quoted)
	if err != nil {
		return strings.Trim(quoted, `"`)
	}
	return text
}
