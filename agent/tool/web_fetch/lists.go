package web_fetch

import (
	"strconv"
	"strings"
)

type lists struct {
	depth int
	shown [maxShownDepth]list
}

type list struct {
	isOrdered bool
	items     int
}

func (w *writer) startList(isOrdered bool, start int) {
	w.breakLines(w.lists.linesAround())
	w.lists.depth++
	*w.lists.current() = {isOrdered: isOrdered, items: max(start, 1) - 1}
}

func (w *writer) endList() {
	w.bullet = ""
	w.lists.depth = max(w.lists.depth-1, 0)
	w.breakLines(w.lists.linesAround())
}

func (l *lists) linesAround() int {
	if l.depth == 0 {
		return 2
	}
	return 1
}

func (l *lists) current() *list {
	return &l.shown[min(max(l.depth, 1), maxShownDepth)-1]
}

func (w *writer) startItem() {
	w.breakLines(1)
	if w.row.isInCell || w.fence.isInside {
		return
	}
	indentation := min(max(w.lists.depth, 1), maxShownDepth) - 1
	w.bullet = strings.Repeat("  ", indentation) + w.lists.nextMark()
}

func (l *lists) nextMark() string {
	current := l.current()
	current.items++
	if l.depth > 0 && current.isOrdered {
		return strconv.Itoa(current.items) + ". "
	}
	return "- "
}

func (w *writer) endItem() {
	w.bullet = ""
	w.breakLines(1)
}
