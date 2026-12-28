package web_fetch

type row struct {
	isInCell     bool
	isFirst      bool
	isStarted    bool
	cells        int
	headers      int
	waitingCells int
}

func (w *writer) startTable() {
	w.endRow()
	w.breakLines(2)
	w.row = {isFirst: true}
}

func (w *writer) endTable() {
	w.endRow()
	w.breakLines(2)
}

func (w *writer) startRow() {
	w.endRow()
	w.breakLines(1)
}

func (w *writer) startCell(isHeader bool) {
	if w.fence.isInside {
		return
	}
	w.endLink()
	w.endCode()
	w.breakLines(1)
	w.row.isInCell = true
	w.row.cells++
	w.row.waitingCells++
	if isHeader {
		w.row.headers++
	}
}

func (w *writer) startCells() {
	if w.row.waitingCells == 0 {
		return
	}
	if !w.row.isStarted {
		w.startLine()
		w.row.isStarted = true
	} else {
		w.write(" ")
	}
	w.write("|")
	for range w.row.waitingCells - 1 {
		w.write(" |")
	}
	w.row.waitingCells = 0
	w.hasSpace = true
}

func (w *writer) endRow() {
	w.row.isInCell = false
	if w.row.isStarted {
		w.closeLink()
		w.closeCode()
		w.endCells()
		w.breaks = 1
	}
	w.row = {isFirst: w.row.isFirst && !w.row.isStarted}
}

func (w *writer) endCells() {
	for range w.row.waitingCells + 1 {
		w.write(" |")
	}
	if !w.row.isFirst || w.row.headers < w.row.cells {
		return
	}
	w.breaks = 1
	w.startLine()
	w.write("|")
	for range w.row.cells {
		w.write(" --- |")
	}
}
