package main

import (
	"context"
	"strings"
	"unicode/utf8"

	"github.com/jeonghyeon-net/whale/agent"
)

func (c *chat) press(pressed key) {
	if last := len(c.pickers) - 1; last >= 0 {
		c.pressPicker(c.pickers[last], pressed)
		return
	}
	before := c.pressed
	c.pressed = pressed.name
	c.isLeaving = false
	showedKeys := c.showsKeys
	c.showsKeys = false
	if pressed.name == keyText && pressed.text == "?" && c.editor.String() == "" {
		c.showsKeys = !showedKeys
		return
	}
	switch pressed.name {
	case keyInterrupt:
		c.interrupt(before == keyInterrupt)
	case keyEscape:
		c.escape(before == keyEscape)
	case keyEndOfInput:
		c.leaveIfEmpty()
	case keyTab:
		c.acceptSuggestion()
	case keyEnter:
		c.submit((*agent.Agent).Send)
	case keyUp, keyDown:
		c.move(pressed)
	case keyText:
		c.typeText(pressed.text)
	case keyPaste:
		c.paste(pressed.text)
	case keyPasteImage:
		prefersText := !c.readsImages()
		c.startAttachment(func(ctx context.Context) { c.pasteFromClipboardContext(ctx, prefersText) })
	case keyExpand:
		c.toggleDetails()
	case keySearch:
		c.searchHistory()
	case keyTodos:
		c.feed.hidesTodos = !c.feed.hidesTodos
	case keyRedraw:
		c.needsRedraw = true
	case keySteer:
		c.steerNow()
	default:
		c.edit(pressed)
	}
}

func (c *chat) steerNow() {
	if c.isStarting() {
		return
	}
	if strings.TrimSpace(c.editor.String()) != "" {
		c.submit((*agent.Agent).Steer)
		return
	}
	if len(c.feed.waiting) > 0 {
		c.lead.Interrupt()
	}
}

func (c *chat) insert(text string) { c.edit({name: keyText, text: text}) }

func (c *chat) typeText(text string) {
	isChunk := utf8.RuneCountInString(text) > 1
	if !isChunk || !c.insertDropped(text) {
		c.insert(text)
	}
}

func (c *chat) edit(pressed key) {
	c.editor.press(pressed)
	c.suggested = c.suggest()
}

func (c *chat) move(pressed key) {
	switch {
	case c.suggested.move(pressed.name):
	case pressed.name == keyUp && c.editor.String() == "" && c.editWaiting():
	default:
		c.editor.press(pressed)
	}
}

func (c *chat) escape(isSecond bool) {
	hadSuggestions := len(c.suggested.choices) > 0
	c.suggested = {}
	if !hadSuggestions && !c.stopWork() && isSecond {
		c.editor.set("")
	}
}

func (c *chat) interrupt(isSecond bool) {
	c.suggested = {}
	switch {
	case c.isStarting() && !isSecond:
		c.stopWork()
	case c.lead == nil && isSecond:
		c.stopWork()
		c.quit()
	case c.editor.String() != "":
		c.editor.set("")
		c.pressed = ""
	case isSecond:
		c.stopWork()
		c.quit()
	case c.stopWork():
	default:
		c.isLeaving = true
	}
}

func (c *chat) stopWork() (wasWorking bool) {
	if c.busy != "" {
		c.stopBusy()
		return true
	}
	wasWorking = c.lead != nil && c.lead.IsRunning()
	if wasWorking {
		c.lead.Interrupt()
	}
	return wasWorking
}

func (c *chat) leaveIfEmpty() {
	if c.editor.String() == "" {
		c.quit()
		return
	}
	c.edit({name: keyDelete})
}

func (c *chat) toggleDetails() {
	if c.lead == nil {
		return
	}
	c.needsRedraw = true
	if c.feed.results != nil {
		c.feed.results = nil
		return
	}
	results := resultsIn(c.lead.Messages())
	if len(results) > 0 {
		c.feed.results = results
	}
}
