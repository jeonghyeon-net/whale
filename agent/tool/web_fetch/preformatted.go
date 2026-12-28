package web_fetch

import "strings"

type fence struct {
	isInside  bool
	isOpen    bool
	isMidLine bool
}

func (w *writer) startPreformatted() {
	if w.fence.isInside {
		return
	}
	w.endRow()
	w.breakLines(2)
	w.endLink()
	w.endCode()
	w.fence.isInside = true
}

func (w *writer) addPreformatted(text string) {
	if !w.fence.isOpen {
		text = strings.TrimPrefix(strings.TrimPrefix(text, "\r"), "\n")
		w.startLine()
		w.write("```\n")
		w.fence.isOpen = true
	}
	if text != "" {
		w.write(strings.ReplaceAll(text, "\u00a0", " "))
		w.fence.isMidLine = !strings.HasSuffix(text, "\n")
		w.hasText = true
	}
}

func (w *writer) endFenceLine() {
	if w.fence.isMidLine {
		w.write("\n")
		w.fence.isMidLine = false
	}
}

func (w *writer) endPreformatted() {
	if w.fence.isOpen {
		w.endFenceLine()
		w.write("```")
	}
	if w.fence.isInside {
		w.fence = {}
		w.breakLines(2)
	}
}
