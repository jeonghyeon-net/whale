package main

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"
	"sync"

	"github.com/jeonghyeon-net/whale/agent"
	"github.com/jeonghyeon-net/whale/agent/loop"
	"github.com/jeonghyeon-net/whale/agent/session"
)

type command struct {
	name        string
	description string
	run         func(c *chat, argument string)
}

var commands []command

func init() {
	commands = []command{
		{"model", "choose the model, or name it: /model provider/model", (*chat).chooseModel},
		{"effort", "choose how much the model thinks", (*chat).chooseEffort},
		{"compact", "summarize the conversation now", (*chat).compact},
		{"new", "start a new session", (*chat).startNew},
		{"resume", "go back to an earlier session of this directory", (*chat).chooseSession},
		{"jobs", "show background jobs", func(c *chat, _ string) { c.feed.note(c.lead.DescribeJobs()) }},
		{"agents", "show subagents", func(c *chat, _ string) { c.feed.note(c.lead.DescribeAgents()) }},
		{"usage", "show what is left of each account", (*chat).showUsage},
		{"help", "show commands and keys", (*chat).showHelp},
		{"quit", "leave whale", func(c *chat, _ string) { c.quit() }},
	}
}

func (c *chat) runCommand(text string) (isCommand bool) {
	name, argument, _ := strings.Cut(text, " ")
	name, hasSlash := strings.CutPrefix(name, "/")
	if !hasSlash || strings.Contains(name, "/") {
		return false
	}
	matching := commandsStartingWith(name)
	if len(matching) == 0 || matching[0].name != name && len(matching) > 1 {
		c.feed.fail(fmt.Errorf("there is no command /%s; /help lists them", name))
		return true
	}
	if c.busy != "" && matching[0].name != "quit" {
		c.feed.fail(fmt.Errorf("still %s; try again in a moment", c.busy))
		return true
	}
	matching[0].run(c, strings.TrimSpace(argument))
	return true
}

func commandsStartingWith(name string) []command {
	return slices.DeleteFunc(slices.Clone(commands), func(one command) bool { return !strings.HasPrefix(one.name, name) })
}

func (c *chat) suggestedCommands() []command {
	name, hasSlash := strings.CutPrefix(c.editor.String(), "/")
	if !hasSlash || strings.ContainsAny(name, " \n") {
		return nil
	}
	return commandsStartingWith(name)
}

func (c *chat) completeCommand() {
	if suggested := c.suggestedCommands(); len(suggested) > 0 {
		c.editor.set("/" + suggested[0].name + " ")
	}
}

func (c *chat) pick(added *picker) {
	c.pickers = append(c.pickers, added)
}

func (c *chat) pressPicker(current *picker, pressed key) {
	if current.press(pressed) {
		c.closePicker(current)
	}
}

func (c *chat) closePicker(closed *picker) {
	c.pickers = slices.DeleteFunc(c.pickers, func(one *picker) bool { return one == closed })
}

func (c *chat) chooseModel(path string) {
	if path != "" {
		c.changeModel(path, "")
		return
	}
	c.inBackground("loading models", func() (report func(), err error) {
		paths, err := c.launch.modelPaths(context.Background())
		return func() { c.offerModels(paths, err) }, nil
	})
}

func (c *chat) offerModels(paths []string, problem error) {
	if problem != nil {
		c.feed.fail(problem)
	}
	if len(paths) > 0 {
		c.pick(choosing("Model", paths, func(path string) { c.changeModel(path, "") }))
	}
}

func choosing(title string, labels []string, done func(label string)) *picker {
	var choices []choice
	for _, label := range labels {
		choices = append(choices, {label: label})
	}
	return &picker{title: title, choices: choices, done: func(picked []int, _ string) {
		doneWith(picked, func(index int) { done(labels[index]) })
	}}
}

func doneWith(picked []int, done func(index int)) {
	if len(picked) > 0 {
		done(picked[0])
	}
}

func (l launch) modelPaths(ctx context.Context) ([]string, error) {
	names := slices.Sorted(maps.Keys(l.options.Providers))
	paths, problems := make([][]string, len(names)), make([]error, len(names))
	var loading sync.WaitGroup
	for index, name := range names {
		loading.Go(func() { paths[index], problems[index] = l.modelPathsOf(ctx, name) })
	}
	loading.Wait()
	return slices.Concat(paths...), errors.Join(problems...)
}

func (l launch) modelPathsOf(ctx context.Context, provider loop.ProviderName) ([]string, error) {
	models, err := l.options.Providers[provider].Models(ctx)
	var paths []string
	for _, model := range models {
		paths = append(paths, agent.Route{Provider: provider, Model: model}.Path())
	}
	return paths, err
}

func (c *chat) changeModel(path string, effort loop.Effort) {
	route, err := agent.ParseRoute(path, effort)
	if err != nil {
		c.feed.fail(err)
		return
	}
	lead := c.lead
	c.inBackground("changing the model", func() (report func(), err error) {
		return func() { c.feed.note("now using " + route.String()) }, lead.ChangeModel(context.Background(), route)
	})
}

func (c *chat) chooseEffort(effort string) {
	path := c.lead.Route().Path()
	if effort != "" {
		c.changeModel(path, loop.Effort(effort))
		return
	}
	var labels []string
	for _, effort := range c.lead.Efforts() {
		labels = append(labels, string(effort))
	}
	if len(labels) == 0 {
		c.feed.note("this model has no reasoning efforts to choose")
		return
	}
	c.pick(choosing("Reasoning effort", labels, func(label string) { c.changeModel(path, loop.Effort(label)) }))
}

func (c *chat) compact(string) {
	lead := c.lead
	c.inBackground("summarizing the conversation", func() (report func(), err error) {
		return func() { c.feed.note("the conversation was summarized") }, lead.Compact(context.Background())
	})
}

func (c *chat) startNew(string) {
	c.open(context.Background(), agent.Start, "")
}

func (c *chat) chooseSession(string) {
	sessions, err := c.launch.sessionsHere()
	sessions = slices.DeleteFunc(sessions, func(one session.Overview) bool { return one.Path == c.lead.SessionPath() })
	if err != nil || len(sessions) == 0 {
		c.feed.fail(errors.Join(errNoSession, err))
		return
	}
	var choices []choice
	for _, one := range sessions {
		choices = append(choices, {label: one.LastUsed.Format("01-02 15:04"), description: clean(one.FirstMessage)})
	}
	resume := func(index int) { c.open(context.Background(), resuming(sessions[index].Path), "") }
	c.pick(&picker{title: "Session", choices: choices, done: func(picked []int, _ string) { doneWith(picked, resume) }})
}

func (l launch) sessionsHere() ([]session.Overview, error) {
	recent, err := session.Recent(agent.SessionsFolder(l.options.Home), math.MaxInt)
	return slices.DeleteFunc(recent, func(one session.Overview) bool { return one.Directory != l.options.Directory }), err
}

func (c *chat) showUsage(string) {
	c.inBackground("asking each account", func() (report func(), err error) {
		text := c.launch.describeUsage(context.Background())
		return func() { c.feed.note(text) }, nil
	})
}

func (c *chat) showHelp(string) {
	var lines []string
	for _, command := range commands {
		lines = append(lines, fmt.Sprintf("/%-8s %s", command.name, command.description))
	}
	lines = append(lines, "",
		"enter       send; while whale works, the message joins the current turn",
		"alt-enter   new line (also ctrl-j, or \\ before enter)",
		"up, down    earlier messages",
		"esc         interrupt",
		"ctrl-c      clear the input, interrupt, or press twice to quit")
	c.feed.note(strings.Join(lines, "\n"))
}
