package main

import (
	"context"
	"errors"
	"slices"
	"strings"

	"github.com/jeonghyeon-net/whale/agent/tool/ask_user_question"
)

func (c *chat) Ask(ctx context.Context, questions []ask_user_question.Question) ([]ask_user_question.Answer, error) {
	select {
	case c.asking <- struct{}{}:
		defer func() { <-c.asking }()
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	var answers []ask_user_question.Answer
	var problems []error
	for _, question := range questions {
		answer, err := c.askOne(ctx, question)
		answers, problems = append(answers, answer), append(problems, err)
	}
	return answers, errors.Join(problems...)
}

func (c *chat) askOne(ctx context.Context, question ask_user_question.Question) (ask_user_question.Answer, error) {
	given, err := c.wait(ctx, askingFor(question))
	if ctx.Err() != nil {
		return {}, err
	}
	answer := ask_user_question.Answer{ID: question.ID, Selected: labelsOf(question.Options, given.indexes), Custom: given.text}
	c.update(func() { c.feed.showAnswered(question.Text, describeAnswer(answer)) })
	return answer, nil
}

func (c *chat) wait(ctx context.Context, asked *picker) (picked, error) {
	answered := make(chan picked, 1)
	asked.done = func(answer picked) { answered <- answer }
	c.update(func() { c.pick(asked) })
	select {
	case answer := <-answered:
		return answer, answer.problem()
	case <-ctx.Done():
		c.update(func() { c.closePicker(asked) })
		return {}, ctx.Err()
	}
}

func (p picked) problem() error {
	if len(p.indexes) == 0 && p.text == "" {
		return context.Canceled
	}
	return nil
}

func askingFor(question ask_user_question.Question) *picker {
	title := clean(question.Text)
	if question.Header != "" {
		title = clean(question.Header) + "\n" + title
	}
	var choices []choice
	for _, option := range question.Options {
		choices = append(choices, {label: clean(option.Label), description: clean(option.Description)})
	}
	return &picker{title: title, choices: choices, takesText: true, isMulti: question.MultiSelect}
}

func (c *chat) pick(added *picker) { c.pickers = append(c.pickers, added) }

func (c *chat) pressPicker(current *picker, pressed key) {
	if current.press(pressed) {
		c.closePicker(current)
	}
}

func (c *chat) closePicker(closed *picker) {
	c.pickers = slices.DeleteFunc(c.pickers, func(one *picker) bool { return one == closed })
}

func labelsOf(options []ask_user_question.Option, picked []int) []string {
	labels := []string{}
	for _, index := range picked {
		labels = append(labels, options[index].Label)
	}
	return labels
}

func describeAnswer(answer ask_user_question.Answer) string {
	parts := answer.Selected
	if answer.Custom != "" {
		parts = append(parts, answer.Custom)
	}
	if len(parts) == 0 {
		return say.answerSkipped
	}
	return strings.Join(parts, ", ")
}

func (f *feed) showAnswered(question, answer string) {
	f.add(noteEntry, func(shown frame) []string {
		line := "· " + clean(question) + " → " + clean(answer)
		return append([]string{accent.paint(markMascot(say.questionAnswered))}, replyLines(wrapWords(line, shown.columns-replyWidth))...)
	})
}
