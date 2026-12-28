package session

import (
	"os"
	"path/filepath"
	"strings"
	"time"
)

// TranscriptEntry is one human-readable message in a stored session.
type TranscriptEntry struct {
	Role      string
	Time      time.Time
	Text      string
	ToolCalls []TranscriptToolCall
}

type TranscriptToolCall struct {
	Name      string
	Arguments string
}

// SessionID returns the short stable id shown by the sessions tool and used
// by command-line session selection.
func SessionID(path string) string {
	name := filepath.Base(path)
	if name == string(mainFile) {
		return filepath.Base(filepath.Dir(path))
	}
	return strings.TrimSuffix(name, string(fileExtension))
}

// Transcript reads the visible user, assistant, and tool-result messages of
// a session, including inherited messages from parent forks.
func Transcript(path string) ([]TranscriptEntry, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	files, err := openLineage(filepath.Dir(path), fileName(filepath.Base(path)), info.Size())
	if err != nil {
		return nil, err
	}
	defer files.close()
	var entries []TranscriptEntry
	for _, ancestor := range files {
		records, err := readRecords(ancestor.file, 0, ancestor.end)
		if err != nil {
			return nil, err
		}
		for _, placed := range records {
			read := placed.record
			switch {
			case read.User != nil:
				text := messageText(read.User.Content)
				if strings.TrimSpace(text) == "" || strings.HasPrefix(text, "<system-reminder>") {
					continue
				}
				entries = append(entries, TranscriptEntry{Role: "user", Time: read.Time, Text: text})
			case read.Assistant != nil:
				var calls []TranscriptToolCall
				for _, call := range read.Assistant.ToolCalls {
					calls = append(calls, TranscriptToolCall{Name: string(call.Name), Arguments: string(call.Arguments)})
				}
				if strings.TrimSpace(read.Assistant.Text) == "" && len(calls) == 0 {
					continue
				}
				entries = append(entries, TranscriptEntry{Role: "assistant", Time: read.Time, Text: read.Assistant.Text, ToolCalls: calls})
			case read.ToolResult != nil:
				text := messageText(read.ToolResult.Content)
				if strings.TrimSpace(text) == "" {
					continue
				}
				entries = append(entries, TranscriptEntry{Role: "tool", Time: read.Time, Text: text})
			}
		}
	}
	return entries, nil
}

func messageText(contents []Content) string {
	var parts []string
	for _, content := range contents {
		if content.Text != "" {
			parts = append(parts, content.Text)
		}
		if len(content.File.Data) > 0 {
			mediaType := string(content.File.MediaType)
			if mediaType == "" {
				mediaType = "file"
			}
			parts = append(parts, "[attached "+mediaType+"]")
		}
	}
	return strings.Join(parts, "\n")
}
