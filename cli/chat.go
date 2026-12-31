package main

import (
	"context"
	"errors"
	"math/rand/v2"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/jeonghyeon-net/whale/agent"
	"github.com/jeonghyeon-net/whale/agent/loop"
	"github.com/jeonghyeon-net/whale/agent/session"
)

type chat struct {
	launch        launch
	display       display
	mutex         sync.Mutex
	lead          *agent.Agent
	feed          *feed
	editor        editor
	suggested     suggestions
	pickers       []*picker
	busy          string
	isLeaving     bool
	asking        chan struct{}
	changed       chan struct{}
	stopBusy      context.CancelFunc
	pressed       keyName
	showsKeys     bool
	attached      attachments
	shellNotes    []session.Content
	size          windowSizes
	resizedAt     time.Time
	needsRedraw   bool
	quit          context.CancelFunc
	forks         []*fork
	forking       sync.WaitGroup
	notices       []string
	seed          uint64
	servers       serverWatch
	life          context.Context
	cancelLife    context.CancelFunc
	closed        bool
	background    sync.WaitGroup
	backgroundSeq uint64
	attachments   attachmentTracker
}

const attachmentCloseWait = 250 * time.Millisecond

type attachmentTracker struct {
	mutex  sync.Mutex
	active int
	closed bool
	done   chan struct{}
}

func (t *attachmentTracker) start() bool {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	if t.closed {
		return false
	}
	if t.active == 0 {
		t.done = make(chan struct{})
	}
	t.active++
	return true
}

func (t *attachmentTracker) end() {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	t.active--
	if t.active == 0 && t.done != nil {
		close(t.done)
		t.done = nil
	}
}

func (t *attachmentTracker) close() {
	t.mutex.Lock()
	t.closed = true
	t.mutex.Unlock()
}

func (t *attachmentTracker) wait(grace time.Duration) {
	t.mutex.Lock()
	if t.active == 0 {
		t.mutex.Unlock()
		return
	}
	done := t.done
	t.mutex.Unlock()
	timer := time.NewTimer(grace)
	defer timer.Stop()
	select {
	case <-done:
	case <-timer.C:
	}
}

func runChat(ctx context.Context, launch launch) error {
	stopKeyboard, err := startKeyboard()
	if err != nil {
		return err
	}
	defer func() {
		stopKeyboard()
		// runChat is a one-shot CLI entry point. After close has canceled the
		// chat lifetime and stopKeyboard has restored the terminal mode, closing
		// process stdin unblocks any remaining keyboard reader before exit.
		// Don't reuse runChat with shared or embedded stdin; tests must isolate
		// stdin rather than invoking it against the process's os.Stdin.
		_ = os.Stdin.Close()
	}()
	ctx, quit := signal.NotifyContext(ctx, syscall.SIGTERM, syscall.SIGHUP, os.Interrupt)
	defer quit()
	ctx, stopLife := context.WithCancel(ctx)
	defer stopLife()
	launch.pruneLife = ctx
	created := &chat{
		launch: launch, feed: newFeed(launch.options.Directory), quit: quit, seed: rand.Uint64(),
		changed: make(chan struct{}, 1), asking: make(chan struct{}, 1), life: ctx, cancelLife: stopLife,
	}
	created.display.output, created.size = os.Stdout, currentSize()
	launch.pruneTasks = &created.background
	created.launch = launch
	created.update(created.start)
	go created.readKeyboard(ctx)
	created.drawUntil(ctx)
	return created.close()
}

func (c *chat) start() {
	c.loadHistory()
	c.startSession()
}

func (c *chat) loadHistory() {
	history, err := readHistory(c.launch.options.Home, c.launch.options.Directory)
	if err != nil {
		c.feed.fail(err)
	}
	c.editor.history, c.editor.shown = history, len(history)
}

func (c *chat) startSession() {
	if c.launch.isContinued && c.launch.hasNoSession() {
		c.feed.fail(errNoSession())
		c.launch.isContinued = false
	}
	if c.launch.options.Route.Model == "" {
		c.chooseModel("")
		return
	}
	c.startChosen()
}

func (c *chat) startChosen() {
	if c.launch.isResuming {
		c.resumeAtStart()
		return
	}
	c.open(c.launch.open, c.launch.firstMessage)
}

func (c *chat) update(change func()) {
	c.mutex.Lock()
	if c.closed {
		c.mutex.Unlock()
		return
	}
	change()
	c.mutex.Unlock()
	select {
	case c.changed <- struct{}{}:
	default:
	}
}

func (c *chat) readKeyboard(ctx context.Context) {
	for pressed := range readKeysContext(ctx, os.Stdin) {
		c.update(func() { c.press(pressed) })
	}
	c.quit()
}

type opener func(ctx context.Context, options agent.Options) (*agent.Agent, error)

func (c *chat) open(open opener, firstMessage string) {
	c.openIn(c.launch.options.Directory, open, firstMessage, nil)
}

