package main

import (
	"bufio"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
	"unsafe"

	"github.com/jeonghyeon-net/whale/agent"
	"github.com/jeonghyeon-net/whale/agent/loop"
	"github.com/jeonghyeon-net/whale/agent/session"
)

func testChatWithLife(t *testing.T) *chat {
	t.Helper()
	c := chatIn(t)
	c.life, c.cancelLife = context.WithCancel(context.Background())
	c.display.output = io.Discard
	c.size = windowSizes{columns: 80, rows: 24}
	return c
}

func TestCloseStopsAndWaitsForBackgroundWork(t *testing.T) {
	c := testChatWithLife(t)
	started, finished := make(chan struct{}), make(chan struct{})
	reportRan := make(chan struct{}, 1)
	c.update(func() {
		c.inBackground("working", func(ctx context.Context) (func(), error) {
			close(started)
			<-ctx.Done()
			time.Sleep(30 * time.Millisecond)
			close(finished)
			return func() {
				reportRan <- struct{}{}
				c.feed.note("late report")
			}, nil
		})
	})
	<-started
	closed := make(chan error, 1)
	go func() { closed <- c.close() }()
	select {
	case err := <-closed:
		t.Fatalf("close returned before work finished: %v", err)
	case <-finished:
	}
	select {
	case err := <-closed:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("close did not finish after background work stopped")
	}
	select {
	case <-reportRan:
		t.Fatal("a report ran after close")
	default:
	}
	want(t, c.locked(func() bool { return c.life.Err() != nil && len(c.feed.entries) == 0 }), true)
}

func TestStartingBackgroundWorkCancelsAndSupersedesOldWork(t *testing.T) {
	c := testChatWithLife(t)
	oldCanceled, oldReturned, releaseOld := make(chan struct{}), make(chan struct{}), make(chan struct{})
	staleRan := make(chan struct{}, 1)
	c.update(func() {
		c.inBackground("old", func(ctx context.Context) (func(), error) {
			<-ctx.Done()
			close(oldCanceled)
			<-releaseOld
			close(oldReturned)
			return func() {
				staleRan <- struct{}{}
				c.feed.note("stale")
			}, nil
		})
	})

	newReturned, releaseNew := make(chan struct{}), make(chan struct{})
	c.update(func() {
		c.inBackground("new", func(ctx context.Context) (func(), error) {
			close(newReturned)
			<-releaseNew
			return func() { c.feed.note("fresh") }, nil
		})
	})
	<-oldCanceled
	<-newReturned
	close(releaseOld)
	<-oldReturned
	time.Sleep(50 * time.Millisecond)
	select {
	case <-staleRan:
		t.Fatal("the stale background report ran")
	default:
	}
	want(t, c.locked(func() bool { return c.busy == "new" && len(c.feed.entries) == 0 }), true)

	close(releaseNew)
	eventually(t, c, func() bool {
		return c.busy == "" && len(c.feed.entries) == 1
	})
	if err := c.close(); err != nil {
		t.Fatal(err)
	}
	want(t, c.locked(func() bool { return len(c.feed.entries) == 1 && c.busy == "" }), true)
}

func TestCloseWaitsForOpeningAndDoesNotInstallLateLead(t *testing.T) {
	c := testChatWithLife(t)
	started, release := make(chan struct{}), make(chan struct{})
	c.update(func() {
		c.openIn(c.launch.options.Directory, func(ctx context.Context, _ agent.Options) (*agent.Agent, error) {
			close(started)
			<-ctx.Done()
			<-release
			return nil, ctx.Err()
		}, "", nil)
	})
	<-started
	closed := make(chan error, 1)
	go func() { closed <- c.close() }()
	select {
	case err := <-closed:
		t.Fatalf("close returned before the opener stopped: %v", err)
	case <-time.After(20 * time.Millisecond):
	}
	close(release)
	select {
	case err := <-closed:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("close did not finish after the opener stopped")
	}
	want(t, c.locked(func() bool { return c.lead == nil && len(c.feed.entries) == 0 }), true)
}

func TestCarriedOverStartupNotesAreShownOnlyWhenUnseen(t *testing.T) {
	for _, wasShown := range []bool{false, true} {
		c := chatIn(t)
		c.feed.note("startup notice")
		if wasShown {
			c.feed.takeNew(80, false)
		}
		lead := startLead(t, c)
		next := newFeed(c.launch.options.Directory)
		c.update(func() {
			c.begin(lead, next, serverStamp(c.launch.options.Home, c.launch.options.Directory), "")
		})
		shown := visible(next.takeNew(80, false))
		want(t, strings.Contains(shown, "startup notice"), !wasShown)
	}
}

