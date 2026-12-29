package session

import (
	"fmt"
	"math/rand/v2"
	"reflect"
	"strings"
	"testing"
)

type randomUse struct {
	*testing.T
	random   *rand.Rand
	session  *Session
	waiting  []ToolCallID
	lastSent Context
	lastFrom position
	calls    int
}

func TestRandomUseSurvivesReload(t *testing.T) {
	for seed := range uint64(60) {
		t.Run(fmt.Sprint(seed), func(t *testing.T) { useRandomly(t, seed) })
	}
}

func useRandomly(t *testing.T, seed uint64) {
	t.Parallel()
	use := &randomUse{T: t, random: rand.New(rand.NewPCG(seed, 1)), session: mustCreate(t, testOptions(instantSummary))}
	mustAppend(t, use.session, userText("start"))
	use.run(400)
}

func (u *randomUse) run(steps int) {
	for range steps {
		u.act()
		wantSame(u, reloaded(u, u.session), u.session.contextUntil(len(u.session.conversation.entries)))
	}
	if len(u.session.conversation.summaries) == 0 {
		u.Fatal("the test never compacted")
	}
}

func (u *randomUse) act() {
	switch u.random.IntN(12) {
	case 0, 1:
		u.ask()
	case 2, 3, 4:
		u.send()
	case 5:
		u.fork()
	case 6:
		mustNot(u, u.session.Configure(Setup{System: fmt.Sprint("system ", u.random.IntN(3))}))
	case 7:
		u.reopen()
	default:
		u.answer()
	}
}

func (u *randomUse) ask() {
	err := u.session.Append(userText("user " + u.text()))
	if err != nil && err != ErrMessageTooLarge {
		u.Fatal(err)
	}
}

func (u *randomUse) text() string {
	return strings.Repeat(string(rune('a'+u.random.IntN(26))), u.random.IntN(1500)) + "\xff가"
}

func (u *randomUse) send() {
	sent := mustContext(u, u.session)
	u.wantStablePrefix(sent)
	u.waiting = nil
	for range u.random.IntN(4) {
		u.calls++
		u.waiting = append(u.waiting, ToolCallID(fmt.Sprint("call", u.calls)))
	}
	message := assistantCalls(u.text(), u.waiting...)
	message.ContextTokens = u.session.conversation.tokens() * u.random.IntN(2)
	mustAppend(u, u.session, message)
}

func (u *randomUse) wantStablePrefix(sent Context) {
	from := position{}
	if summaries := u.session.conversation.summaries; len(summaries) > 0 {
		from = summaries[len(summaries)-1].at
	}
	isSamePart := from == u.lastFrom && len(u.lastSent.Messages) > 0
	if isSamePart && !reflect.DeepEqual(sent.Messages[:len(u.lastSent.Messages)], u.lastSent.Messages) {
		u.Fatal("what the model already saw has changed")
	}
	if tokens := u.session.conversation.tokens(); tokens >= u.session.limits.usableTokens {
		u.Fatalf("sent %d tokens", tokens)
	}
	u.lastSent, u.lastFrom = sent, from
}

func (u *randomUse) answer() {
	if len(u.waiting) == 0 {
		return
	}
	index := u.random.IntN(len(u.waiting))
	mustAppend(u, u.session, toolResult(u.waiting[index], u.text()))
	u.waiting = append(u.waiting[:index:index], u.waiting[index+1:]...)
}

func (u *randomUse) fork() {
	child, err := u.session.Fork(u.session.options)
	mustNot(u, err)
	history, parent := child.contextUntil(len(child.conversation.entries)), u.session.contextUntil(len(u.session.conversation.entries))
	if !reflect.DeepEqual(history.Messages, parent.Messages[:len(history.Messages)]) {
		u.Fatal("the fork has a different history")
	}
	wantSame(u, reloaded(u, child), history)
	u.waiting = nil
	mustNot(u, u.session.Close())
	u.session, u.lastSent = child, Context{}
	u.Cleanup(func() { child.Close() })
}

func (u *randomUse) reopen() {
	mustNot(u, u.session.Close())
	opened, err := Open(u.session.Path(), u.session.options)
	mustNot(u, err)
	u.session = opened
	u.Cleanup(func() { opened.Close() })
}
