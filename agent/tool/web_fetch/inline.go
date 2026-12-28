package web_fetch

type link struct {
	address string
	isOpen  bool
}

func (w *writer) startLink(address string) {
	w.endLink()
	if !w.fence.isInside {
		w.closeCode()
		w.link.address = address
	}
}

func (w *writer) openLink() {
	if w.link.address != "" && !w.link.isOpen {
		w.write("[")
		w.link.isOpen = true
	}
}

func (w *writer) closeLink() {
	if w.link.isOpen {
		w.closeCode()
		w.write("](" + w.link.address + ")")
		w.link = {}
	}
}

func (w *writer) endLink() {
	w.closeLink()
	w.link = {}
}

func (w *writer) addImage(alternative, address string) {
	if alternative == "" || address == "" || w.fence.isInside {
		return
	}
	w.addText("![" + alternative + "](" + address + ")")
}

type code struct {
	isInside bool
	isOpen   bool
}

func (w *writer) startCode() {
	w.code.isInside = !w.fence.isInside
}

func (w *writer) openCode() {
	if w.code.isInside && !w.code.isOpen {
		w.write("`")
		w.code.isOpen = true
	}
}

func (w *writer) closeCode() {
	if w.code.isOpen {
		w.write("`")
		w.code.isOpen = false
	}
}

func (w *writer) endCode() {
	w.closeCode()
	w.code.isInside = false
}