func TestReloadRetriesOnlyWhenTheLoopWasRunning(t *testing.T) {
	calls := 0
	err := reloadWithRetry(func() error {
		calls++
		if calls == 1 {
			return loop.ErrRunning
		}
		return nil
	})
	want(t, err, nil)
	want(t, calls, 2)

	calls = 0
	sentinel := errors.New("broken")
	err = reloadWithRetry(func() error {
		calls++
		return sentinel
	})
	want(t, errors.Is(err, sentinel), true)
	want(t, calls, 1)
}

func TestReadMoreContextHonorsContextAndEscape(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, open := readMoreContext(ctx, []byte("\x1b"), make(chan []byte), make(chan key, 1))
	want(t, open, false)

	keys := make(chan key, 1)
	rest, open := readMoreContext(context.Background(), []byte("\x1b"), make(chan []byte), keys)
	want(t, open, true)
	want(t, len(rest), 0)
	select {
	case pressed := <-keys:
		want(t, pressed.name, keyEscape)
	case <-time.After(time.Second):
		t.Fatal("a lone escape never arrived")
	}
}

func TestReadKeysContextClosesKeysWhenCanceled(t *testing.T) {
	reader, writer := io.Pipe()
	defer reader.Close()
	defer writer.Close()
	ctx, cancel := context.WithCancel(context.Background())
	keys := readKeysContext(ctx, reader)
	cancel()
	select {
	case _, ok := <-keys:
		want(t, ok, false)
	case <-time.After(time.Second):
		t.Fatal("key channel stayed open after cancellation")
	}
}

func TestSendLinesContextStopsWhenCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	pasted := make(chan string)
	want(t, sendLineContext(ctx, "one", pasted), false)
	done := make(chan struct{})
	go func() {
		defer close(done)
		sendLinesContext(ctx, bufio.NewScanner(strings.NewReader("one\ntwo\n")), pasted)
	}()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("sendLinesContext did not stop for a canceled context")
	}
}

func TestReadChangeSkipsUnrelatedToolsAndHandlesEmptyPatchHunk(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "a.go"), []byte("1\n2\n3\n"), 0o600)
	shown := newFeed(dir)
	for _, name := range []string{"bash", "read", "grep"} {
		want(t, len(shown.readChange(session.ToolCall{Name: session.ToolName(name), Arguments: `{not json`})), 0)
	}
	want(t, len(shown.readChange(session.ToolCall{Name: "edit", Arguments: `{not json`})), 0)
	empty := shown.readChange(session.ToolCall{Name: "apply_patch", Arguments: `{"input":"*** Begin Patch\n*** Update File: a.go\n*** End Patch"}`})
	want(t, len(empty), 1)
	want(t, empty[0].text, "Update a.go")
	multi := shown.readChange(session.ToolCall{Name: "apply_patch", Arguments: `{"input":"*** Begin Patch\n*** Update File: a.go\n@@\n-1\n+ONE\n@@\n-3\n+THREE\n*** End Patch"}`})
	texts := strings.Builder{}
	for _, line := range multi {
		texts.WriteString(line.text)
		texts.WriteByte('\n')
	}
	want(t, strings.Count(texts.String(), "Update a.go"), 0)
	want(t, strings.Contains(texts.String(), "ONE"), true)
	want(t, strings.Contains(texts.String(), "THREE"), true)
}

func TestStreamingTableLinesAreNotDuplicatedOrLost(t *testing.T) {
	shown := newFeed("/work")
	shown.show(agent.LeadName, loop.Shown{Delta: {Text: "|aaa|bbb|\n"}})
	first := visible(shown.view(20))
	want(t, strings.Contains(first, "|aaa|bbb|"), true)
	want(t, strings.Contains(first, "|ccc|ddd|"), false)

	shown.show(agent.LeadName, loop.Shown{Delta: {Text: "|ccc|ddd|\n"}})
	second := visible(shown.view(20))
	want(t, strings.Count(second, "|aaa|bbb|"), 1)
	want(t, strings.Count(second, "|ccc|ddd|"), 1)

	changed := visible(shown.view(8))
	want(t, strings.Count(changed, "aaa"), 1)
	want(t, strings.Count(changed, "ccc"), 1)
	want(t, changed != second, true)
}

func TestImagesInSkipsUnsupportedTerminalAndEmptyEvents(t *testing.T) {
	t.Setenv("TERM_PROGRAM", "Apple_Terminal")
	t.Setenv("TERM", "xterm-256color")
	want(t, len(imagesIn(loop.Shown{})), 0)
	want(t, len(imagesIn(loop.ToolFinished{})), 0)
	want(t, len(imagesIn(loop.ToolFinished{Files: []session.Content{{File: session.File{Data: []byte("x")}}}})), 0)
}

