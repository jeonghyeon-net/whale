package main

import (
	"context"
	"errors"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/jeonghyeon-net/whale/agent"
	"github.com/jeonghyeon-net/whale/agent/session"
	"github.com/jeonghyeon-net/whale/agent/tool/read_image"
)

func TestSuccessfulOpenRacingCloseClosesOpenedAgent(t *testing.T) {
	c := testChatWithLife(t)
	previous := startLead(t, c)
	c.lead = previous
	next := startLead(t, c)
	started, release := make(chan struct{}), make(chan struct{})
	c.update(func() {
		c.openIn(c.launch.options.Directory, func(context.Context, agent.Options) (*agent.Agent, error) {
			close(started)
			<-release
			return next, nil
		}, "", nil)
	})
	<-started
	closed := make(chan error, 1)
	go func() { closed <- c.close() }()
	select {
	case <-c.life.Done():
	case <-time.After(time.Second):
		t.Fatal("close did not cancel the chat lifetime")
	}
	close(release)
	select {
	case err := <-closed:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("close did not wait for the successful op to finish")
	}
	if sessionLocked(next.SessionPath()) {
		t.Fatal("a successful open discarded by close leaked its agent")
	}
	if sessionLocked(previous.SessionPath()) {
		t.Fatal("the old lead was not closed")
	}
	want(t, c.locked(func() bool { return c.lead == previous }), true)
}

func TestSuccessfulOpenSupersededByNewerBackgroundDiscardsAgent(t *testing.T) {
	c := testChatWithLife(t)
	previous := startLead(t, c)
	c.lead = previous
	next := startLead(t, c)
	started, release := make(chan struct{}), make(chan struct{})
	c.update(func() {
		c.openIn(c.launch.options.Directory, func(context.Context, agent.Options) (*agent.Agent, error) {
			close(started)
			<-release
			return next, nil
		}, "", nil)
	})
	<-started
	// A newer background operation can start after the opener passed its
	// cancellation check but before its report is committed.
	c.update(func() { c.backgroundSeq++ })
	close(release)
	waitGone := func(path string) bool {
		deadline := time.Now().Add(2 * time.Second)
		for sessionLocked(path) && time.Now().Before(deadline) {
			time.Sleep(time.Millisecond)
		}
		return !sessionLocked(path)
	}
	if !waitGone(next.SessionPath()) {
		t.Fatal("a superseded open leaked its new agent")
	}
	if !sessionLocked(previous.SessionPath()) {
		t.Fatal("a superseded open closed the current lead before commit")
	}
	want(t, c.locked(func() bool { return c.lead == previous }), true)
	if err := c.close(); err != nil {
		t.Fatal(err)
	}
}

