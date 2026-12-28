package main

import (
	"context"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/jeonghyeon-net/whale/agent"
	"github.com/jeonghyeon-net/whale/agent/loop"
)

type chat struct {
	launch    launch
	display   display
	mutex     sync.Mutex
	lead      *agent.Agent
	feed      *feed
	editor    editor
	pickers   []*picker
	busy      string
	isLeaving bool
	asking    sync.Mutex
	changed   chan struct{}
	quit      context.CancelFunc
	failure   error
}

func runChat(ctx context.Context, launch launch) error {
	stopKeyboard, err := startKeyboard()
	if err != nil {
		return err
	}
	defer stopKeyboard()
	ctx, quit := signal.NotifyContext(ctx, syscall.SIGTERM, syscall.SIGHUP)
	defer quit()
	created := &chat{launch: launch, feed: newFeed(launch.options.Directory), changed: make(chan struct{}, 1), quit: quit}
	created.display.output = os.Stdout
	go created.readKeyboard()
	created.open(ctx, launch.open, launch.firstMessage)
	created.drawUntil(ctx)
	return created.close()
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

func (c *chat) open(ctx context.Context, open opener, firstMessage string) {
	next, options, previous := newFeed(c.launch.options.Directory), c.launch.options, c.lead
	options.User = c
	options.Show = func(from agent.Name, event loop.Event) { c.update(func() { next.show(from, event) }) }
	c.inBackground("starting", func() (report func(), err error) {
		opened, err := open(ctx, options)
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
	next.finished, next.last = c.feed.takeFinished(), c.feed.last
	c.lead, c.feed = opened, next
	for _, problem := range opened.Problems() {
		next.fail(problem)
	}
	next.replay(opened.Messages())
	if firstMessage != "" {
		c.send(firstMessage)
	}
}

func (c *chat) inBackground(label string, work func() (report func(), err error)) {
	c.busy = label
	go func() {
		report, err := work()
		c.update(func() { c.finishWork(report, err) })
	}()
}

func (c *chat) finishWork(report func(), err error) {
	c.busy = ""
	switch {
	case err == nil:
		report()
	case c.lead == nil:
		c.failure = err
		c.quit()
	default:
		c.feed.fail(err)
	}
}

func (c *chat) send(text string) {
	c.feed.waiting = append(c.feed.waiting, text)
	c.lead.Send({Text: text})
}

func (c *chat) press(pressed key) {
	if last := len(c.pickers) - 1; last >= 0 {
		c.pressPicker(c.pickers[last], pressed)
		return
	}
	wasLeaving := c.isLeaving
	c.isLeaving = false
	switch pressed.name {
	case keyInterrupt:
		c.interrupt(wasLeaving)
	case keyEscape:
		c.stopTurn()
	case keyEndOfInput:
		c.leaveIfEmpty()
	case keyTab:
		c.completeCommand()
	case keyEnter:
		c.submit()
	default:
		c.editor.press(pressed)
	}
}

func (c *chat) interrupt(wasLeaving bool) {
	switch {
	case c.editor.String() != "":
		c.editor.set("")
	case c.stopTurn():
	case wasLeaving:
		c.quit()
	default:
		c.isLeaving = true
	}
}

func (c *chat) stopTurn() (wasRunning bool) {
	wasRunning = c.lead != nil && c.lead.IsRunning()
	if wasRunning {
		c.lead.Interrupt()
	}
	return wasRunning
}

func (c *chat) leaveIfEmpty() {
	if c.editor.String() == "" {
		c.quit()
		return
	}
	c.editor.press({name: keyDelete})
}

func (c *chat) submit() {
	text := strings.TrimSpace(c.editor.String())
	if text == "" || c.lead == nil {
		return
	}
	if before, isContinued := strings.CutSuffix(c.editor.String(), `\`); isContinued {
		c.editor.set(before + "\n")
		return
	}
	c.editor.take()
	if !c.runCommand(text) {
		c.send(text)
	}
}

const (
	frameInterval   = 16 * time.Millisecond
	spinnerInterval = 100 * time.Millisecond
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

func (c *chat) draw() {
	columns, rows := windowSize()
	c.mutex.Lock()
	finished := c.feed.takeFinished()
	live := c.view(columns-1, rows)
	c.mutex.Unlock()
	if c.display.draw(finished, live, columns) != nil {
		c.quit()
	}
}

func (c *chat) close() error {
	c.mutex.Lock()
	lead := c.lead
	finished := c.feed.takeFinished()
	c.mutex.Unlock()
	columns, _ := windowSize()
	c.display.draw(finished, block{}, columns)
	if lead == nil {
		return c.failure
	}
	return lead.Close()
}
