package apply_patch

import "strings"

const byteOrderMark = "\ufeff"

func (o *operation) edit(content string) (string, error) {
	lineEnd := ""
	if strings.Count(content, "\r\n")*2 > strings.Count(content, "\n") {
		lineEnd = "\r"
	}
	text := strings.TrimPrefix(content, byteOrderMark)
	if text != "" && !strings.HasSuffix(text, "\n") {
		text += lineEnd + "\n"
	}
	var edited []string
	var err error
	rest := splitLines(text)
	for i := 0; i < len(o.hunks) && err == nil; i++ {
		edited, rest, err = o.hunks[i].apply(edited, rest, lineEnd)
	}
	return content[:len(content)-len(strings.TrimPrefix(content, byteOrderMark))] + joinLines(append(edited, rest...)), err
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
