package main

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/jeonghyeon-net/whale/agent/session"
)

var errNoModel = errors.New("choose a model first with /model, or sign in with /login")

type command struct {
	name         string
	description  string
	needsSession bool
	run          func(c *chat, argument string)
}

var commands []command

func init() {
	commands = []command{
		{"model", "choose the model, or name it: /model provider/model", false, (*chat).chooseModel},
		{"effort", "choose how much the model thinks", true, (*chat).chooseEffort},
		{"login", "sign in, or add an api key", false, (*chat).login},
		{"goal", "keep working until it is reached: /goal <objective>, edit <objective>, pause, resume, clear", true, (*chat).steerGoal},
		{"compact", "summarize the conversation now", true, (*chat).compact},
		{"fork", "copy this conversation into a new session: /fork [task]", true, (*chat).forkSession},
		{"forks", "show or cancel running forked sessions: /forks, /forks cancel <session>", true, (*chat).forksCommand},
		{"clear", "start a new session", true, (*chat).startNew},
		{"new", "start a new session", true, (*chat).startNew},
		{"resume", "go back to an earlier session of this directory", true, (*chat).chooseSession},
		{"clean", "delete old sessions in this directory, keeping the newest N (default 50): /clean [N]", false, (*chat).cleanSessions},
		{"jobs", "show background jobs", true, func(c *chat, _ string) { c.feed.note(c.lead.DescribeJobs()) }},
		{"agents", "show subagents", true, func(c *chat, _ string) { c.feed.note(c.lead.DescribeAgents()) }},
		{"usage", "show what is left of each account", false, (*chat).showUsage},
		{"skills", "show skills and where they are", true, func(c *chat, _ string) { c.feed.note(c.lead.DescribeSkills()) }},
		{"mcp", "show MCP servers", true, func(c *chat, _ string) { c.feed.note(c.lead.DescribeServers()) }},
		{"init", "write an AGENTS.md for this project", true, (*chat).writeInstructions},
		{"copy", "copy the last answer", true, (*chat).copyAnswer},
		{"help", "show commands and keys", false, (*chat).showHelp},
		{"exit", "leave whale", false, func(c *chat, _ string) { c.quit() }},
		{"quit", "leave whale", false, func(c *chat, _ string) { c.quit() }},
	}
}

func (c *chat) runCommand(text string, content []session.Content) (isCommand bool) {
	name, argument, _ := strings.Cut(text, " ")
	name, hasSlash := strings.CutPrefix(name, "/")
	if !hasSlash || strings.Contains(name, "/") {
		return false
	}
	matching := c.commandsStartingWith(name)
	isSkill := len(matching) > 0 && matching[0].name == name && matching[0].run == nil
	if !isSkill {
		c.feed.showUser(text)
	}
	switch {
	case len(matching) == 0 || matching[0].name != name:
		c.feed.fail(fmt.Errorf("there is no command or skill /%s; /help lists the commands", name))
	case matching[0].needsSession && c.lead == nil:
		c.feed.fail(errNoModel)
	case c.busy != "" && name != "quit" && name != "forks":
		c.feed.fail(fmt.Errorf("still %s; try again in a moment", c.busy))
	case isSkill:
		c.useSkill(name, content)
	default:
		matching[0].run(c, strings.TrimSpace(argument))
	}
	return true
}

func (c *chat) commandsStartingWith(name string) []command {
	matching := slices.DeleteFunc(slices.Concat(commands, c.skillCommands()), func(one command) bool {
		return !strings.HasPrefix(one.name, name)
	})
	if exact := slices.IndexFunc(matching, func(one command) bool { return one.name == name }); exact > 0 {
		matching[0], matching[exact] = matching[exact], matching[0]
	}
	return matching
}

func (c *chat) skillCommands() []command {
	if c.lead == nil {
		return nil
	}
	var found []command
	for _, skill := range c.lead.Skills() {
		found = append(found, {skill.Name, skill.Text, true, nil})
	}
	return found
}

func (c *chat) useSkill(name string, content []session.Content) {
	c.expect(content)
	if err := c.lead.UseSkill(name, content...); err != nil {
		c.feed.waiting = c.feed.waiting[:len(c.feed.waiting)-1]
		c.feed.fail(err)
	}
}

const askForInstructions = "Study this repository and write an AGENTS.md at its root for coding agents that will work here: how to build, lint and test (including a single test), the architecture that takes several files to understand, and conventions that are not obvious. Improve the file if it exists. Leave out what is obvious or easy to discover."

func (c *chat) writeInstructions(string) { c.send([]session.Content{{Text: askForInstructions}}) }

func (c *chat) copyAnswer(string) {
	answer := lastAnswer(c.lead.Messages())
	if answer == "" {
		c.feed.fail(errors.New("there is no answer to copy yet"))
		return
	}
	c.inBackground("copying", func(context.Context) (report func(), err error) {
		return func() { c.feed.note("Copied the last answer") }, writeClipboard(answer)
	})
}

func lastAnswer(messages []session.Message) (text string) {
	for _, message := range messages {
		answer, _ := message.(session.AssistantMessage)
		text = cmp.Or(answer.Text, text)
	}
	return text
}

func commandChoices(commands []command) []choice {
	var choices []choice
	for _, command := range commands {
		choices = append(choices, {label: "/" + command.name, description: clean(command.description)})
	}
	return choices
}

func (c *chat) showHelp(string) {
	var lines []string
	for _, command := range commands {
		lines = append(lines, fmt.Sprintf("/%-8s %s", command.name, command.description))
	}
	lines = append(lines, "/<skill>  use a skill", "")
	c.feed.note(strings.Join(append(lines, keyHelp...), "\n"))
}

var keyHelp = []string{
	"  ! command     run a shell command and show it to the model",
	"  / command     run a command or a skill",
	"  @ path        refer to a file or folder; drag or paste files and images",
	"  ctrl+v        paste an image or text from the clipboard",
	"  enter         send; while whale works, the message joins the current turn",
	"  ctrl+enter    send queued messages now",
	"  ctrl+x ctrl+s send queued messages now",
	"  alt+enter     new line (also ctrl+j, or \\ before enter)",
	"  esc           interrupt; queued messages go next; twice clears the input",
	"  up, down      earlier prompts; up first takes back messages that still wait",
	"  ctrl+r        search earlier prompts",
	"  ctrl+o        show or hide all tool output",
	"  ctrl+t        show or hide the todo list",
	"  ctrl+l        draw the screen again",
	"  ctrl+c        clear the input, interrupt, or press twice to quit",
	"  ?             show or hide this shortcut help",
}
