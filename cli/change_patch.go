package main

import (
	"slices"
	"strings"
)

type patchReader struct {
	feed   *feed
	path   string
	hunk   change
	result change
	files  map[string][]string
}

func (f *feed) patchedLines(patch string) change {
	reader := &patchReader{feed: f}
	for _, line := range splitLines(patch) {
		reader.read(line)
	}
	reader.endHunk()
	if reader.result.count(headerLine) == 1 && len(reader.result) > 1 {
		return slices.DeleteFunc(reader.result, func(line changedLine) bool { return line.mark == headerLine })
	}
	return reader.result
}

func (r *patchReader) read(line string) {
	header, path, isFile := strings.Cut(line, " File: ")
	switch {
	case isFile && strings.HasPrefix(header, "*** "):
		r.endHunk()
		r.path = strings.TrimSpace(path)
		r.result = append(r.result, {mark: headerLine, text: say.patchActions[strings.TrimPrefix(header, "*** ")] + " " + r.path})
	case strings.HasPrefix(line, "*** Move to: "):
		r.path = strings.TrimSpace(strings.TrimPrefix(line, "*** Move to: "))
		r.result = append(r.result, {mark: headerLine, text: "  → " + r.path})
	case strings.HasPrefix(line, "***"):
	case strings.HasPrefix(line, "@@"):
		r.endHunk()
	case line == "":
		r.hunk = append(r.hunk, {mark: keptLine})
	default:
		r.hunk = append(r.hunk, {mark: mark(line[:1]), text: line[1:]})
	}
}

func (r *patchReader) endHunk() {
	if len(r.hunk) == 0 {
		return
	}
	r.result = append(r.result, r.feed.withPlaceLines(r.linesFor(r.path), r.hunk)...)
	r.hunk = nil
}

func (r *patchReader) linesFor(path string) []string {
	if r.files == nil {
		r.files = map[string][]string{}
	}
	if lines, ok := r.files[path]; ok {
		return lines
	}
	lines := r.feed.fileLines(path)
	r.files[path] = lines
	return lines
}
