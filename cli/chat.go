package main

import (
	"context"
	"errors"
	"os"
	"os/signal"
	"slices"
	"sync"
	"syscall"
	"time"

	"github.com/jeonghyeon-net/whale/agent"
	"github.com/jeonghyeon-net/whale/agent/loop"
	"github.com/jeonghyeon-net/whale/agent/session"
)

type chat struct {
	launch       launch
	display      display
	mutex        sync.Mutex
	lead         *agent.Agent
	feed         *feed
	editor       editor
	suggested    suggestions
	pickers      []*picker
	busy         string
	isLeaving    bool
	asking       chan struct{}
	changed      chan struct{}
	stopBusy     context.CancelFunc
	pressed      keyName
	showsKeys    bool
	attached     attachments
	shellNotes   []session.Content
	size         windowSizes
	resizedAt    time.Time
	needsRedraw  bool
	quit         context.CancelFunc
	forks        sync.WaitGroup
	cancelForks  []context.CancelFunc
	forkRuns     map[string]*runningFork
	isClosed     bool
	notifies     []string
	seed         uint64
	mcpStamp     string
	mcpReloading bool
	mcpChecked   time.Time
}

func runChat(ctx context.Context, launch launch) error {
	stopKeyboard, err := startKeyboard()
	if err != nil {
		return err
	}
	defer stopKeyboard()
	ctx, quit := signal.NotifyContext(ctx, syscall.SIGTERM, syscall.SIGHUP)
	defer quit()
	created := &chat{launch: launch, feed: newFeed(launch.options.Directory), changed: make(chan struct{}, 1), asking: make(chan struct{}, 1), quit: quit, seed: uint64(time.Now().UnixNano())}
	created.display.output, created.size = os.Stdout, currentSize()
	created.update(created.start)
	go created.readKeyboard()
	created.drawUntil(ctx)
	return created.close()
}

func (c *chat) start() {
	history, err := readHistory(c.launch.options.Home, c.launch.options.Directory)
	if err != nil {
		c.feed.fail(err)
	}
	c.editor.history, c.editor.shown = history, len(history)
	if c.launch.isContinued && c.launch.hasNoSession() {
		c.feed.fail(errNoSession)
		c.launch.isContinued = false
	}
	if c.launch.options.Route.Model == "" {
		c.chooseModel("")
		return
	}
	c.open(c.launch.open, c.launch.firstMessage)
}

func (c *chat) update(change func()) {
	c.mutex.Lock()
	change()
	c.mutex.Unlock()
	select {
	case c.changed <- struct{}{}:
	default:
	}
}

func (c *chat) readKeyboard() {
	for pressed := range readKeys(os.Stdin) {
		c.update(func() { c.press(pressed) })
	}
	c.quit()
}

const startingUp = "starting"

type opener func(ctx context.Context, options agent.Options) (*agent.Agent, error)

func (c *chat) open(open opener, firstMessage string) {
	next, options, previous := newFeed(c.launch.options.Directory), c.launch.options, c.lead
	options.User = c
	options.Show = func(from agent.Name, event loop.Event) {
		c.update(func() {
			started := next.turn.started
			next.show(from, event)
			if from == agent.LeadName {
				if finished, isFinished := event.(loop.TurnFinished); isFinished && !errors.Is(finished.Err, context.Canceled) {
					c.queueTurnNotification(started, finished.Err)
				}
			}
		})
	}
	c.inBackground(startingUp, func(ctx context.Context) (report func(), err error) {
		opened, err := open(context.WithoutCancel(ctx), options)
		closeReplaced(previous, err)
		return func() { c.begin(opened, next, firstMessage) }, err
	})
}

func closeReplaced(previous *agent.Agent, openingFailed error) {
	if previous != nil && openingFailed == nil {
		previous.Close()
	}
}

func (c *chat) begin(opened *agent.Agent, next *feed, firstMessage string) {
	next.titleDirty = true
	if c.lead == nil {
		next.entries = append(next.entries, c.feed.entries...)
	}
	c.needsRedraw = c.lead != nil
	c.lead, c.feed = opened, next
	c.mcpStamp = mcpConfigStamp(c.launch.options.Home, c.launch.options.Directory)
	c.mcpReloading = false
	for _, problem := range opened.Problems() {
		next.fail(problem)
	}
	next.replay(opened.Messages())
	c.remember(opened.Route())
	if firstMessage != "" {
		c.send([]session.Content{{Text: firstMessage}})
	}
}

func (c *chat) inBackground(label string, work func(ctx context.Context) (report func(), err error)) {
	ctx, stop := context.WithCancel(context.Background())
	c.busy, c.stopBusy = label, stop
	go func() {
		defer stop()
		report, err := work(ctx)
		c.update(func() { c.finishWork(report, err) })
	}()
}

func (c *chat) finishWork(report func(), err error) {
	c.busy = ""
	switch {
	case err == nil:
		report()
	case errors.Is(err, context.Canceled):
		c.feed.note(tr("stopped"))
	default:
		c.feed.fail(err)
	}
}

const (
	frameInterval   = 16 * time.Millisecond
	spinnerInterval = 160 * time.Millisecond
)

func (c *chat) drawUntil(ctx context.Context) {
	spinning := time.NewTicker(spinnerInterval)
	defer spinning.Stop()
	resized := make(chan os.Signal, 1)
	signal.Notify(resized, syscall.SIGWINCH)
	for ctx.Err() == nil {
		c.draw()
		time.Sleep(frameInterval)
		select {
		case <-c.changed:
		case <-spinning.C:
		case <-resized:
		case <-ctx.Done():
		}
	}
}

const settledAfter = 60 * time.Millisecond

func (c *chat) draw() {
	c.mutex.Lock()
	size := currentSize()
	if size != c.size {
		c.size, c.resizedAt, c.needsRedraw = size, time.Now(), true
	}
	if time.Since(c.resizedAt) < settledAfter {
		c.mutex.Unlock()
		return
	}
	finished, isRedraw := c.feed.takeNew(size.columns-1, c.needsRedraw), c.needsRedraw
	c.needsRedraw = false
	title := ""
	showTitle := false
	if c.lead != nil && c.feed.titleDirty {
		c.feed.titleDirty = false
		title = terminalWindowTitle(c.lead.SessionTitle())
		showTitle = true
	}
	notifies := c.notifies
	c.notifies = nil
	checkMCP := false
	lead := c.lead
	if lead != nil && !c.mcpReloading && time.Since(c.mcpChecked) >= time.Second && !lead.IsAnyoneBusy() {
		c.mcpChecked = time.Now()
		checkMCP = true
	}
	live := c.view(size.columns-1, size.rows)
	c.mutex.Unlock()
	if c.display.draw(finished, live, isRedraw) != nil {
		c.quit()
	}
	if showTitle && title != "" {
		c.writeTerminalTitle(title)
	}
	c.sendNotifications(notifies)
	if checkMCP {
		c.reloadMCPIfChanged(lead)
	}
}

func (c *chat) close() error {
	c.mutex.Lock()
	c.isClosed = true
	cancels := slices.Clone(c.cancelForks)
	c.cancelForks = nil
	c.mutex.Unlock()
	for _, cancel := range cancels {
		cancel()
	}
	c.forks.Wait()
	c.mutex.Lock()
	lead := c.lead
	finished := c.feed.takeNew(c.size.columns-1, false)
	c.mutex.Unlock()
	c.display.draw(finished, {lines: {""}}, false)
	c.writeTerminalTitle(defaultTerminalTitle())
	if lead == nil {
		return nil
	}
	return lead.Close()
}
