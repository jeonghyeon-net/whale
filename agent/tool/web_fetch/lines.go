package web_fetch

import "strings"

func (w *writer) startLine() {
	if w.isStarted {
		w.write("\n\n"[:min(w.breaks, 2)])
	}
	w.write(strings.Repeat("> ", min(w.quotes, maxShownDepth)))
	if w.bullet == "" {
		w.write(strings.Repeat("  ", min(w.lists.depth, maxShownDepth)))
	}
	w.write(w.bullet + w.heading)
	w.bullet, w.heading = "", ""
	w.breaks, w.hasSpace, w.isStarted = 0, false, true
}

func (w *writer) breakLines(count int) {
	if count == 0 {
		return
	}
	w.closeLink()
	w.closeCode()
	switch {
	case w.fence.isInside:
		w.endFenceLine()
	case w.row.isInCell:
		w.hasSpace = true
	case w.bullet == "":
		w.breaks = max(w.breaks, count)
	}
}

func (w *writer) addLineBreak() {
	switch {
	case w.fence.isInside:
		w.addPreformatted("\n")
	case w.row.isInCell || w.link.isOpen:
		w.hasSpace = true
	default:
		w.breakLines(min(w.breaks+1, 2))
	}
}

func (w *writer) startHeading(level int) {
	w.endRow()
	w.breakLines(2)
	w.heading = strings.Repeat("#", level) + " "
}

func (w *writer) endHeading() {
	w.heading = ""
	w.breakLines(2)
}

func (w *writer) startQuote() {
	w.breakLines(2)
	w.quotes++
}

func (w *writer) endQuote() {
	w.breakLines(2)
	w.quotes = max(w.quotes-1, 0)
}

func (w *writer) startSuperscript() {
	if w.isStarted && !w.hasSpace && w.breaks == 0 && !w.fence.isInside {
		w.addWord("^")
	}
}
