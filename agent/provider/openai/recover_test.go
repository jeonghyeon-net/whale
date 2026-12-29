package openai

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/jeonghyeon-net/whale/agent/session"
)

func TestABrokenSignInServerLeavesTheOtherAccounts(t *testing.T) {
	fake := startFake(t)
	model := fake.openModel(t, planAccount("plus", time.Hour), keyAccount("b"))
	broken := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) { writer.WriteHeader(http.StatusServiceUnavailable) }))
	defer broken.Close()
	first, expired := model.provider.accounts[0], planAccount("plus", -time.Minute)
	mustNot(t, first.file.put(expired))
	first.replaceSettings(expired)
	first.auth.url = broken.URL
	mustReply(t, model, ask(userSays("hi")))
	fake.wantTokens(t, "sk-b")
}

func TestPicturesBecomeNotesForAModelThatCannotSee(t *testing.T) {
	fake := startFake(t)
	model := fake.openModel(t, keyAccount("a"))
	model.readsImages = false
	mustReply(t, model, ask(session.UserMessage{Content: {{File: {MediaType: "image/png", Data: []byte("png")}}}}))
	if body := fake.lastBody(); strings.Contains(body, "input_image") || !strings.Contains(body, "cannot read") {
		t.Fatal(body)
	}
}

func TestAnAnswerEndsWithItsLastEvent(t *testing.T) {
	fake := startFake(t)
	model := fake.openModel(t, keyAccount("a"))
	fake.answers["sk-a"] = []string{helloAnswer + halfAnswer}
	if reply := mustReply(t, model, ask(userSays("hi"))); reply.Message.Text != "hello" {
		t.Fatalf("%+v", reply)
	}
}