func TestCleanFastPathAndFallbackMatch(t *testing.T) {
	plain := "plain text"
	want(t, clean(plain), plain)
	want(t, unsafe.StringData(clean(plain)) == unsafe.StringData(plain), true)
	for _, text := range []string{"a\tb", "a\x01b", "a\nb", "한글\t\x07", string([]byte{0xff, 'a'})} {
		want(t, clean(text), strings.Map(withoutControl, strings.ReplaceAll(text, "\t", "    ")))
	}
}

func TestRunningToolTitleUsesCachedTitle(t *testing.T) {
	shown := newFeed("/work")
	shown.tools = append(shown.tools, runningTool{
		call:    session.ToolCall{Name: "bash", Arguments: `{not json`},
		started: time.Now(),
		title:   "from cache",
	})
	want(t, strings.Contains(visible(shown.view(80)), "from cache"), true)
}

func TestReadPipedInputLimitAndCancel(t *testing.T) {
	data, err := readPipedInputLimit(context.Background(), strings.NewReader("12345"), 5)
	want(t, string(data), "12345")
	want(t, err, nil)
	_, err = readPipedInputLimit(context.Background(), strings.NewReader("123456"), 5)
	want(t, err != nil, true)

	reader, writer := io.Pipe()
	defer reader.Close()
	defer writer.Close()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		_, err := readPipedInput(ctx, reader)
		done <- err
	}()
	cancel()
	select {
	case err := <-done:
		want(t, errors.Is(err, context.Canceled), true)
	case <-time.After(time.Second):
		t.Fatal("readPipedInput ignored cancellation")
	}
	writer.Close()
}

func TestPruneIsTrackedAndSkippedWhenCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	var wg sync.WaitGroup
	l := launch{sessionKeep: 1, pruneTasks: &wg, options: agent.Options{Home: t.TempDir()}}
	l.startPrune(ctx)
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("startPrune did not track its task")
	}
}

func TestAttachmentsAreForgottenAfterSubmitAndKeptOnlyWhileReferenced(t *testing.T) {
	var attached attachments
	picture := session.Content{File: {MediaType: "image/png", Data: []byte("x")}}
	first := attached.add("Image", "", {content: picture})
	second := attached.add("Pasted text", " +2 lines", {content: {Text: "a\nb"}})
	attached.forget("see " + first)
	want(t, len(attached.named), 1)
	attached.retain("keep " + second)
	want(t, len(attached.named), 1)
	attached.retain("no placeholder")
	want(t, len(attached.named), 0)
	want(t, attached.named == nil, true)

	c := chatIn(t)
	c.lead = startLead(t, c)
	folded := c.attached.add("Pasted text", "", {content: {Text: "long text"}})
	c.editor.set("see " + folded)
	var sent []session.Content
	c.submit(func(_ *agent.Agent, content ...session.Content) { sent = append(sent, content...) })
	want(t, len(c.attached.named), 0)
	want(t, len(sent), 1)
	want(t, sent[0].Text, "see long text")
}

func TestPastePrefersTextWithoutReadingAnImage(t *testing.T) {
	c := chatIn(t)
	imagesRead := false
	c.pasteFromClipboardWith(true,
		func() (string, error) { return "hello", nil },
		func() ([]byte, error) {
			imagesRead = true
			return nil, errors.New("no image")
		})
	want(t, imagesRead, false)
	want(t, c.editor.String(), "hello")
}

func TestReadAttachmentFileEnforcesLimit(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "picture.png")
	if err := os.WriteFile(path, []byte("12345"), 0o600); err != nil {
		t.Fatal(err)
	}
	content, err := readAttachmentFile(path, 5)
	want(t, err, nil)
	want(t, string(content), "12345")
	_, err = readAttachmentFile(path, 4)
	want(t, err != nil, true)
	_, err = readAttachmentFile(filepath.Join(dir, "missing.png"), 5)
	want(t, err != nil, true)
}

func TestClipboardCommandOutputAndMissingProgram(t *testing.T) {
	output, err := firstOutput([][]string{{"printf", "hi"}})
	want(t, err, nil)
	want(t, string(output), "hi")
	_, err = firstOutput([][]string{{"whale-definitely-not-a-command"}})
	want(t, errors.Is(err, errNoClipboard), true)
}

func TestReadHistoryReportsReadErrors(t *testing.T) {
	home := t.TempDir()
	if err := os.MkdirAll(historyPath(home), 0o700); err != nil {
		t.Fatal(err)
	}
	_, err := readHistory(home, "/work")
	want(t, err != nil, true)
}
