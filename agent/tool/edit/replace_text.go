package edit

import (
	"errors"
	"fmt"
	"strings"
)

func (a arguments) replaceIn(content string) (edited string, count int, err error) {
	before, after := a.OldString, *a.NewString
	if usesCRLF(content) || !strings.Contains(content, before) && strings.Contains(content, toCRLF(before)) {
		before, after = toCRLF(before), toCRLF(after)
	}
	if !strings.Contains(content, before) {
		before, after = a.OldString, *a.NewString
	}
	count = strings.Count(content, before)
	if count == 0 {
		return "", 0, errors.New("old_string was not found; read the file again and copy the text exactly")
	}
	if count > 1 && !a.ReplaceAll {
		return "", 0, fmt.Errorf("old_string appears %d times; include more surrounding text or set replace_all", count)
	}
	if len(content)+count*(len(after)-len(before)) > maxFileBytes {
		return "", 0, errTooLarge
	}
	return strings.ReplaceAll(content, before, after), count, nil
}

func usesCRLF(content string) bool {
	return strings.Count(content, "\r\n")*2 > strings.Count(content, "\n")
}

func toCRLF(text string) string {
	return strings.ReplaceAll(strings.ReplaceAll(text, "\r\n", "\n"), "\n", "\r\n")
}
