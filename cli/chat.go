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
	launch      launch
	display     display
	mutex       sync.Mutex
	lead        *agent.Agent
	feed        *feed
	editor      editor
	suggested   suggestions
	pickers     []*picker
	busy        string
	isLeaving   bool
	asking      chan struct{}
	changed     chan struct{}
	stopBusy    context.CancelFunc
	pressed     keyName
	showsKeys   bool
	attached    attachments
	shellNotes  []session.Content
	size        windowSizes
	resizedAt   time.Time
	needsRedraw bool
	quit        context.CancelFunc
	forks       []*fork
	forking     sync.WaitGroup
	notices     []string
	seed        uint64
	servers     serverWatch
}

func runChat(ctx context.Context, launch launch) error {
	stopKeyboard, err := startKeyboard()
	if err != nil {
		return err
	}
	defer stopKeyboard()
	ctx, quit := signal.NotifyContext(ctx, syscall.SIGTERM, syscall.SIGHUP, os.Interrupt)
	defer quit()
	created := &chat{
		launch: launch, feed: newFeed(launch.options.Directory), quit: quit, seed: rand.Uint64(),
		changed: make(chan struct{}, 1), asking: make(chan struct{}, 1),
	}
	created.display.output, created.size = os.Stdout, currentSize()
	created.update(created.start)
	go created.readKeyboard()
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
	c.inBackground(say.busyStarting, func(ctx context.Context) (func(), error) {
		opened, err := open(ctx, options)
		if err != nil && retry != nil {
			return func() {
				c.feed.fail(err)
				retry()
			}, nil
		}
		closeReplaced(previous, opened, err)
		return func() {
			changed := c.launch.options.Directory != directory
			c.launch.options.Directory = directory
			c.begin(opened, next, stamp, firstMessage)
			if changed {
				c.loadHistory()
			}
		}, err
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

func closeReplaced(previous, opened *agent.Agent, openingFailed error) {
	if previous == nil || openingFailed != nil {
		return
	}
	previous.Close()
	if opened.HasBrokenServers() {
		opened.ReloadMCPServers()
	}
}

func (c *chat) begin(opened *agent.Agent, next *feed, stamp, firstMessage string) {
	next.hasNewTitle = true
	if c.lead == nil {
		next.entries = append(next.entries, c.feed.entries...)
	}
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
		c.feed.note(markMascot(say.stopped))
	default:
		c.feed.fail(err)
	}
}

func (c *chat) close() error {
	c.stopForks()
	c.mutex.Lock()
	lead, finished := c.lead, c.feed.takeNew(c.size.columns-1, false)
	c.mutex.Unlock()
	c.display.draw(finished, {lines: {""}}, false)
	c.writeTerminalTitle(mascotLabel())
	if lead == nil {
		return nil
	}
	return lead.Close()
}
