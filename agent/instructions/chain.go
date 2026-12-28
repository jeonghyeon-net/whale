package instructions

import (
	"fmt"
	"slices"
	"strings"
)

type chain struct {
	free      int
	sections  []string
	omitted   []string
	truncated []string
}

func (c *chain) add(sources []source) {
	for _, source := range slices.Backward(sources) {
		c.addBroader(source)
	}
}

func (c *chain) addBroader(source source) {
	heading := "Instructions from: " + source.name + "\n\n"
	c.free -= len(heading)
	if len(source.text) > c.free && len(c.sections) > 0 {
		c.omitted = slices.Insert(c.omitted, 0, source.name)
		c.free = 0
		return
	}
	text := cut(source.text, c.free)
	if len(text) < source.bytes {
		c.truncated = append(c.truncated, fmt.Sprintf("%s from %d to %d bytes", source.name, source.bytes, len(text)))
	}
	c.sections = slices.Insert(c.sections, 0, heading+text)
	c.free -= len(text)
}

func cut(text string, maxBytes int) string {
	if len(text) <= maxBytes {
		return text
	}
	return strings.ToValidUTF8(text[:max(maxBytes, 0)], "")
}
