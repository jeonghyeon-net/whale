package openai_chat_completions

import (
	"strings"
	"testing"
)

func readOne(line string) (Chunk, *Error) {
	reader := newChunkReader(strings.NewReader("data: " + line + "\n\n"))
	reader.next()
	return reader.received.Chunk, reader.err
}

func TestReaderAcceptsSloppyChunks(t *testing.T) {
	lines := []string{
		"{\"choices\":[{\"delta\":{\"content\":\"\xf0\x9f\"}}]}",
		`{"choices":[{"delta":{"content":"\ud83d"}}]}`,
		`{"choices":[{"delta":{"content":"a","content":"b"}}]}`,
		`{"choices":[{"delta":{"content":null,"tool_calls":null},"finish_reason":null}],"usage":null,"error":null}`,
	}
	for _, line := range lines {
		_, err := readOne(line)
		requireNoError(t, line, err)
	}
}

func requireNoError(t *testing.T, line string, err *Error) {
	if err != nil {
		t.Errorf("%s: %v", line, err)
	}
}

func TestInterruptedAnswerIsAnError(t *testing.T) {
	for _, reason := range []string{"error", "network_error"} {
		_, err := readOne(`{"choices":[{"delta":{},"finish_reason":"` + reason + `"}]}`)
		requireKind(t, err, err.Kind, ErrorKindServer)
	}
}

func TestReaderRefusesAnOversizedLine(t *testing.T) {
	_, err := readOne(strings.Repeat("a", maxLineBytes+1))
	if err == nil || !strings.Contains(err.Error(), "token too long") {
		t.Fatalf("%v", err)
	}
}

func FuzzChunkReader(f *testing.F) {
	f.Add("data: {\"choices\":[{\"delta\":{\"tool_calls\":[{\"index\":0}]},\"finish_reason\":\"stop\"}]}\n\ndata: [DONE]\n")
	f.Fuzz(func(t *testing.T, body string) { readAll(body) })
}

func readAll(body string) AssistantMessage {
	var builder AssistantMessageBuilder
	reader := newChunkReader(strings.NewReader(body))
	for reader.next() {
		addChoices(&builder, reader.received.Choices)
	}
	return builder.Message()
}