func (c *chat) openIn(directory string, open opener, firstMessage string, retry func()) {
	next, options, previous := newFeed(directory), c.launch.options, c.lead
	options.Directory = directory
	stamp := serverStamp(options.Home, options.Directory)
	options.User = c
	options.Show = func(from agent.Name, event loop.Event) { c.showEvent(next, from, event) }
	c.runInBackground(say.busyStarting, func(ctx context.Context, seq uint64) (report func(), after func(), discard func(), err error) {
		opened, err := open(ctx, options)
		if ctx.Err() != nil {
			if opened != nil {
				opened.Close()
			}
			return nil, nil, nil, ctx.Err()
		}
		if err != nil {
			if opened != nil {
				opened.Close()
			}
			if retry != nil {
				failure := err
				return func() {
					c.feed.fail(failure)
					retry()
				}, nil, nil, nil
			}
			return nil, nil, nil, err
		}
		report = func() {
			changed := c.launch.options.Directory != directory
			c.launch.options.Directory = directory
			if previous != nil {
				c.busy = say.busyStarting
				c.begin(opened, next, stamp, "")
			} else {
				c.begin(opened, next, stamp, firstMessage)
			}
			if changed {
				c.loadHistory()
			}
		}
		if previous != nil {
			after = func() {
				closePrevious(previous)
				if opened.HasBrokenServers() {
					_ = opened.ReloadMCPServersContext(ctx)
				}
				c.update(func() {
					if c.backgroundSeq != seq || c.lead != opened || c.busy != say.busyStarting {
						return
					}
					c.busy = ""
					if ctx.Err() != nil {
						c.feed.note(markMascot(say.stopped))
						return
					}
					if firstMessage != "" {
						c.send([]session.Content{{Text: firstMessage}})
					}
				})
			}
		}
		discard = func() { opened.Close() }
		return report, after, discard, nil
	})
}

func (c *chat) isStarting() bool { return c.busy != "" && c.busy == say.busyStarting }

func (c *chat) showEvent(shown *feed, from agent.Name, event loop.Event) {
	var images []string
	if from == agent.LeadName {
		images = imagesIn(event)
	}
	c.update(func() {
		c.noticeEnd(from, event, shown.turn.started)
		shown.images = images
		shown.show(from, event)
	})
}

func closePrevious(previous *agent.Agent) {
	if previous != nil {
		previous.Close()
	}
}

func (c *chat) begin(opened *agent.Agent, next *feed, stamp, firstMessage string) {
	next.hasNewTitle = true
	if c.lead == nil {
		next.entries = append(next.entries, c.feed.entries...)
		next.shown = min(c.feed.shown, len(c.feed.entries))
	}
	c.attached.retain(c.editor.String())
	c.needsRedraw = c.lead != nil
	c.lead, c.feed = opened, next
	c.servers = {stamp: stamp}
	for _, problem := range opened.Problems() {
		next.fail(problem)
	}
	next.replay(opened.Messages())
	c.remember(opened.Route())
	if firstMessage != "" {
		c.send([]session.Content{{Text: firstMessage}})
	}
}

// inBackground starts a tracked background task. The caller must hold c.mutex.
func (c *chat) inBackground(label string, work func(ctx context.Context) (report func(), err error)) {
	c.runInBackground(label, func(ctx context.Context, _ uint64) (func(), func(), func(), error) {
		report, err := work(ctx)
		return report, nil, nil, err
	})
}

// runInBackground starts a tracked background task whose report is applied only
// if it is still current and the chat is open. discard runs when the report is
// dropped; after runs outside the mutex only after a successful commit. The
// caller must hold c.mutex.
func (c *chat) runInBackground(label string, work func(ctx context.Context, seq uint64) (report func(), after func(), discard func(), err error)) {
	if c.closed {
		return
	}
	if c.stopBusy != nil {
		c.stopBusy()
	}
	if c.life == nil {
		c.life, c.cancelLife = context.WithCancel(context.Background())
	}
	ctx, stop := context.WithCancel(c.life)
	c.backgroundSeq++
	seq := c.backgroundSeq
	c.busy, c.stopBusy = label, stop
	c.background.Add(1)
	go func() {
		defer c.background.Done()
		defer stop()
		report, after, discard, err := work(ctx, seq)
		committed := c.updateIf(func() bool {
			if c.backgroundSeq != seq {
				return false
			}
			c.finishWork(report, err)
			return true
		})
		if committed && err == nil {
			if after != nil {
				after()
			}
			return
		}
		if discard != nil {
			discard()
		}
	}()
}

func (c *chat) updateIf(change func() bool) bool {
	c.mutex.Lock()
	if c.closed {
		c.mutex.Unlock()
		return false
	}
	accepted := change()
	c.mutex.Unlock()
	if accepted {
		select {
		case c.changed <- struct{}{}:
		default:
		}
	}
	return accepted
}

func (c *chat) startAttachment(work func(context.Context)) {
	life := c.life
	if life == nil {
		life = context.Background()
	}
	if life.Err() != nil || !c.attachments.start() {
		return
	}
	go func() {
		defer c.attachments.end()
		work(life)
	}()
}

func (c *chat) finishWork(report func(), err error) {
	c.busy = ""
	switch {
	case err == nil:
		report()
	case errors.Is(err, context.Canceled):
		c.feed.note(markMascot(say.stopped))
	default:
		c.feed.fail(err)
	}
}

func (c *chat) close() error {
	c.mutex.Lock()
	c.closed = true
	c.attachments.close()
	if c.cancelLife != nil {
		c.cancelLife()
	}
	if c.stopBusy != nil {
		c.stopBusy()
	}
	c.mutex.Unlock()
	c.stopForks()
	c.attachments.wait(attachmentCloseWait)
	c.background.Wait()
	c.mutex.Lock()
	columns := c.size.columns
	if columns <= 0 {
		columns = 80
	}
	lead, finished := c.lead, c.feed.takeNew(columns-1, false)
	c.mutex.Unlock()
	if c.display.output != nil {
		c.display.draw(finished, {lines: {""}}, false)
		c.writeTerminalTitle(mascotLabel())
	}
	if lead == nil {
		return nil
	}
	return lead.Close()
}
