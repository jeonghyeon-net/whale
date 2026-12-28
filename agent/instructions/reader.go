package instructions

import (
	"errors"
	"io/fs"
	"slices"
	"strings"
	"syscall"
)

type reader struct {
	maxBytes   int
	seen       map[string]bool
	unreadable []string
}

type source struct {
	location
	text  string
	bytes int
}

func (r *reader) read(files []location) []source {
	var sources []source
	for _, file := range files {
		sources = append(sources, r.readFile(file)...)
	}
	return r.withoutRepeats(sources)
}

func (r *reader) readFile(file location) []source {
	text, bytes, err := readText(file.path, r.maxBytes)
	if isMissing(err) {
		return nil
	}
	if err != nil {
		r.unreadable = append(r.unreadable, file.name)
		return nil
	}
	return []source{{location: file, text: text, bytes: bytes}}
}

func (r *reader) withoutRepeats(sources []source) []source {
	texts := map[string]bool{}
	return slices.DeleteFunc(sources, func(source source) bool {
		text := strings.TrimSpace(source.text)
		isRepeated := texts[text] || r.seen[source.path]
		texts[text] = true
		r.seen[source.path] = true
		return isRepeated
	})
}

func isMissing(err error) bool {
	return errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ENOTDIR)
}
