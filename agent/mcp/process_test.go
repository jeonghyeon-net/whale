package mcp

import (
	"context"
	"encoding/json/jsontext"
	"errors"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
)

func TestToolListIsSortedAndClean(t *testing.T) {
	t.Parallel()
	opened := openFake(t, "")
	names := ""
	for _, tool := range opened.Tools() {
		names += tool.Name() + " "
	}
	wantText(t, names, "mcp__fake__cancelled mcp__fake__die mcp__fake__die-after-hang mcp__fake__gather mcp__fake__hang mcp__fake__meta mcp__fake__noise mcp__fake__orphan mcp__fake__progress mcp__fake__text_echo_d90ee6ee57e7 ")
	wantContains(t, opened.Instructions(1000), "### MCP server: fake\n\nEcho things.\n\n## MCP resource servers")
	wantText(t, string(opened.find(t, "die").Parameters()), `{"type":"object","properties":{}}`)
	if !opened.find(t, "gather").Parallel() || opened.find(t, "die").Parallel() {
		t.Fatal("only tools with readOnlyHint may run in parallel")
	}
}

func TestCallsShareOneConnection(t *testing.T) {
	t.Parallel()
	opened := openFake(t, "")
	var calls sync.WaitGroup
	for i := range 50 {
		text := strconv.Itoa(i)
		calls.Go(func() { wantText(t, opened.mustRun(t, "gather", `{"text":"`+text+`"}`), text) })
	}
	calls.Wait()
}

func TestCallSurvivesNoiseAndServerRequests(t *testing.T) {
	t.Parallel()
	got := openFake(t, "").mustRun(t, "noise", "{\n}")
	wantContains(t, got, `{"jsonrpc":"2.0","id":"a","result":{}}`)
	wantContains(t, got, `"id":7,"error":{"code":-32601`)
}

func TestLargeMessagesPassBothWays(t *testing.T) {
	opened := openFake(t, "")
	opened.find(t, "text.echo").server.place.maxOutputBytes = 1 << 30
	text := strings.Repeat("x", 5<<20)
	quoted, _ := jsontext.AppendQuote(nil, text)
	if got := opened.mustRun(t, "text.echo", `{"count":3,"text":`+string(quoted)+`}`); len(got) != 15<<20 {
		t.Fatalf("got %d bytes", len(got))
	}
}

func TestDeadServerFailsCallsAndStartsAgain(t *testing.T) {
	t.Parallel()
	opened := openFake(t, "")
	hanging := make(chan error)
	go func() {
		_, err := opened.find(t, "hang").Run(t.Context(), jsontext.Value(`{}`))
		hanging <- err
	}()
	opened.mustFail(t, "die-after-hang", `{}`, "failed: the server stopped (exit status 3); the end of its error output:\nout of cheese")
	wantContains(t, (<-hanging).Error(), "the server stopped (exit status 3)")
	wantText(t, opened.mustRun(t, "text.echo", `{"text":"back"}`), "back")
	eventually(t, "restarts slow down", func() bool {
		_, err := opened.find(t, "die").Run(t.Context(), jsontext.Value(`{}`))
		return strings.Contains(err.Error(), "the server keeps failing and can be started again in ")
	})
	eventually(t, "a later start works", func() bool {
		_, err := opened.find(t, "text.echo").Run(t.Context(), jsontext.Value(`{}`))
		return err == nil
	})
}

func TestCancelledCallReturnsAtOnce(t *testing.T) {
	t.Parallel()
	opened := openFake(t, "")
	ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancel()
	if _, err := opened.find(t, "hang").Run(ctx, jsontext.Value(`{}`)); err != context.DeadlineExceeded {
		t.Fatal(err)
	}
	eventually(t, "the server hears about it", func() bool { return opened.mustRun(t, "cancelled", `{}`) == "1" })
}

func TestSilentCallTimesOutUnlessItShowsProgress(t *testing.T) {
	t.Parallel()
	opened := openFake(t, `,"timeout":300`)
	opened.mustFail(t, "hang", `{}`, "request timed out: no answer for 300ms")
	wantText(t, opened.mustRun(t, "progress", `{}`), "done")
}

func TestStatelessServer(t *testing.T) {
	t.Parallel()
	opened := open(t, `"new":`+settingsOf("stateless", ""))
	wantNoProblem(t, opened)
	wantContains(t, opened.mustRun(t, "meta", `{}`), `"io.modelcontextprotocol/protocolVersion":"2026-07-28","io.modelcontextprotocol/clientCapabilities":{}`)
}

func TestCloseLeavesNoProcessBehind(t *testing.T) {
	t.Parallel()
	opened := openFake(t, "")
	child := opened.mustRun(t, "orphan", `{}`)
	opened.Close()
	wantGone(t, child)
	opened.mustFail(t, "text.echo", `{}`, "the server was closed")
}

func TestServersDieWithWhale(t *testing.T) {
	t.Parallel()
	directory := t.TempDir()
	whale := exec.Command(os.Args[0], "-test.run=^TestWhaleProcess$")
	whale.Env = append(os.Environ(), "WHALE_DIRECTORY="+directory)
	if err := whale.Start(); err != nil {
		t.Fatal(err)
	}
	child := ""
	eventually(t, "the child starts", func() bool {
		content, _ := os.ReadFile(directory + "/child")
		child = string(content)
		return child != ""
	})
	whale.Process.Kill()
	whale.Wait()
	wantGone(t, child)
}

func TestWhaleProcess(t *testing.T) {
	directory := os.Getenv("WHALE_DIRECTORY")
	if directory == "" {
		t.Skip("only runs inside TestServersDieWithWhale")
	}
	child := openFake(t, "").mustRun(t, "orphan", `{}`)
	os.WriteFile(directory+"/unfinished", []byte(child), 0o600)
	os.Rename(directory+"/unfinished", directory+"/child")
	time.Sleep(time.Minute)
}

func wantGone(t *testing.T, child string) {
	t.Helper()
	id, err := strconv.Atoi(child)
	if err != nil {
		t.Fatal(err)
	}
	eventually(t, "the child ends", func() bool { return errors.Is(syscall.Kill(id, 0), syscall.ESRCH) })
}

func TestResources(t *testing.T) {
	t.Parallel()
	opened := openFake(t, "")
	listed, err := opened.ListResources(t.Context(), "fake", "2")
	wantText(t, listed, `{"resources":[{"uri":"note://1","name":"after 2"}],"nextCursor":"3"}`)
	templates, templatesErr := opened.ListResourceTemplates(t.Context(), "fake", "")
	wantText(t, templates, `{"resourceTemplates":[{"uriTemplate":"note://{id}"}]}`)
	read, readErr := opened.ReadResource(t.Context(), "fake", "note://1")
	wantText(t, read, "note://1\nhello\n\nb\n[binary resource: 4 base64 characters]")
	if err := errors.Join(err, templatesErr, readErr); err != nil {
		t.Fatal(err)
	}
	if _, err := opened.ReadResource(t.Context(), "other", "note://1"); err == nil {
		t.Fatal("an unknown server answered")
	}
}