func sessionLocked(path string) bool {
	file, err := os.OpenFile(path, os.O_RDWR, 0)
	if err != nil {
		return false
	}
	defer file.Close()
	err = syscall.Flock(int(file.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
	if err == nil {
		_ = syscall.Flock(int(file.Fd()), syscall.LOCK_UN)
		return false
	}
	return errors.Is(err, syscall.EWOULDBLOCK)
}

func TestAttachmentReaderRejectsFIFOAndSpecialFiles(t *testing.T) {
	dir := t.TempDir()
	fifo := filepath.Join(dir, "picture.png")
	if err := syscall.Mkfifo(fifo, 0o600); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() {
		_, err := readAttachmentFileContext(context.Background(), fifo, maxAttachmentBytes)
		done <- err
	}()
	select {
	case err := <-done:
		if err == nil || !strings.Contains(err.Error(), "regular file") {
			t.Fatalf("readAttachmentFile on a FIFO returned %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("reading a FIFO blocked")
	}
	if _, err := readAttachmentFileContext(context.Background(), "/dev/null", maxAttachmentBytes); err == nil {
		t.Fatal("readAttachmentFile accepted a character device")
	}
	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := readAttachmentFileContext(canceled, fifo, maxAttachmentBytes); !errors.Is(err, context.Canceled) {
		t.Fatalf("readAttachmentFile ignored cancellation: %v", err)
	}

	regular := filepath.Join(dir, "regular.png")
	if err := os.WriteFile(regular, []byte("image bytes"), 0o600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "link.png")
	if err := os.Symlink(regular, link); err != nil {
		t.Fatal(err)
	}
	content, err := readAttachmentFileContext(context.Background(), link, maxAttachmentBytes)
	if err != nil || string(content) != "image bytes" {
		t.Fatalf("reading a symlink to a regular file returned %q, %v", content, err)
	}
}

func TestCloseCancelsAttachmentsAndBoundsStuckIO(t *testing.T) {
	c := testChatWithLife(t)
	started := make(chan context.Context, 1)
	c.update(func() {
		c.startAttachment(func(ctx context.Context) {
			started <- ctx
			<-ctx.Done()
		})
	})
	ctx := <-started
	if err := c.close(); err != nil {
		t.Fatal(err)
	}
	select {
	case <-ctx.Done():
	case <-time.After(time.Second):
		t.Fatal("close did not cancel an attachment context")
	}

	stuck := testChatWithLife(t)
	stuckStarted, release, ended := make(chan struct{}), make(chan struct{}), make(chan struct{})
	stuck.update(func() {
		stuck.startAttachment(func(context.Context) {
			defer close(ended)
			close(stuckStarted)
			<-release
		})
	})
	<-stuckStarted
	closed := make(chan error, 1)
	go func() { closed <- stuck.close() }()
	select {
	case err := <-closed:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("close waited indefinitely for an uncooperative attachment")
	}
	close(release)
	select {
	case <-ended:
	case <-time.After(time.Second):
		t.Fatal("the attachment did not finish after release")
	}
}

func TestPruneRunsWhenContextIsLive(t *testing.T) {
	called := make(chan struct{})
	original := pruneSessions
	pruneSessions = func(string, string, int) ([]session.Overview, error) {
		close(called)
		return nil, nil
	}
	t.Cleanup(func() { pruneSessions = original })

	var wg sync.WaitGroup
	l := launch{sessionKeep: 2, pruneTasks: &wg, options: agent.Options{Home: t.TempDir()}}
	l.startPrune(context.Background())
	select {
	case <-called:
	case <-time.After(time.Second):
		t.Fatal("startPrune did not run with a live context")
	}
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("startPrune did not finish its tracked task")
	}

	openerCtx, cancel := context.WithCancel(context.Background())
	cancel()
	live := context.Background()
	want(t, launch{pruneLife: live}.pruneContext(openerCtx), live)
	want(t, launch{}.pruneContext(openerCtx), openerCtx)
}

func TestInterruptedPipeOutputIsSingleLineAndExits130(t *testing.T) {
	err := interrupt(errors.Join(context.Canceled, errors.New("closing failed\nsecond line")))
	if !errors.Is(err, errInterrupted) {
		t.Fatal("interrupt lost errInterrupted")
	}
	want(t, exitCodeOf(err), 130)
	if strings.Contains(err.Error(), "\n") {
		t.Fatalf("interrupted error is not a single line: %q", err)
	}
	if strings.Contains(err.Error(), "context canceled") {
		t.Fatalf("interrupted error leaked context.Canceled: %q", err)
	}
	if !strings.Contains(err.Error(), "closing failed second line") {
		t.Fatalf("interrupted error lost its cause: %q", err)
	}
	want(t, interrupt(context.Canceled).Error(), "interrupted")

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	result := runPipe(ctx, launch{options: agent.Options{Route: agent.Route{Provider: "test", Model: "fake"}}})
	if !errors.Is(result, errInterrupted) {
		t.Fatalf("runPipe did not report an interrupt: %v", result)
	}
	want(t, exitCodeOf(result), 130)
	for _, unwanted := range []string{"\n", "context canceled", "nothing to do"} {
		if strings.Contains(result.Error(), unwanted) {
			t.Fatalf("runPipe output contains %q: %q", unwanted, result)
		}
	}
}

func TestPipedMessageSuppressesNothingToDoWhenCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	message, err := launch{}.pipedMessageContext(ctx)
	want(t, message, "")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("pipedMessageContext returned %v", err)
	}
	if strings.Contains(err.Error(), "nothing to do") {
		t.Fatalf("empty canceled input reported nothing-to-do: %v", err)
	}
}

type trackedReader struct {
	reader  *io.PipeReader
	entered chan struct{}
	exited  chan struct{}
	enter   sync.Once
	exit    sync.Once
}

func newTrackedReader(reader *io.PipeReader) *trackedReader {
	return &trackedReader{reader: reader, entered: make(chan struct{}), exited: make(chan struct{})}
}

func (r *trackedReader) Read(data []byte) (int, error) {
	r.enter.Do(func() { close(r.entered) })
	read, err := r.reader.Read(data)
	if err != nil {
		r.exit.Do(func() { close(r.exited) })
	}
	return read, err
}

func (r *trackedReader) Close() error { return r.reader.Close() }

func TestReadPipedInputStopsBlockedReaderWhenCanceled(t *testing.T) {
	reader, writer := io.Pipe()
	defer writer.Close()
	tracked := newTrackedReader(reader)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		_, err := readPipedInput(ctx, tracked)
		done <- err
	}()
	select {
	case <-tracked.entered:
	case <-time.After(time.Second):
		t.Fatal("the pipe reader never started")
	}
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("readPipedInput returned %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("readPipedInput ignored cancellation")
	}
	select {
	case <-tracked.exited:
	case <-time.After(time.Second):
		t.Fatal("the blocked pipe reader goroutine did not exit")
	}
}

