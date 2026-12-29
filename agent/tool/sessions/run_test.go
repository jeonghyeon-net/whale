package sessions

import (
	"encoding/json/v2"
	"strings"
	"testing"
	"time"

	"github.com/jeonghyeon-net/whale/agent/session"
)

type current string

func (c current) SessionPath() string { return string(c) }

func store(t *testing.T, root, directory, question, answer string) *session.Session {
	t.Helper()
	created, err := session.Create(root, directory, {}, {ContextTokens: 10_000, OutputTokens: 1_000})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { created.Close() })
	for _, message := range []session.Message{session.UserMessage{Content: {{Text: question}}}, session.AssistantMessage{Text: answer}} {
		add(t, created, message)
	}
	return created
}

func add(t *testing.T, target *session.Session, message session.Message) {
	t.Helper()
	if err := target.Append(message); err != nil {
		t.Fatal(err)
	}
}

func use(t *testing.T, tool Tool, asked arguments) string {
	t.Helper()
	data, _ := json.Marshal(asked)
	text, err := tool.Run(t.Context(), data)
	if err != nil {
		t.Fatal(err)
	}
	return text
}

func wantOnly(t *testing.T, text, wanted, unwanted string) {
	t.Helper()
	if !strings.Contains(text, wanted) || strings.Contains(text, unwanted) {
		t.Fatalf("want %q and not %q in\n%s", wanted, unwanted, text)
	}
}

func TestEarlierSessionsAreListedReadAndSearched(t *testing.T) {
	root := t.TempDir()
	here := store(t, root, "/work", "귀엽게 바꿔줘", "Ⱥ 네, 귀엽게 바꿨어요")
	other := store(t, root, "/other", "different question", "different answer")
	tool := Tool{Root: root, Directory: "/work", Current: current(here.Path()), MaxOutputBytes: 10_000, Location: time.UTC}
	wantOnly(t, use(t, tool, {Action: "list"}), "귀엽게 바꿔줘", "different")
	wantOnly(t, use(t, tool, {Action: "list"}), "· current", "/other")
	wantOnly(t, use(t, tool, {Action: "list", All: true}), "· /other", "no sessions")
	wantOnly(t, use(t, tool, {Action: "list", All: true, Limit: 1}), "[1 older sessions", "no sessions")
	wantOnly(t, use(t, tool, {Action: "read", ID: session.ID(other.Path())}), time.Now().UTC().Format(" · 2006-01-02"), "more messages")
	wantOnly(t, use(t, tool, {Action: "read", ID: session.ID(here.Path()), Limit: 1}), "continue with offset 1", "Assistant:")
	wantOnly(t, use(t, tool, {Action: "search", Query: "바꿨"}), "[1] Assistant: Ⱥ 네, 귀엽게 바꿨어요", "[0]")
	wantOnly(t, use(t, tool, {Action: "search", Query: "DIFFERENT"}), "No session mentions", "answer")
	wantOnly(t, use(t, tool, {Action: "search", Query: "DIFFERENT", All: true}), "different question", "No session")
	tool.MaxOutputBytes = 40
	wantOnly(t, use(t, tool, {Action: "read", ID: session.ID(here.Path())}), "[there is more", "Assistant")
}

func TestUnusableRequestsAreRefused(t *testing.T) {
	root := t.TempDir()
	one := store(t, root, "/work", "a", "b")
	store(t, root, "/work", "c", "d")
	tool := Tool{Root: root, Directory: "/work", Current: current(""), MaxOutputBytes: 1000, Location: time.UTC}
	for _, asked := range []arguments{
		{Action: "read"},
		{Action: "read", ID: "nowhere"},
		{Action: "read", ID: session.ID(one.Path())[:3]},
		{Action: "search", Query: " "},
		{Action: "list", Limit: -1},
		{Action: "remove"},
	} {
		wantRefused(t, tool, asked)
	}
}

func wantRefused(t *testing.T, tool Tool, asked arguments) {
	t.Helper()
	data, _ := json.Marshal(asked)
	if text, err := tool.Run(t.Context(), data); err == nil {
		t.Errorf("%+v gave %q", asked, text)
	}
}
