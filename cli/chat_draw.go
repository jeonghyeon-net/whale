package main

import (
	"cmp"
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"
)

const (
	frameInterval   = 16 * time.Millisecond
	spinnerInterval = 160 * time.Millisecond
)

func (c *chat) drawUntil(ctx context.Context) {
	spinning := time.NewTicker(spinnerInterval)
	defer spinning.Stop()
	resized := make(chan os.Signal, 1)
	signal.Notify(resized, syscall.SIGWINCH)
	defer signal.Stop(resized)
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

type screen struct {
	finished []string
	live     block
	isRedraw bool
	title    string
	notices  []string
}

func (c *chat) draw() {
	next, isReady := c.nextScreen()
	if !isReady {
		return
	}
	if c.display.draw(next.finished, next.live, next.isRedraw) != nil {
		c.quit()
	}
	c.writeTerminalTitle(next.title)
	c.sendNotices(next.notices)
	c.reloadChangedServers()
}

func (c *chat) nextScreen() (next screen, isReady bool) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	if size := currentSize(); size != c.size {
		c.size, c.resizedAt, c.needsRedraw = size, time.Now(), true
	}
	if time.Since(c.resizedAt) < settledAfter {
		return {}, false
	}
	next = {
		finished: c.feed.takeNew(c.size.columns-1, c.needsRedraw),
		live:     c.view(c.size.columns-1, c.size.rows),
		isRedraw: c.needsRedraw, title: c.newTitle(), notices: c.notices,
	}
	c.needsRedraw, c.notices = false, nil
	return next, true
}

func (c *chat) newTitle() string {
	if c.lead == nil || !c.feed.hasNewTitle {
		return ""
	}
	c.feed.hasNewTitle = false
	return cmp.Or(c.lead.SessionTitle(), mascotLabel())
}
