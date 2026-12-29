package session

import (
	"bytes"
	"strings"
	"testing"
)

func BenchmarkReadRecords(b *testing.B) {
	line, err := (record{Assistant: &AssistantMessage{Text: strings.Repeat("a", 512)}}).encode()
	mustNot(b, err)
	file := bytes.NewReader(bytes.Repeat(line, 32))
	b.ReportAllocs()
	for b.Loop() {
		records, err := readRecords(file, 0, file.Size())
		if err != nil || len(records) != 32 {
			b.Fatalf("read %d records: %v", len(records), err)
		}
	}
}

func TestReadRecordsSection(t *testing.T) {
	line, err := (record{Assistant: &AssistantMessage{Text: "hello"}}).encode()
	mustNot(t, err)
	file := bytes.NewReader(bytes.Repeat(line, 3))
	from := int64(len(line))
	records, err := readRecords(file, from, file.Size()-1)
	mustNot(t, err)
	if len(records) != 1 || records[0].start != from || records[0].end != 2*from || records[0].Assistant.Text != "hello" {
		t.Fatalf("got %+v", records)
	}
}
