package session

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func finishedLog(t *testing.T) (path string, content []byte) {
	t.Helper()
	s := mustCreate(t, testOptions(instantSummary))
	mustAppend(t, s, userText("first"), assistantCalls("working", "a", "b"), toolResult("b", "result b"), toolResult("a", "result a"), assistantCalls("done"), userText("last"))
	mustNot(t, s.Close())
	content, err := os.ReadFile(s.Path())
	mustNot(t, err)
	return s.Path(), content
}

func openDamaged(t *testing.T, path string, content []byte) Context {
	t.Helper()
	mustNot(t, os.WriteFile(path, content, 0o600))
	s, err := Open(path, testOptions(instantSummary))
	mustNot(t, err)
	defer s.Close()
	mustAppend(t, s, userText("after damage"))
	got := mustContext(t, s)
	wantSame(t, reloaded(t, s), got)
	return got
}

func TestOpenAfterCutAtAnyByte(t *testing.T) {
	t.Parallel()
	path, content := finishedLog(t)
	firstLine := bytes.IndexByte(content, '\n') + 1
	for length := firstLine; length <= len(content); length++ {
		openDamaged(t, path, content[:length])
	}
}

func TestOpenAfterZeroFilledTail(t *testing.T) {
	t.Parallel()
	path, content := finishedLog(t)
	got := openDamaged(t, path, append(content, make([]byte, 5000)...))
	if !strings.Contains(allText(got.Messages), "last") {
		t.Fatal("a zero filled tail lost earlier messages")
	}
}

func TestOpenAfterAnyLineIsDamaged(t *testing.T) {
	t.Parallel()
	path, content := finishedLog(t)
	lines := bytes.SplitAfter(content, []byte("\n"))
	for index := 1; index < len(lines)-1; index++ {
		damaged := bytes.Clone(content)
		at := len(bytes.Join(lines[:index], nil))
		clear(damaged[at : at+len(lines[index])-1])
		openDamaged(t, path, damaged)
	}
}

func TestInterruptedToolIsReported(t *testing.T) {
	t.Parallel()
	s := mustCreate(t, testOptions(instantSummary))
	mustAppend(t, s, userText("go"), assistantCalls("", "a", "b"), toolResult("b", "finished"))
	mustNot(t, s.Close())
	opened, err := Open(s.Path(), testOptions(instantSummary))
	mustNot(t, err)
	defer opened.Close()
	got := allText(mustContext(t, opened).Messages)
	if !strings.Contains(got, "finished") || !strings.Contains(got, interruptedText) {
		t.Fatal(got)
	}
	if err := opened.Append(toolResult("a", "too late")); err != ErrUnexpectedResult {
		t.Fatalf("got %v", err)
	}
}

func TestSecondOpenIsRefused(t *testing.T) {
	t.Parallel()
	s := mustCreate(t, testOptions(instantSummary))
	if _, err := Open(s.Path(), s.options); err != ErrInUse {
		t.Fatalf("got %v", err)
	}
}

func TestFailedDiskStopsTheSession(t *testing.T) {
	t.Parallel()
	s := mustCreate(t, testOptions(instantSummary))
	mustNot(t, s.log.waitUntilSaved())
	s.log.finishSave(s.log.size, errors.New("disk failure"))
	first, second := s.Append(userText("lost")), s.Append(userText("lost"))
	if first == nil || second == nil {
		t.Fatal("the session kept writing after the disk failed")
	}
}

func TestKilledProcessLosesNothing(t *testing.T) {
	t.Parallel()
	directory := t.TempDir()
	command := exec.Command(os.Args[0], "-test.run=^TestWriterProcess$")
	command.Env = append(os.Environ(), "SESSION_DIRECTORY="+directory)
	output, err := command.StdoutPipe()
	mustNot(t, err)
	mustNot(t, command.Start())
	time.Sleep(300 * time.Millisecond)
	command.Process.Kill()
	var printed bytes.Buffer
	printed.ReadFrom(output)
	command.Wait()
	lines := strings.Split(strings.TrimSpace(printed.String()), "\n")
	last := lines[len(lines)-1]
	paths, _ := filepath.Glob(filepath.Join(directory, "*", "main.jsonl"))
	opened, err := Open(paths[0], largeOptions())
	mustNot(t, err)
	defer opened.Close()
	if !strings.Contains(allText(mustContext(t, opened).Messages), "message "+last+" ") {
		t.Fatalf("message %s was accepted but is gone", last)
	}
}

func largeOptions() Options {
	return {ContextTokens: 100_000_000, OutputTokens: 1000, Summarize: instantSummary}
}

func TestWriterProcess(t *testing.T) {
	directory := os.Getenv("SESSION_DIRECTORY")
	if directory == "" {
		t.Skip("only runs inside TestKilledProcessLosesNothing")
	}
	s, err := Create(directory, "/work", testSetup, largeOptions())
	mustNot(t, err)
	for number := range 1_000_000 {
		mustAppend(t, s, userText(fmt.Sprintf("message %d ", number)))
		fmt.Println(number)
	}
}
