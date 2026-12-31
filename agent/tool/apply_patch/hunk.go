package apply_patch

import (
	"errors"
	"fmt"
	"strings"
)

type mark byte

const (
	kept    mark = ' '
	added   mark = '+'
	removed mark = '-'
)

type hunkLine struct {
	mark     mark
	text     string
	isUnsure bool
}

type hunk struct {
	anchor  string
	lines   []hunkLine
	isAtEnd bool
}

func (h *hunk) read(line string) error {
	switch {
	case strings.TrimSpace(line) == "*** End of File":
		h.isAtEnd = true
	case line == "":
		h.lines = append(h.lines, {mark: kept, isUnsure: true})
	case strings.IndexByte(" +-", line[0]) >= 0:
		h.lines = append(h.lines, {mark: mark(line[0]), text: line[1:]})
	default:
		return errors.New("expected a context (' '), added ('+') or removed ('-') line, or @@")
	}
	return nil
}

func (h *hunk) oldLines() []string {
	old := make([]string, 0, len(h.lines))
	for _, line := range h.lines {
		if !line.isAdded() {
			old = append(old, line.text)
		}
	}
	return old
}

func (l hunkLine) isAdded() bool { return l.mark == added }

func (h *hunk) hasOldLines() bool {
	for _, line := range h.lines {
		if !line.isAdded() {
			return true
		}
	}
	return false
}

func (h *hunk) apply(edited, lines []string, lineEnd string) (applied, rest []string, err error) {
	start, err := h.find(lines)
	if err != nil {
		return nil, nil, err
	}
	edited, rest = append(edited, lines[:start]...), lines[start:]
	for _, line := range h.lines {
		edited, rest = line.apply(edited, rest, lineEnd)
	}
	return edited, rest, nil
}

func (l hunkLine) apply(edited, old []string, lineEnd string) ([]string, []string) {
	switch l.mark {
	case added:
		return append(edited, l.text+lineEnd), old
	case kept:
		return append(edited, old[0]), old[1:]
	}
	return edited, old[1:]
}

func (h *hunk) find(lines []string) (int, error) {
	from, err := h.findAnchor(lines)
	old := h.oldLines()
	if err == nil && len(old) == 0 && h.isAtEnd {
		return len(lines), nil
	}
	if err != nil || len(old) == 0 {
		return from, err
	}
	if h.isAtEnd {
		from = max(from, len(lines)-len(old))
	}
	found := seek(lines, old, from)
	if h.isUnsureOf(found, lines, old, from) {
		return 0, errors.New("the empty last line of this part makes it match another place; remove that line, or write it with a leading space if the file has it")
	}
	if found < 0 && h.dropLastBlank() {
		found = seek(lines, old[:len(old)-1], from)
	}
	if found < 0 {
		return 0, fmt.Errorf("these lines were not found; read the file again and copy them exactly:\n%s", strings.Join(old, "\n"))
	}
	return found, nil
}

func (h *hunk) isUnsureOf(found int, lines, old []string, from int) bool {
	last := len(old) - 1
	return found >= 0 && last > 0 && h.lines[len(h.lines)-1].isUnsure && seek(lines, old[:last], from) != found
}

func (h *hunk) findAnchor(lines []string) (int, error) {
	if h.anchor == "" && !h.hasOldLines() {
		return len(lines), nil
	}
	if h.anchor == "" {
		return 0, nil
	}
	found := seek(lines, []string{h.anchor}, 0)
	if found < 0 {
		return 0, fmt.Errorf("the line after @@ was not found: %s", h.anchor)
	}
	return found + 1, nil
}

func (h *hunk) dropLastBlank() bool {
	last := len(h.lines) - 1
	isBlank := h.lines[last].mark == kept && h.lines[last].text == ""
	if isBlank {
		h.lines = h.lines[:last]
	}
	return isBlank
}
