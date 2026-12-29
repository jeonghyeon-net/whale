package session

import (
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"sync"
	"testing"
)

func TestParallelToolsAndForks(t *testing.T) {
	t.Parallel()
	s := mustCreate(t, testOptions(instantSummary))
	mustAppend(t, s, userText("go"))
	for step := range 20 {
		mustContext(t, s)
		runParallelStep(t, s, step)
	}
	mustContext(t, s)
	wantSame(t, reloaded(t, s), s.contextUntil(len(s.conversation.entries)))
}

func runParallelStep(t *testing.T, s *Session, step int) {
	var ids []ToolCallID
	for number := range 10 {
		ids = append(ids, ToolCallID(fmt.Sprint(step, "-", number)))
	}
	mustAppend(t, s, assistantCalls("step", ids...))
	var tools sync.WaitGroup
	for _, id := range ids {
		tools.Go(func() { useFork(t, s, id) })
	}
	tools.Wait()
}

func useFork(t *testing.T, s *Session, id ToolCallID) {
	child, err := s.Fork(s.options)
	if err != nil {
		t.Error(err)
		return
	}
	defer child.Close()
	if err := child.Append(userText("task")); err != nil {
		t.Error(err)
	}
	if err := s.Append(toolResult(id, strings.Repeat("result ", 50))); err != nil {
		t.Error(err)
	}
}

func TestReopenWhileCommandsStart(t *testing.T) {
	t.Parallel()
	s := mustCreate(t, testOptions(instantSummary))
	mustAppend(t, s, userText("start"))
	var commands sync.WaitGroup
	for range 4 {
		commands.Go(func() { startCommands(t) })
	}
	for range 200 {
		mustNot(t, s.Close())
		opened, err := Open(s.Path(), s.options)
		mustNot(t, err)
		s = opened
	}
	mustNot(t, s.Close())
	commands.Wait()
}

func startCommands(t *testing.T) {
	var err error
	for range 100 {
		err = errors.Join(err, exec.Command("true").Run())
	}
	if err != nil {
		t.Error(err)
	}
}
