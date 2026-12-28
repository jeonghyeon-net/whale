package openai

import "github.com/jeonghyeon-net/whale/agent/loop"

type screen struct {
	show    func(loop.Delta)
	isDirty bool
}

func (s *screen) add(delta loop.Delta) {
	s.isDirty = true
	s.show(delta)
}

func (s *screen) restart() {
	if s.isDirty {
		s.isDirty = false
		s.show({Restarted: true})
	}
}
