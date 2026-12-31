package sessions

import (
	"context"
	"encoding/json/v2"
	"errors"
	"math"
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

func TestReadClampsLimitAndAvoidsOffsetOverflow(t *testing.T) {
	root := t.TempDir()
	created, err := session.Create(root, "/work", {}, {ContextTokens: 10_000, OutputTokens: 1_000})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { created.Close() })
	for index := range maxMessages + 5 {
		add(t, created, session.UserMessage{Content: {{Text: "message " + string(rune('a'+index%26))}}})
	}
	tool := Tool{Root: root, Directory: "/work", Current: current(created.Path()), MaxOutputBytes: 1_000_000, Location: time.UTC}
	text := use(t, tool, {Action: "read", ID: session.ID(created.Path()), Limit: 1000})
	if !strings.Contains(text, "[199") || strings.Contains(text, "[200") || !strings.Contains(text, "continue with offset 200") {
		t.Fatalf("read did not clamp its limit:\n%.300s", text)
	}
	text = use(t, tool, {Action: "read", ID: session.ID(created.Path()), Offset: math.MaxInt, Limit: 1})
	if !strings.Contains(text, "Session ") || strings.Contains(text, "more messages") {
		t.Fatalf("overflowing offset gave %q", text)
	}
}

func TestReadAndSearchStopOnCanceledContext(t *testing.T) {
	root := t.TempDir()
	created := store(t, root, "/work", "needle", "answer")
	tool := Tool{Root: root, Directory: "/work", Current: current(created.Path()), MaxOutputBytes: 10_000, Location: time.UTC}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	for _, asked := range []arguments{
		{Action: "read", ID: session.ID(created.Path())},
		{Action: "search", Query: "needle"},
	} {
		data, _ := json.Marshal(asked)
		if _, err := tool.Run(ctx, data); !errors.Is(err, context.Canceled) {
			t.Fatalf("%+v error = %v, want context.Canceled", asked, err)
		}
	}
}

func TestSearchLimitsMatchesAcrossSessions(t *testing.T) {
	root := t.TempDir()
	for index := range 3 {
		store(t, root, "/work", "needle "+string(rune('a'+index)), "answer")
	}
	tool := Tool{Root: root, Directory: "/work", Current: current(""), MaxOutputBytes: 10_000, Location: time.UTC}
	text := use(t, tool, {Action: "search", Query: "needle", Limit: 2})
	if strings.Count(text, "\n- ")+1 != 2 || !strings.Contains(text, "[there are more matches;") {
		t.Fatalf("unexpected limited search result:\n%s", text)
	}
}

func TestFitWithoutAnOutputLimitKeepsEverything(t *testing.T) {
	tool := Tool{MaxOutputBytes: 0}
	if got := tool.fit("long text"); got != "long text" {
		t.Fatalf("got %q", got)
	}
}
