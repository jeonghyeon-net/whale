package main

import (
	"context"
	"fmt"
	"strings"

	"github.com/jeonghyeon-net/whale/agent/session"
)

func (c *chat) submit() (sentToLead bool) {
	if strings.HasPrefix(c.editor.String(), "/") {
		c.acceptSuggestion()
	}
	text := strings.TrimSpace(c.editor.String())
	if text == "" {
		return false
	}
	if c.busy == startingUp && !strings.HasPrefix(text, "/") {
		return false
	}
	if c.consumeSubmittedPath(text) {
		return false
	}
	c.suggested = {}
	c.editor.take()
	content := c.attached.expand(text)
	if err := saveHistory(c.launch.options.Home, c.launch.options.Directory, content[0].Text); err != nil {
		c.feed.fail(err)
	}
	command, isShell := strings.CutPrefix(text, "!")
	switch {
	case isShell:
		c.runShell(strings.TrimSpace(command))
		return false
	case !c.runCommand(text, content):
		c.send(content)
		return true
	default:
		return false
	}
}

func (c *chat) send(content []session.Content) {
	if c.lead == nil {
		c.feed.fail(errNoModel)
		return
	}
	c.expect(content)
	c.lead.Send(append(c.takeShellNotes(), content...)...)
}

func (c *chat) expect(content []session.Content) {
	c.feed.waiting = append(c.feed.waiting, textIn({Content: content}))
}

func (c *chat) editWaiting() (hasTaken bool) {
	if c.lead == nil || len(c.feed.waiting) == 0 || !c.lead.TakeBack() {
		return false
	}
	c.editor.set(strings.Join(c.feed.waiting, "\n"))
	c.feed.waiting = nil
	return true
}

func (c *chat) runShell(command string) {
	c.feed.showUser("! " + command)
	if c.lead == nil {
		c.feed.fail(errNoModel)
		return
	}
	if c.busy != "" {
		c.feed.fail(fmt.Errorf("still %s; try again in a moment", c.busy))
		return
	}
	lead := c.lead
	c.inBackground("running the command", func(ctx context.Context) (report func(), err error) {
		output, err := lead.RunShell(ctx, command)
		return func() { c.showShell(command, output) }, err
	})
}

func (c *chat) showShell(command, output string) {
	c.shellNotes = append(c.shellNotes, {Text: "<bash-input>" + command + "</bash-input>\n<bash-output>\n" + output + "\n</bash-output>\nThe user ran this command. Take it into account; do not answer it by itself."})
	c.feed.addReply(clean(strings.Trim(output, "\n")), plain)
}

func (c *chat) takeShellNotes() []session.Content {
	notes := c.shellNotes
	c.shellNotes = nil
	return notes
}
