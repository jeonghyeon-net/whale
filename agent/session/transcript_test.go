package session

import (
	"slices"
	"strings"
	"testing"
)

func TestTranscriptIncludesInheritedMessages(t *testing.T) {
	parent := mustCreate(t, testOptions(instantSummary))
	mustAppend(t, parent, userText("question"), assistantCalls("answer", "1"), toolResult("1", "output"))
	forked, err := parent.ForkForUser(testOptions(instantSummary))
	mustNot(t, err)
	defer forked.Close()
	mustAppend(t, parent, userText("after the fork"))
	mustAppend(t, forked, userText(reminderStart), userText("fork question"))
	var said []string
	for one, err := range Transcript(forked.Path()) {
		mustNot(t, err)
		said = append(said, string(one.Speaker)+": "+one.Text)
	}
	if !slices.Equal(said, []string{"User: question", "Assistant: answer", "Tool result: output", "User: fork question"}) {
		t.Fatalf("got %q", said)
	}
	if ID(parent.Path()) == ID(forked.Path()) {
		t.Fatal("the fork has the id of its parent")
	}
}

func TestTranscriptLeavesOutNotices(t *testing.T) {
	created := mustCreate(t, testOptions(instantSummary))
	notice := userText("[system notice]\nloaded the context")
	notice.IsNotice = true
	mustAppend(t, created, notice, userText("question"))
	var said []string
	for one, err := range Transcript(created.Path()) {
		mustNot(t, err)
		said = append(said, string(one.Speaker)+": "+one.Text)
	}
	if !slices.Equal(said, []string{"User: question"}) {
		t.Fatalf("got %q", said)
	}
}

func TestTranscriptShowsAttachmentsWithoutDecodingData(t *testing.T) {
	line := `{"time":"2026-01-02T03:04:05Z","user":{"content":[{"text":"look","file":{"media_type":"image/png","data":"not base64!"}}]}}`
	got := readSaid([]byte(line))
	if got.Speaker != User || got.Text != "look\n[attached image/png]" {
		t.Fatalf("got %+v", got)
	}
	emptyCompact := `{"user":{"content":[{"text":"plain","file":{"media_type":"image/png","data":""}}]}}`
	if got := readSaid([]byte(emptyCompact)); got.Text != "plain" {
		t.Fatalf("compact empty data: got %+v", got)
	}
	emptyPretty := "{\n  \"user\": {\n    \"content\": [\n      {\n        \"text\": \"plain\",\n        \"file\": {\n          \"media_type\": \"image/png\",\n          \"data\" : \"\"\n        }\n      }\n    ]\n  }\n}"
	if got := readSaid([]byte(emptyPretty)); got.Text != "plain" {
		t.Fatalf("pretty empty data: got %+v", got)
	}
	huge := `{"user":{"content":[{"text":"huge","file":{"media_type":"application/octet-stream","data":"` + strings.Repeat("A", 1<<20) + `"}}]}}`
	if got := readSaid([]byte(huge)); got.Text != "huge\n[attached application/octet-stream]" {
		t.Fatalf("huge data: got %+v", got)
	}
}

func TestTranscriptStopsWhenYieldReturnsFalse(t *testing.T) {
	created := mustCreate(t, testOptions(instantSummary))
	mustAppend(t, created, userText("one"), assistantCalls("two"), userText("three"))
	count := 0
	for _, err := range Transcript(created.Path()) {
		mustNot(t, err)
		count++
		if count == 1 {
			break
		}
	}
	if count != 1 {
		t.Fatalf("visited %d records", count)
	}
}