type trackedDeadlineReader struct {
	conn    net.Conn
	entered chan struct{}
	exited  chan struct{}
	enter   sync.Once
	exit    sync.Once
}

func (r *trackedDeadlineReader) Read(data []byte) (int, error) {
	r.enter.Do(func() { close(r.entered) })
	read, err := r.conn.Read(data)
	if err != nil {
		r.exit.Do(func() { close(r.exited) })
	}
	return read, err
}

func (r *trackedDeadlineReader) SetReadDeadline(when time.Time) error {
	return r.conn.SetReadDeadline(when)
}

func TestReadPipedInputInterruptsDeadlineReader(t *testing.T) {
	local, remote := net.Pipe()
	defer remote.Close()
	tracked := &trackedDeadlineReader{conn: local, entered: make(chan struct{}), exited: make(chan struct{})}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		_, err := readPipedInput(ctx, tracked)
		done <- err
	}()
	select {
	case <-tracked.entered:
	case <-time.After(time.Second):
		t.Fatal("the deadline reader never started")
	}
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("readPipedInput returned %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("readPipedInput ignored cancellation")
	}
	select {
	case <-tracked.exited:
	case <-time.After(time.Second):
		t.Fatal("the deadline reader goroutine did not exit")
	}
}

func TestPastedLinesReaderExitsWhenCanceled(t *testing.T) {
	reader, writer := io.Pipe()
	defer writer.Close()
	tracked := newTrackedReader(reader)
	ctx, cancel := context.WithCancel(context.Background())
	pasted := pastedLinesFrom(ctx, tracked)
	select {
	case <-tracked.entered:
	case <-time.After(time.Second):
		t.Fatal("the login reader never started")
	}
	cancel()
	select {
	case _, open := <-pasted:
		if open {
			t.Fatal("pastedLines emitted input after cancellation")
		}
	case <-time.After(time.Second):
		t.Fatal("pastedLines did not close after cancellation")
	}
	select {
	case <-tracked.exited:
	case <-time.After(time.Second):
		t.Fatal("the login reader goroutine did not exit")
	}
}

func TestClipboardAndImagePreparationHonorCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := firstOutputContext(ctx, [][]string{{"printf", "hi"}}); !errors.Is(err, context.Canceled) {
		t.Fatalf("firstOutputContext returned %v", err)
	}
	if _, err := readClipboardImageContext(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("readClipboardImageContext returned %v", err)
	}
	if err := writeClipboardContext(ctx, "text"); !errors.Is(err, context.Canceled) {
		t.Fatalf("writeClipboardContext returned %v", err)
	}
	if _, err := read_image.PrepareContext(ctx, []byte("not an image")); !errors.Is(err, context.Canceled) {
		t.Fatalf("PrepareContext returned %v", err)
	}
}
