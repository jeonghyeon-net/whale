package apply_patch

import "strings"

func (o *operation) edit(content string) (string, error) {
	lineEnd := ""
	if strings.Count(content, "\r\n")*2 > strings.Count(content, "\n") {
		lineEnd = "\r"
	}
	var edited []string
	var err error
	rest := splitLines(content)
	for i := 0; i < len(o.hunks) && err == nil; i++ {
		edited, rest, err = o.hunks[i].apply(edited, rest, lineEnd)
	}
	return joinLines(append(edited, rest...)), err
}

func splitLines(content string) []string {
	if content == "" {
		return nil
	}
	return strings.Split(strings.TrimSuffix(content, "\n"), "\n")
}

func joinLines(lines []string) string {
	if len(lines) == 0 {
		return ""
	}
	return strings.Join(lines, "\n") + "\n"
}
