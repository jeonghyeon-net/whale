package main

import "strings"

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
		c.submit()
	case keyUp, keyDown:
		c.move(pressed)
	case keyPaste:
		c.paste(pressed.text)
	case keyPasteImage:
		c.pasteFromClipboard()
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
	if c.busy == startingUp {
		return
	}
	text := strings.TrimSpace(c.editor.String())
	if text == "" {
		if c.lead != nil && len(c.feed.waiting) > 0 && c.lead.IsRunning() {
			c.lead.Interrupt()
		}
		return
	}
	wasRunning := c.lead != nil && c.lead.IsRunning()
	if c.submit() && wasRunning && c.lead != nil {
		c.lead.Interrupt()
	}
}

func (c *chat) edit(pressed key) {
	c.editor.press(pressed)
	if pressed.name == keyText && c.takePathInput() {
		return
	}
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
	if c.busy == startingUp {
		c.stopWork()
		if isSecond {
			c.quit()
		}
		return
	}
	switch {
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
