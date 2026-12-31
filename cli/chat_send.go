package main

import (
	"context"
	"fmt"
	"strings"

	"github.com/jeonghyeon-net/whale/agent"
	"github.com/jeonghyeon-net/whale/agent/session"
)

type sender func(lead *agent.Agent, content ...session.Content)

func (c *chat) submit(send sender) {
	if strings.HasPrefix(c.editor.String(), "/") {
		c.acceptSuggestion()
	}
	text := strings.TrimSpace(c.editor.String())
	if text == "" || c.isStarting() && !strings.HasPrefix(text, "/") {
		return
	}
	c.suggested = {}
	c.editor.take()
	content := c.attached.expand(text)
	c.attached.forget(text)
	if err := saveHistory(c.launch.options.Home, c.launch.options.Directory, content[0].Text); err != nil {
		c.feed.fail(err)
	}
	command, isShell := strings.CutPrefix(content[0].Text, "!")
	switch {
	case isShell:
		c.runShell(text, strings.TrimSpace(command))
	case !c.runCommand(text, content):
		c.sendWith(send, content)
	}
}

func (c *chat) send(content []session.Content) { c.sendWith((*agent.Agent).Send, content) }

func (c *chat) sendWith(send sender, content []session.Content) {
	if c.lead == nil {
		c.feed.fail(errNoModel())
		return
	}
	c.expect(content)
	send(c.lead, append(c.takeShellNotes(), content...)...)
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

func (c *chat) runShell(typed, command string) {
	c.feed.showUser("! " + strings.TrimSpace(typed[1:]))
	if c.lead == nil {
		c.feed.fail(errNoModel())
		return
	}
	if c.busy != "" {
		c.feed.fail(fmt.Errorf(say.errStillBusy, markMascot(c.busy)))
		return
	}
	lead := c.lead
	c.inBackground(say.busyRunningCommand, func(ctx context.Context) (report func(), err error) {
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
