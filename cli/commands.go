package main

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/jeonghyeon-net/whale/agent"
	"github.com/jeonghyeon-net/whale/agent/session"
)

func errNoModel() error { return errors.New(say.errNoModel) }

type command struct {
	name         string
	description  string
	needsSession bool
	run          func(c *chat, argument string)
}

func builtIn() []command {
	all := []command{
		{name: "model", run: (*chat).chooseModel},
		{name: "effort", needsSession: true, run: (*chat).chooseEffort},
		{name: "login", run: (*chat).login},
		{name: "goal", needsSession: true, run: (*chat).steerGoal},
		{name: "compact", needsSession: true, run: (*chat).compact},
		{name: "fork", needsSession: true, run: (*chat).forkSession},
		{name: "forks", needsSession: true, run: (*chat).showForks},
		{name: "clear", needsSession: true, run: (*chat).startNew},
		{name: "new", needsSession: true, run: (*chat).startNew},
		{name: "resume", needsSession: true, run: (*chat).chooseSession},
		{name: "clean", run: (*chat).cleanSessions},
		{name: "jobs", needsSession: true, run: showing((*agent.Agent).DescribeJobs)},
		{name: "agents", needsSession: true, run: showing((*agent.Agent).DescribeAgents)},
		{name: "usage", run: (*chat).showUsage},
		{name: "skills", needsSession: true, run: showing((*agent.Agent).DescribeSkills)},
		{name: "mcp", needsSession: true, run: showing((*agent.Agent).DescribeServers)},
		{name: "init", needsSession: true, run: (*chat).writeInstructions},
		{name: "copy", needsSession: true, run: (*chat).copyAnswer},
		{name: "help", run: (*chat).showHelp},
		{name: "exit", run: func(c *chat, _ string) { c.quit() }},
		{name: "quit", run: func(c *chat, _ string) { c.quit() }},
	}
	for index, one := range all {
		all[index].description = say.commands[one.name]
	}
	return all
}

func showing(describe func(*agent.Agent) string) func(*chat, string) {
	return func(c *chat, _ string) { c.feed.note(inOurWords(describe(c.lead))) }
}

var listedState = regexp.MustCompile(`(?m)^(\S+) \[(?:bash\] )?([a-z ]+)\]? — (root agent$)?`)

func inOurWords(list string) string {
	if list == "(no background jobs)" {
		return say.jobsNone
	}
	return listedState.ReplaceAllStringFunc(list, func(line string) string {
		found := listedState.FindStringSubmatch(line)
		isLead := found[3] != ""
		return found[1] + " · " + cmp.Or(say.listStates[found[2]], found[2]) + " — " + strings.Repeat(mascotLabel(), amount(isLead))
	})
}

func (c *chat) runCommand(text string, content []session.Content) (isCommand bool) {
	name, _, _ := strings.Cut(text, " ")
	_, argument, _ := strings.Cut(content[0].Text, " ")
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
		c.feed.fail(fmt.Errorf(say.errUnknownCommand, name))
	case matching[0].needsSession && c.lead == nil:
		c.feed.fail(errNoModel())
	case c.busy != "" && name != "quit" && name != "exit" && name != "forks":
		c.feed.fail(fmt.Errorf(say.errStillBusy, markMascot(c.busy)))
	case isSkill:
		c.useSkill(name, content)
	default:
		matching[0].run(c, strings.TrimSpace(argument))
	}
	return true
}

func (c *chat) commandsStartingWith(name string) []command {
	matching := slices.DeleteFunc(slices.Concat(builtIn(), c.skillCommands()), func(one command) bool {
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
		found = append(found, {name: skill.Name, description: skill.Text, needsSession: true})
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
		c.feed.fail(errors.New(say.errNoAnswer))
		return
	}
	c.inBackground(say.busyCopying, func(ctx context.Context) (report func(), err error) {
		return func() { c.feed.note(say.noteCopied) }, writeClipboardContext(ctx, answer)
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
		choices = append(choices, {label: "/" + command.name, description: markMascot(clean(command.description))})
	}
	return choices
}

func (c *chat) showHelp(string) {
	var lines []string
	for _, command := range builtIn() {
		lines = append(lines, fmt.Sprintf("/%-8s %s", command.name, command.description))
	}
	c.feed.note(markMascot(strings.Join(append(lines, say.helpSkill, "", strings.Trim(say.keyHelp, "\n")), "\n")))
}
