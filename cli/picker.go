package main

import (
	"slices"
	"strings"
)

type choice struct {
	label       string
	description string
	tint        style
}

type picker struct {
	title     string
	choices   []choice
	takesText bool
	isMulti   bool
	typed     editor
	current   int
	marked    []int
	isSecret  bool
	isNaming  bool
	done      func(picked)
}

type picked struct {
	indexes []int
	text    string
}

func (p picked) first(use func(index int)) {
	if len(p.indexes) > 0 {
		use(p.indexes[0])
	}
}

func choosing(title string, labels []string, done func(label string)) *picker {
	var choices []choice
	for _, label := range labels {
		choices = append(choices, {label: label})
	}
	return &picker{title: title, choices: choices, done: func(answer picked) {
		answer.first(func(index int) { done(labels[index]) })
	}}
}

func (p *picker) matching() []int {
	indexes := make([]int, len(p.choices))
	for index := range indexes {
		indexes[index] = index
	}
	return slices.DeleteFunc(indexes, func(index int) bool { return !p.takesText && !p.choices[index].contains(p.typed.String()) })
}

func (c choice) contains(typed string) bool {
	return strings.Contains(strings.ToLower(c.label+" "+c.description), strings.ToLower(typed))
}

func (p *picker) press(pressed key) (isDone bool) {
	matching := p.matching()
	switch {
	case pressed.name == keyEscape || pressed.name == keyInterrupt:
		p.done({})
		return true
	case pressed.name == keyEnter:
		return p.finish(matching)
	case pressed.name == keyUp:
		p.current = max(0, p.current-1)
	case pressed.name == keyDown:
		p.current = max(0, min(p.current+1, len(matching)-1))
	case p.isMulti && pressed.text == " " && p.typed.String() == "" && len(matching) > 0:
		p.toggle(matching[p.current])
	default:
		before := p.typed.String()
		p.typed.press(pressed)
		p.current *= amount(p.typed.String() == before)
	}
	return false
}

func (p *picker) toggle(index int) {
	if at := slices.Index(p.marked, index); at >= 0 {
		p.marked = slices.Delete(p.marked, at, at+1)
		return
	}
	p.marked = append(p.marked, index)
	slices.Sort(p.marked)
}

func (p *picker) finish(matching []int) (isDone bool) {
	text := ""
	if p.takesText {
		text = strings.TrimSpace(p.typed.String())
	}
	indexes := p.marked
	if text == "" && len(indexes) == 0 && len(matching) > 0 {
		indexes = matching[p.current : p.current+1]
	}
	if text == "" && len(indexes) == 0 {
		return false
	}
	p.done({indexes: indexes, text: text})
	return true
}

func (p *picker) view(columns, maxRows int) block {
	maxRows = max(maxRows, 1)
	columns = max(columns, 2)
	var view block
	view.add(bold.paintAll(wrapLines(p.title, columns))...)
	matching := p.matching()
	first := max(0, min(p.current-maxRows/2, len(matching)-maxRows))
	for at := first; at < min(first+maxRows, len(matching)); at++ {
		view.add(p.row(matching[at], at == p.current, columns))
	}
	typed := p.shownText().view(max(columns-2, 1), maxRows)
	typed.lines, typed.column = hang(typed.lines, "› ", "  "), typed.column+2
	view.addWithCursor(typed)
	view.add(dim.paintAll(wrapWords(p.hint(), columns))...)
	return view
}

func (p *picker) shownText() *editor {
	if !p.isSecret {
		return &p.typed
	}
	return &editor{text: []rune(strings.Repeat("•", len(p.typed.text))), cursor: p.typed.cursor}
}

func (p *picker) row(index int, isCurrent bool, columns int) string {
	mark := ""
	if p.isMulti {
		mark = "☐ "
	}
	if slices.Contains(p.marked, index) {
		mark = "☑ "
	}
	return p.choices[index].row(mark, isCurrent, columns)
}

func (c choice) row(mark string, isCurrent bool, columns int) string {
	label := mark + shorten(c.label, columns-5-textWidth(mark))
	description := shorten(c.description, max(columns-textWidth(label)-5, 1))
	if c.tint != plain {
		pointer := "  "
		if isCurrent {
			pointer = accent.paint("▸ ")
		}
		return pointer + c.tint.paint(label+"  "+description)
	}
	if isCurrent {
		return accent.paint("▸ "+label) + "  " + dim.paint(description)
	}
	return "  " + label + "  " + dim.paint(description)
}

func (p *picker) hint() string {
	switch {
	case p.isMulti:
		return say.pickerHintMulti
	case p.takesText && len(p.choices) == 0:
		return say.pickerHintConfirm
	case p.isNaming:
		return say.pickerHintName
	case p.takesText:
		return say.pickerHintText
	}
	return say.pickerHintFilter
}
