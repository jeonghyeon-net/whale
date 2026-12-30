package session

import (
	"bufio"
	"io"
	"iter"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

type Speaker string

const (
	User      Speaker = "User"
	Assistant Speaker = "Assistant"
	ToolSaid  Speaker = "Tool result"
)

type Said struct {
	Speaker   Speaker
	Time      time.Time
	Text      string
	ToolCalls []ToolCall
}

func Transcript(logPath string) iter.Seq2[Said, error] {
	return func(yield func(Said, error) bool) { readTranscript(logPath, yield) }
}

func readTranscript(logPath string, yield func(Said, error) bool) {
	files, err := openLineage(filepath.Dir(logPath), fileName(filepath.Base(logPath)), 1<<62)
	if err != nil {
		yield({}, err)
		return
	}
	defer files.close()
	files.transcript(yield)
}

func (l lineage) transcript(yield func(Said, error) bool) {
	wantsMore := true
	for index := 0; wantsMore && index < len(l); index++ {
		wantsMore = l[index].transcript(yield)
	}
}

func (a ancestor) transcript(yield func(Said, error) bool) (wantsMore bool) {
	lines := bufio.NewReader(io.NewSectionReader(a.file, 0, a.end))
	line, err := lines.ReadBytes('\n')
	for wantsMore = true; wantsMore && err == nil; line, err = lines.ReadBytes('\n') {
		said := readSaid(line)
		wantsMore = said.isEmpty() || yield(said, nil)
	}
	if wantsMore && err != io.EOF {
		return yield({}, err)
	}
	return wantsMore
}

func (s Said) isEmpty() bool { return s.Text == "" && len(s.ToolCalls) == 0 }

func readSaid(line []byte) Said {
	read, err := decodeRecord(line)
	switch {
	case err != nil:
	case read.User != nil && !read.User.IsNotice && !isReminder(read.User.text()):
		return {Speaker: User, Time: read.Time, Text: describeContent(read.User.Content)}
	case read.Assistant != nil:
		return {Speaker: Assistant, Time: read.Time, Text: strings.TrimSpace(read.Assistant.Text), ToolCalls: read.Assistant.ToolCalls}
	case read.ToolResult != nil:
		return {Speaker: ToolSaid, Time: read.Time, Text: describeContent(read.ToolResult.Content)}
	}
	return {}
}

func describeContent(content []Content) string {
	var parts []string
	for _, one := range content {
		parts = append(parts, one.Text, describeFile(one.File))
	}
	isEmpty := func(part string) bool { return part == "" }
	return strings.TrimSpace(strings.Join(slices.DeleteFunc(parts, isEmpty), "\n"))
}

func describeFile(file File) string {
	if len(file.Data) == 0 {
		return ""
	}
	return "[attached " + string(file.MediaType) + "]"
}
