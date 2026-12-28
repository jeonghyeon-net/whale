package loop

import (
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

func TestTemporaryFailuresAreRetried(t *testing.T) {
	model := &scriptedModel{answers: []answer{fail(testFailure{isRetryable: true}), say(""), fail(testFailure{isRetryable: true, delay: time.Minute}), say("done")}}
	took, recorded := timeToAnswer(t, model)
	if turns := eventsOf[TurnFinished](recorded); turns[0].Answer != "done" || len(eventsOf[Retrying](recorded)) != 3 {
		t.Fatalf("got %+v", turns)
	}
	if took < time.Minute || took > 90*time.Second {
		t.Fatalf("took %s", took)
	}
}

func TestRetriesEnd(t *testing.T) {
	expectRequests(t, 1, fail(testFailure{}))
	expectRequests(t, 1, fail(errors.New("broken")))
	expectRequests(t, 1+maxEmptyAnswers, say(""))
}

func timeToAnswer(t *testing.T, model *scriptedModel, tools ...Tool) (took time.Duration, recorded *recorder) {
	t.Helper()
	synctest.Test(t, func(t *testing.T) {
		var agent *Agent
		agent, recorded = startAgent(t, model, tools...)
		started := time.Now()
		ask(t, agent, "go")
		took = time.Since(started)
	})
	return took, recorded
}

func expectRequests(t *testing.T, wanted int, always answer) {
	t.Helper()
	model := &scriptedModel{answers: []answer{always}}
	_, recorded := timeToAnswer(t, model)
	if len(model.requests) != wanted || eventsOf[TurnFinished](recorded)[0].Err == nil {
		t.Errorf("wanted %d requests, got %d, %+v", wanted, len(model.requests), recorded.events)
	}
}

func TestLongOutagesAndLimitsAreWaitedOut(t *testing.T) {
	outage := make([]answer, 30)
	for index := range outage {
		outage[index] = fail(testFailure{isRetryable: true})
	}
	limit := fail(testFailure{isRetryable: true, delay: 5 * time.Hour})
	took, recorded := timeToAnswer(t, &scriptedModel{answers: append(outage, limit, say("done"))})
	if eventsOf[TurnFinished](recorded)[0].Answer != "done" || took < 5*time.Hour {
		t.Fatalf("took %s, got %+v", took, eventsOf[TurnFinished](recorded))
	}
}

func TestInterruptEndsTheWaitForARetry(t *testing.T) {
	var took time.Duration
	synctest.Test(t, func(t *testing.T) {
		agent, _ := startAgent(t, &scriptedModel{answers: []answer{fail(testFailure{isRetryable: true, delay: time.Minute})}})
		agent.Send({Text: "go"})
		time.Sleep(time.Second)
		interrupted := time.Now()
		agent.Interrupt()
		agent.Wait(t.Context())
		took = time.Since(interrupted)
	})
	if took != 0 {
		t.Fatalf("took %s", took)
	}
}

func TestTooLongContextIsSummarizedAndSentAgain(t *testing.T) {
	model := &scriptedModel{answers: []answer{say("one"), fail(testFailure{isTooLong: true}), say("two")}}
	agent, recorded := startAgent(t, model)
	ask(t, agent, "first")
	ask(t, agent, "second")
	if turns := eventsOf[TurnFinished](recorded); len(model.requests) != 3 || turns[1].Answer != "two" {
		t.Fatalf("%d requests, got %+v", len(model.requests), turns)
	}
}
