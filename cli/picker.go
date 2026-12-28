package main

import (
	"slices"
	"strings"
)

type choice struct {
	label       string
	description string
}

type picker struct {
	title     string
	choices   []choice
	takesText bool
	isMulti   bool
	typed     editor
	current   int
	marked    []int
	done      func(picked []int, text string)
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
		p.done(nil, "")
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
		p.typed.press(pressed)
		p.current = max(0, min(p.current, len(p.matching())-1))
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
	picked := p.marked
	if text == "" && len(picked) == 0 && len(matching) > 0 {
		picked = matching[p.current : p.current+1]
	}
	if text == "" && len(picked) == 0 {
		return false
	}
	p.done(picked, text)
	return true
}

func (p *picker) view(columns, maxRows int) block {
	var view block
	view.add(bold.paintAll(wrapLines(p.title, columns))...)
	matching := p.matching()
	first := max(0, min(p.current-maxRows/2, len(matching)-maxRows))
	for at := first; at < min(first+maxRows, len(matching)); at++ {
		view.add(p.row(matching[at], at == p.current, columns))
	}
	typed := p.typed.view(columns-2, maxRows)
	typed.lines[0], typed.column = "› "+typed.lines[0], typed.column+2
	view.addWithCursor(typed)
	view.add(dim.paint(shorten(p.hint(), columns)))
	return view
}

func (p *picker) row(index int, isCurrent bool, columns int) string {
	choice, mark := p.choices[index], ""
	if p.isMulti {
		mark = "☐ "
	}
	if slices.Contains(p.marked, index) {
		mark = "☑ "
	}
	label := mark + shorten(choice.label, columns-4)
	description := shorten(choice.description, max(columns-textWidth(label)-5, 1))
	if isCurrent {
		return cyan.paint("▸ "+label) + "  " + dim.paint(description)
	}
	return "  " + label + "  " + dim.paint(description)
}

func (p *picker) hint() string {
	switch {
	case p.isMulti:
		return "space to mark, type for another answer, enter to confirm, esc to skip"
	case p.takesText:
		return "enter to choose, type for another answer, esc to skip"
	}
	return "type to filter, enter to choose, esc to cancel"
}
