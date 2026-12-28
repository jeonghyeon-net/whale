package web_fetch

type openTags map[string]int

func (s *scanner) skipElement(name string) {
	open := openTags{name: 1}
	for isInside := true; isInside && s.hasMore(); {
		s.takeText()
		isInside = open.follow(s.takeTag()) && open[name] > 0
	}
}

func (o openTags) follow(tag tag) (isInside bool) {
	if _, isOpen := o[tag.name]; tag.isSelfClosed || !isOpen && linesAround(tag.name) == 0 {
		return true
	}
	if !tag.isEnd {
		o[tag.name]++
		return true
	}
	o[tag.name]--
	return o[tag.name] >= 0
}
