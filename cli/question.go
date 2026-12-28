package main

import (
	"context"
	"errors"
	"strings"

	"github.com/jeonghyeon-net/whale/agent/tool/ask_user_question"
)

func (c *chat) Ask(ctx context.Context, questions []ask_user_question.Question) ([]ask_user_question.Answer, error) {
	c.asking.Lock()
	defer c.asking.Unlock()
	var answers []ask_user_question.Answer
	var problems []error
	for _, question := range questions {
		answer, err := c.askOne(ctx, question)
		answers, problems = append(answers, answer), append(problems, err)
	}
	return answers, errors.Join(problems...)
}

func (c *chat) askOne(ctx context.Context, question ask_user_question.Question) (ask_user_question.Answer, error) {
	answered := make(chan ask_user_question.Answer, 1)
	asked := askingFor(question, func(answer ask_user_question.Answer) {
		c.feed.note("? " + question.Text + "\n  " + describeAnswer(answer))
		answered <- answer
	})
	c.update(func() { c.pick(asked) })
	select {
	case answer := <-answered:
		return answer, nil
	case <-ctx.Done():
		c.update(func() { c.closePicker(asked) })
		return {}, ctx.Err()
	}
}

func askingFor(question ask_user_question.Question, done func(ask_user_question.Answer)) *picker {
	title := clean(question.Text)
	if question.Header != "" {
		title = clean(question.Header) + "\n" + title
	}
	var choices []choice
	for _, option := range question.Options {
		choices = append(choices, {label: clean(option.Label), description: clean(option.Description)})
	}
	return &picker{title: title, choices: choices, takesText: true, isMulti: question.MultiSelect, done: func(picked []int, text string) {
		done({ID: question.ID, Selected: labelsOf(question.Options, picked), Custom: text})
	}}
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
		return "(skipped)"
	}
	return strings.Join(parts, ", ")
}
