package session

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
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
	files, err := openLineage(filepath.Dir(logPath), fileName(filepath.Base(logPath)), unboundedEnd)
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
	wantsMore = true
	err := scanLinesWhile(a.file, 0, a.end, func(line []byte, _, _ int64) bool {
		said := readSaid(line)
		wantsMore = said.isEmpty() || yield(said, nil)
		return wantsMore
	})
	if !wantsMore {
		return false
	}
	if err != nil {
		return yield({}, err)
	}
	return true
}

func (s Said) isEmpty() bool { return s.Text == "" && len(s.ToolCalls) == 0 }

func readSaid(line []byte) Said {
	var read transcriptRecord
	if err := json.Unmarshal(line, &read, acceptBrokenText); err != nil {
		return {}
	}
	switch {
	case read.User != nil && !read.User.IsNotice && !isReminder(read.User.text()):
		return {Speaker: User, Time: read.Time, Text: describeTranscriptContent(read.User.Content)}
	case read.Assistant != nil:
		return {Speaker: Assistant, Time: read.Time, Text: strings.TrimSpace(read.Assistant.Text), ToolCalls: read.Assistant.ToolCalls}
	case read.ToolResult != nil:
		return {Speaker: ToolSaid, Time: read.Time, Text: describeTranscriptContent(read.ToolResult.Content)}
	}
	return {}
}

type transcriptRecord struct {
	User       *transcriptUser       `json:"user,omitzero"`
	Assistant  *AssistantMessage     `json:"assistant,omitzero"`
	ToolResult *transcriptToolResult `json:"tool_result,omitzero"`
	Time       time.Time             `json:"time"`
}

type transcriptUser struct {
	Content  []transcriptContent `json:"content"`
	IsNotice bool                `json:"is_notice,omitzero"`
}

type transcriptToolResult struct {
	Content []transcriptContent `json:"content"`
}

func (m transcriptUser) text() string {
	var texts []string
	for _, part := range m.Content {
		texts = append(texts, part.Text)
	}
	return strings.Join(texts, "\n")
}

type transcriptContent struct {
	Text string         `json:"text,omitzero"`
	File transcriptFile `json:"file,omitzero"`
}

type transcriptFile struct {
	MediaType MediaType    `json:"media_type"`
	Data      attachedData `json:"data"`
}

type attachedData bool

func (a *attachedData) UnmarshalJSONFrom(decoder *jsontext.Decoder) error {
	kind := decoder.PeekKind()
	empty := false
	if kind == '"' {
		buffer := decoder.UnreadBuffer()
		index := 0
		for index < len(buffer) && (buffer[index] == ' ' || buffer[index] == '\t' || buffer[index] == '\n' || buffer[index] == '\r' || buffer[index] == ':' || buffer[index] == ',') {
			index++
		}
		empty = index+1 < len(buffer) && buffer[index] == '"' && buffer[index+1] == '"'
	}
	if err := decoder.SkipValue(); err != nil {
		return err
	}
	*a = attachedData(kind == '"' && !empty)
	return nil
}

func describeTranscriptContent(content []transcriptContent) string {
	var parts []string
	for _, one := range content {
		parts = append(parts, one.Text, describeTranscriptFile(one.File))
	}
	isEmpty := func(part string) bool { return part == "" }
	return strings.TrimSpace(strings.Join(slices.DeleteFunc(parts, isEmpty), "\n"))
}

func describeTranscriptFile(file transcriptFile) string {
	if !file.Data {
		return ""
	}
	return "[attached " + string(file.MediaType) + "]"
}
