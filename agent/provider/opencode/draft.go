package opencode

import (
	"strings"

	"github.com/jeonghyeon-net/whale/agent/loop"
	"github.com/jeonghyeon-net/whale/agent/session"
)

type draft struct {
	model     session.ModelID
	show      func(loop.Delta)
	text      strings.Builder
	reasoning strings.Builder
}

func (d *draft) add(delta loop.Delta) {
	if delta == (loop.Delta{}) {
		return
	}
	d.text.WriteString(delta.Text)
	d.reasoning.WriteString(delta.Reasoning)
	d.show(delta)
}

func (d *draft) restart() {
	if d.text.Len()+d.reasoning.Len() == 0 {
		return
	}
	d.text.Reset()
	d.reasoning.Reset()
	d.show({Restarted: true})
}

func (d *draft) message() session.AssistantMessage {
	return {Model: d.model, Text: d.text.String(), Reasoning: d.reasoning.String()}
}
